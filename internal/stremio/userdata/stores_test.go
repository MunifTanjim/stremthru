package stremio_userdata

import (
	"errors"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/logger"
	"github.com/MunifTanjim/stremthru/store"
)

type failingStore struct {
	store.Store
	name store.StoreName
}

func (s failingStore) GetName() store.StoreName {
	return s.name
}

func (s failingStore) CheckMagnet(params *store.CheckMagnetParams) (*store.CheckMagnetData, error) {
	return nil, errors.New("forbidden")
}

func TestCheckMagnetConcurrentStoreErrors(t *testing.T) {
	names := []store.StoreName{
		store.StoreNameAlldebrid,
		store.StoreNameDebridLink,
		store.StoreNameEasyDebrid,
		store.StoreNameOffcloud,
		store.StoreNamePikPak,
		store.StoreNamePremiumize,
		store.StoreNameRealDebrid,
		store.StoreNameTorBox,
	}
	stores := make([]resolvedStore, len(names))
	for i, name := range names {
		stores[i] = resolvedStore{Store: failingStore{name: name}}
	}
	ud := &UserDataStores{stores: stores}
	log := logger.Scoped("test")

	for range 100 {
		res := ud.CheckMagnet(&store.CheckMagnetParams{Magnets: []string{"hash"}}, log)
		if !res.HasErr {
			t.Fatal("expected HasErr")
		}
		if len(res.HasErrByStoreCode) != len(names) {
			t.Fatalf("expected %d store errors, got %d", len(names), len(res.HasErrByStoreCode))
		}
	}
}
