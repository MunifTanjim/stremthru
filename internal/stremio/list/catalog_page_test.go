package stremio_list

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The page must hold the same items as filtering the whole list by genre and
// then cutting [skip, skip+100).
func TestCatalogPage(t *testing.T) {
	genreSets := [][]string{nil, {"Drama"}, {"Action", "Drama"}, {"Comedy"}}
	items := make([][]string, 350)
	for i := range items {
		items[i] = genreSets[i%len(genreSets)]
	}

	for _, genre := range []string{"", "Drama", "Comedy", "Horror"} {
		for _, skip := range []int{0, 1, 99, 100, 101, 150, 249, 250, 349, 350, 1000} {
			t.Run(genre+"/"+strconv.Itoa(skip), func(t *testing.T) {
				matching := []int{}
				for i, genres := range items {
					if genre == "" || slices.Contains(genres, genre) {
						matching = append(matching, i)
					}
				}
				expected := matching[min(skip, len(matching)):min(skip+catalogPageSize, len(matching))]

				page := newCatalogPage(&ExtraData{Skip: skip, Genre: genre})
				actual := []int{}
				for i, genres := range items {
					if page.include(func() []string { return genres }) {
						actual = append(actual, i)
					}
				}
				assert.Equal(t, expected, actual)
			})
		}
	}

	page := newCatalogPage(&ExtraData{Genre: "Drama"})
	assert.False(t, page.include(nil))
}
