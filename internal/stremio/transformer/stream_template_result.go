package stremio_transformer

import (
	"reflect"
	"slices"
	"text/template"
	"text/template/parse"
)

// promotedResultFields holds the field names text/template resolves on
// *StreamExtractorResult only through the embedded *ptt.Result. For those,
// reflect.Type.FieldByName falls back to an allocating search of embedded
// structs on every evaluation.
var promotedResultFields = func() map[string]struct{} {
	rType := reflect.TypeFor[StreamExtractorResult]()
	ptrType := reflect.PointerTo(rType)
	resultField, _ := rType.FieldByName("Result")
	fields := map[string]struct{}{}
	pttType := resultField.Type.Elem()
	for i := range pttType.NumField() {
		f := pttType.Field(i)
		if !f.IsExported() {
			continue
		}
		if _, isMethod := ptrType.MethodByName(f.Name); isMethod {
			continue
		}
		if sf, ok := rType.FieldByName(f.Name); ok && len(sf.Index) == 2 && sf.Index[0] == resultField.Index[0] {
			fields[f.Name] = struct{}{}
		}
	}
	return fields
}()

// withDirectResultFields returns a copy of t whose top-level tree reads the
// fields promoted from *ptt.Result as .Result.<Field>, or nil if t reads none.
// It must only be executed with a non-nil *StreamExtractorResult whose Result
// is non-nil. Successful executions render the same output as t. Error
// messages show the rewritten node (e.g. <.Result.Size>), so callers re-run t
// on error.
func withDirectResultFields(t *template.Template) *template.Template {
	if t == nil || t.Tree == nil || t.Tree.Root == nil {
		return nil
	}
	// A {{template}} call to t itself would run the rewritten tree with
	// whatever dot it passes.
	selfInvoked := false
	for _, associated := range t.Templates() {
		if associated.Tree == nil {
			continue
		}
		inspect(associated.Tree.Root, func(n parse.Node) {
			if n, ok := n.(*parse.TemplateNode); ok && n.Name == t.Name() {
				selfInvoked = true
			}
		})
	}
	if selfInvoked {
		return nil
	}
	declaresDollar := false
	inspect(t.Tree.Root, func(n parse.Node) {
		if n, ok := n.(*parse.PipeNode); ok {
			for _, v := range n.Decl {
				declaresDollar = declaresDollar || v.Ident[0] == "$"
			}
		}
	})
	tree := t.Tree.Copy()
	r := resultFieldRewriter{rewriteDollar: !declaresDollar}
	r.node(tree.Root, true)
	if !r.changed {
		return nil
	}
	clone, err := t.Clone()
	if err != nil {
		return nil
	}
	if _, err := clone.AddParseTree(clone.Name(), tree); err != nil {
		return nil
	}
	return clone
}

type resultFieldRewriter struct {
	// rewriteDollar is false when the template redeclares $, which then may
	// no longer be the root data.
	rewriteDollar bool
	changed       bool
}

func (r *resultFieldRewriter) idents(ident []string, at int) []string {
	if len(ident) <= at {
		return ident
	}
	if _, ok := promotedResultFields[ident[at]]; !ok {
		return ident
	}
	r.changed = true
	return slices.Insert(slices.Clip(ident), at, "Result")
}

// node rewrites n in place. dotIsRoot reports whether dot is the root data.
func (r *resultFieldRewriter) node(n parse.Node, dotIsRoot bool) {
	switch n := n.(type) {
	case *parse.ListNode:
		if n == nil {
			return
		}
		for _, child := range n.Nodes {
			r.node(child, dotIsRoot)
		}
	case *parse.ActionNode:
		r.node(n.Pipe, dotIsRoot)
	case *parse.PipeNode:
		if n == nil {
			return
		}
		for _, cmd := range n.Cmds {
			r.node(cmd, dotIsRoot)
		}
	case *parse.CommandNode:
		for _, arg := range n.Args {
			r.node(arg, dotIsRoot)
		}
	case *parse.FieldNode:
		if dotIsRoot {
			n.Ident = r.idents(n.Ident, 0)
		}
	case *parse.VariableNode:
		if r.rewriteDollar && n.Ident[0] == "$" {
			n.Ident = r.idents(n.Ident, 1)
		}
	case *parse.ChainNode:
		r.node(n.Node, dotIsRoot)
	case *parse.IfNode:
		r.node(n.Pipe, dotIsRoot)
		r.node(n.List, dotIsRoot)
		r.node(n.ElseList, dotIsRoot)
	case *parse.RangeNode:
		r.node(n.Pipe, dotIsRoot)
		r.node(n.List, false)
		r.node(n.ElseList, dotIsRoot)
	case *parse.WithNode:
		r.node(n.Pipe, dotIsRoot)
		r.node(n.List, false)
		r.node(n.ElseList, dotIsRoot)
	case *parse.TemplateNode:
		r.node(n.Pipe, dotIsRoot)
	}
}

// inspect calls fn for n and every node below it in the same tree.
func inspect(n parse.Node, fn func(parse.Node)) {
	switch n := n.(type) {
	case *parse.ListNode:
		if n == nil {
			return
		}
		fn(n)
		for _, child := range n.Nodes {
			inspect(child, fn)
		}
		return
	case *parse.PipeNode:
		if n == nil {
			return
		}
		fn(n)
		for _, v := range n.Decl {
			inspect(v, fn)
		}
		for _, cmd := range n.Cmds {
			inspect(cmd, fn)
		}
		return
	}
	fn(n)
	switch n := n.(type) {
	case *parse.ActionNode:
		inspect(n.Pipe, fn)
	case *parse.CommandNode:
		for _, arg := range n.Args {
			inspect(arg, fn)
		}
	case *parse.ChainNode:
		inspect(n.Node, fn)
	case *parse.IfNode:
		inspectBranch(&n.BranchNode, fn)
	case *parse.RangeNode:
		inspectBranch(&n.BranchNode, fn)
	case *parse.WithNode:
		inspectBranch(&n.BranchNode, fn)
	case *parse.TemplateNode:
		inspect(n.Pipe, fn)
	}
}

func inspectBranch(n *parse.BranchNode, fn func(parse.Node)) {
	inspect(n.Pipe, fn)
	inspect(n.List, fn)
	inspect(n.ElseList, fn)
}

// forResult returns t with the templates to execute for data.
func (t StreamTemplate) forResult(data *StreamExtractorResult) StreamTemplate {
	if data != nil && data.Result != nil {
		if t.nameForResult != nil {
			t.Name = t.nameForResult
		}
		if t.descriptionForResult != nil {
			t.Description = t.descriptionForResult
		}
	}
	return t
}
