package anidb

import (
	"sync"
	"testing"
)

func TestAniDBTVDBEpisodeMapsResultGetByAniDBIdConcurrent(t *testing.T) {
	r := &AniDBTVDBEpisodeMapsResult{AniDBTVDBEpisodeMaps: AniDBTVDBEpisodeMaps{
		{AniDBId: "1", TVDBId: "10", AniDBSeason: 1, TVDBSeason: 1},
		{AniDBId: "2", TVDBId: "10", AniDBSeason: 1, TVDBSeason: 1},
	}}

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if m := r.GetByAniDBId("2"); m == nil || m.AniDBId != "2" || m.Part != 2 {
				t.Errorf("got %+v, want anidb id 2 part 2", m)
			}
		})
		wg.Go(func() {
			if groups := r.GroupByAniDBId(); len(groups) != 2 {
				t.Errorf("got %d groups, want 2", len(groups))
			}
		})
	}
	wg.Wait()
}
