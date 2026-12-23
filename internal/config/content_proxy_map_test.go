package config

import (
	"strconv"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStoreContentProxyMapIsEnabled(t *testing.T) {
	assert.True(t, StoreContentProxyMap{}.IsEnabled("realdebrid"))
	assert.True(t, StoreContentProxyMap{}.IsEnabled("*"))

	scp := StoreContentProxyMap{"*": false, "torbox": true}
	assert.False(t, scp.IsEnabled("realdebrid"))
	assert.True(t, scp.IsEnabled("torbox"))
	assert.Equal(t, 2, len(scp), "lookup must not write to the map")
}

func TestContentProxyConnectionLimitMapGet(t *testing.T) {
	assert.Equal(t, 0, ContentProxyConnectionLimitMap{}.Get("alice"))

	cpcl := ContentProxyConnectionLimitMap{"*": 2, "bob": 5}
	assert.Equal(t, 2, cpcl.Get("alice"))
	assert.Equal(t, 5, cpcl.Get("bob"))
	assert.Equal(t, 2, len(cpcl), "lookup must not write to the map")
}

func TestContentProxyMapsConcurrentLookup(t *testing.T) {
	scp := StoreContentProxyMap{"torbox": false}
	cpcl := ContentProxyConnectionLimitMap{"bob": 5}

	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 1000 {
				name := strconv.Itoa(g*1000 + i)
				assert.True(t, scp.IsEnabled(name))
				assert.Equal(t, 0, cpcl.Get(name))
			}
		})
	}
	wg.Wait()
}
