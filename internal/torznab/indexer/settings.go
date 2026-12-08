package torznab_indexer

import (
	"context"
	"fmt"
	"net/url"
	"strconv"

	"github.com/MunifTanjim/stremthru/internal/logger"
	torznab_client "github.com/MunifTanjim/stremthru/internal/torznab/client"
)

var settingsLog = logger.Scoped("torznab/indexer")

const (
	MaxSettingsLimit = 1000
	MaxSettingsPages = 10
	DefaultMaxPages  = 3
	// AutoPagesCeiling guards auto pages against an indexer that returns new
	// results on every page forever (for example a rotating feed).
	AutoPagesCeiling = 100
)

// Settings are the advanced, per-indexer search settings. The zero value
// keeps the old behaviour: one page, with the limit the caller asks for.
type Settings struct {
	// Limit is the page size for both background sync searches and feed
	// scraping. 0 leaves it to the indexer's own default.
	Limit int `json:"limit,omitempty"`
	// Pagination fetches further pages with offset, up to MaxPages.
	Pagination bool `json:"pagination,omitempty"`
	// MaxPages caps the pages per search. 0 means DefaultMaxPages.
	MaxPages int `json:"max_pages,omitempty"`
	// AutoPages ignores MaxPages and pages until a page is empty or brings
	// nothing new (or the rate limit, an error or AutoPagesCeiling stops it).
	AutoPages bool `json:"auto_pages,omitempty"`
}

func (s Settings) Validate() error {
	if s.Limit < 0 || s.Limit > MaxSettingsLimit {
		return fmt.Errorf("limit must be between 0 and %d", MaxSettingsLimit)
	}
	if s.MaxPages < 0 || s.MaxPages > MaxSettingsPages {
		return fmt.Errorf("max_pages must be between 0 and %d", MaxSettingsPages)
	}
	return nil
}

// Pages is the most pages one search fetches.
func (s Settings) Pages() int {
	if !s.Pagination {
		return 1
	}
	if s.AutoPages {
		return AutoPagesCeiling
	}
	if s.MaxPages <= 0 {
		return DefaultMaxPages
	}
	return s.MaxPages
}

// Search runs query and, with pagination on, fetches further pages by
// offset, using s.Limit as the page size when set. allowPage is asked before
// each page after the first (for the rate limit); false stops paging. Paging
// also stops at an empty page or a page with no new results (the end, or an
// indexer that ignores offset). A short page does not stop it: the clients
// drop some items, so a full page can look short. An error on a later page keeps the results so
// far, because the first page already succeeded.
func (s Settings) Search(ctx context.Context, client torznab_client.Indexer, query url.Values, allowPage func() bool) ([]torznab_client.Torz, error) {
	q := url.Values{}
	for k, v := range query {
		q[k] = append([]string(nil), v...)
	}
	if s.Limit > 0 {
		q.Set("limit", strconv.Itoa(s.Limit))
	}
	pageSize, _ := strconv.Atoi(q.Get("limit"))
	startOffset, _ := strconv.Atoi(q.Get("offset"))

	results := []torznab_client.Torz{}
	seen := map[string]struct{}{}
	pages := s.Pages()
	for page := 0; page < pages; page++ {
		if page > 0 {
			if allowPage != nil && !allowPage() {
				settingsLog.Debug("torznab paging stopped", "indexer", client.GetName(), "page", page+1, "reason", "rate_limited")
				break
			}
			q.Set("offset", strconv.Itoa(startOffset+page*pageSize))
		}
		items, err := client.Search(ctx, q)
		if err != nil {
			if page == 0 {
				return nil, err
			}
			settingsLog.Warn("torznab page failed, keeping earlier pages", "indexer", client.GetName(), "page", page+1, "error", err)
			break
		}
		if page == 0 && pageSize <= 0 {
			// The indexer chose the page size; its first page shows it.
			pageSize = len(items)
		}
		added := 0
		for i := range items {
			key := items[i].Hash
			if key == "" {
				key = items[i].GUID
			}
			if key != "" {
				if _, ok := seen[key]; ok {
					continue
				}
				seen[key] = struct{}{}
			}
			results = append(results, items[i])
			added++
		}
		if added == 0 {
			if page > 0 {
				settingsLog.Debug("torznab paging stopped", "indexer", client.GetName(), "page", page+1, "reason", "no_new_results", "returned", len(items))
			}
			break
		}
	}
	return results, nil
}
