package stremio_transformer

import (
	"reflect"
	"text/template"
	"text/template/parse"

	"github.com/MunifTanjim/go-ptt"
	"github.com/MunifTanjim/stremthru/stremio"
)

// storeReadingRootMethods lists methods declared on *StreamExtractorResult
// itself that may read Store. Methods promoted from *ptt.Result only see the
// embedded result. Age only reads Date.
var storeReadingRootMethods = func() map[string]struct{} {
	methods := map[string]struct{}{}
	rType := reflect.TypeFor[*StreamExtractorResult]()
	pttType := reflect.TypeFor[*ptt.Result]()
	for i := range rType.NumMethod() {
		name := rType.Method(i).Name
		if _, promoted := pttType.MethodByName(name); promoted || name == "Age" {
			continue
		}
		methods[name] = struct{}{}
	}
	return methods
}()

// nodeMayReadStore reports whether evaluating node may observe
// StreamExtractorResult.Store. It is conservative: dot, $ and unknown nodes
// count as reading it.
func nodeMayReadStore(node parse.Node) bool {
	switch n := node.(type) {
	case *parse.ListNode:
		if n == nil {
			return false
		}
		for _, child := range n.Nodes {
			if nodeMayReadStore(child) {
				return true
			}
		}
		return false
	case *parse.TextNode, *parse.CommentNode, *parse.BoolNode, *parse.NumberNode, *parse.StringNode, *parse.NilNode, *parse.IdentifierNode, *parse.BreakNode, *parse.ContinueNode:
		return false
	case *parse.ActionNode:
		return nodeMayReadStore(n.Pipe)
	case *parse.PipeNode:
		if n == nil {
			return false
		}
		for _, cmd := range n.Cmds {
			if nodeMayReadStore(cmd) {
				return true
			}
		}
		return false
	case *parse.CommandNode:
		for _, arg := range n.Args {
			if nodeMayReadStore(arg) {
				return true
			}
		}
		return false
	case *parse.IfNode:
		return branchMayReadStore(&n.BranchNode)
	case *parse.RangeNode:
		return branchMayReadStore(&n.BranchNode)
	case *parse.WithNode:
		return branchMayReadStore(&n.BranchNode)
	case *parse.TemplateNode:
		return nodeMayReadStore(n.Pipe)
	case *parse.ChainNode:
		return nodeMayReadStore(n.Node)
	case *parse.FieldNode:
		if n.Ident[0] == "Store" {
			return true
		}
		_, ok := storeReadingRootMethods[n.Ident[0]]
		return ok
	case *parse.VariableNode:
		return n.Ident[0] == "$"
	default:
		return true
	}
}

func branchMayReadStore(n *parse.BranchNode) bool {
	return nodeMayReadStore(n.Pipe) || nodeMayReadStore(n.List) || nodeMayReadStore(n.ElseList)
}

func templateMayReadStore(t *template.Template) bool {
	if t.Tree != nil && nodeMayReadStore(t.Tree.Root) {
		return true
	}
	for _, associated := range t.Templates() {
		if associated.Tree != nil && nodeMayReadStore(associated.Tree.Root) {
			return true
		}
	}
	return false
}

// StreamTemplateForStores executes a template for one result once per store.
// When the description provably does not depend on .Store, it is rendered
// once per result and reused for the other stores.
type StreamTemplateForStores struct {
	template *StreamTemplate
	// nameOnly is set when the description can be reused.
	nameOnly *StreamTemplate
}

func NewStreamTemplateForStores(t *StreamTemplate) StreamTemplateForStores {
	st := StreamTemplateForStores{template: t}
	if t.Description != nil && !templateMayReadStore(t.Description) {
		st.nameOnly = &StreamTemplate{Blob: t.Blob, Name: t.Name, nameForResult: t.nameForResult}
	}
	return st
}

// StreamTemplateDescriptionMemo carries the rendered description between
// StreamTemplateForStores.Execute calls for the same result. Only its Store
// fields may change between those calls.
type StreamTemplateDescriptionMemo struct {
	description string
	ok          bool
}

// Execute is StreamTemplate.Execute, reusing the description held by memo
// when it is store-independent.
func (st StreamTemplateForStores) Execute(stream *stremio.Stream, data *StreamExtractorResult, memo *StreamTemplateDescriptionMemo) (*stremio.Stream, error) {
	if st.nameOnly == nil {
		return st.template.Execute(stream, data)
	}
	if !memo.ok {
		s, err := st.template.Execute(stream, data)
		if err == nil {
			memo.description = s.Description
			memo.ok = true
		}
		return s, err
	}
	s, err := st.nameOnly.Execute(stream, data)
	if err != nil {
		return s, err
	}
	s.Description = memo.description
	s.Title = ""
	return s, nil
}
