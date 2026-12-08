package torznab_indexer

import "testing"

func TestPowerState(t *testing.T) {
	cases := []struct {
		disabled, feedOnly, scrapeFeed bool
		wantFeedOnly, wantActive       bool
	}{
		{false, false, false, false, true}, // green
		{true, true, false, true, true},    // yellow, independent of scrape_feed
		{true, true, true, true, true},     // yellow
		{true, false, true, false, false},  // red, even with scrape_feed
	}
	for _, c := range cases {
		i := TorznabIndexer{Disabled: c.disabled, FeedOnly: c.feedOnly, ScrapeFeed: c.scrapeFeed}
		if got := i.IsFeedOnly(); got != c.wantFeedOnly {
			t.Errorf("%+v: IsFeedOnly %v, want %v", c, got, c.wantFeedOnly)
		}
		if got := i.IsActive(); got != c.wantActive {
			t.Errorf("%+v: IsActive %v, want %v", c, got, c.wantActive)
		}
	}
}
