package debridlink

import (
	"net/http"
	"time"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/buddy"
	"github.com/MunifTanjim/stremthru/internal/cache"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/MunifTanjim/stremthru/store"
	"github.com/MunifTanjim/stremthru/store/stats"
)

type StoreClientConfig struct {
	HTTPClient *http.Client
	UserAgent  string
}

type StoreClient struct {
	Name                    store.StoreName
	client                  *APIClient
	subscriptionStatusCache cache.Cache[store.UserSubscriptionStatus]
}

func NewStoreClient(config *StoreClientConfig) *StoreClient {
	c := &StoreClient{}
	c.client = NewAPIClient(&APIClientConfig{
		HTTPClient: config.HTTPClient,
		UserAgent:  config.UserAgent,
	})
	c.Name = store.StoreNameDebridLink

	c.subscriptionStatusCache = cache.NewLRUCache[store.UserSubscriptionStatus](&cache.CacheConfig{
		Name:     "store:debridlink:subscriptionStatus",
		Lifetime: 5 * time.Minute,
	})

	return c
}

func (c *StoreClient) GetName() store.StoreName {
	return c.Name
}

func (c *StoreClient) GetUser(params *store.GetUserParams) (*store.User, error) {
	start := time.Now()
	res, err := c.client.GetAccountInfo(&GetAccountInfoParams{
		Ctx: params.Ctx,
	})
	stats.Record(c.Name, "get_user", time.Since(start), err != nil)
	if err != nil {
		return nil, err
	}
	data := &store.User{
		Id:    res.Data.Username,
		Email: res.Data.Email,
	}
	if res.Data.PremiumLeft != 0 {
		data.SubscriptionStatus = store.UserSubscriptionStatusPremium
	} else {
		data.SubscriptionStatus = store.UserSubscriptionStatusExpired
	}
	return data, err
}

func (c *StoreClient) assertValidSubscription(apiKey string) error {
	var status store.UserSubscriptionStatus
	if !c.subscriptionStatusCache.Get(apiKey, &status) {
		params := &store.GetUserParams{}
		params.APIKey = apiKey
		user, err := c.GetUser(params)
		if err != nil {
			return err
		}
		status = user.SubscriptionStatus
		if err := c.subscriptionStatusCache.Add(apiKey, status); err != nil {
			return err
		}
	}
	if status == store.UserSubscriptionStatusPremium {
		return nil
	}
	err := core.NewAPIError("forbidden")
	err.Code = core.ErrorCodeForbidden
	err.StatusCode = http.StatusForbidden
	return err
}

func (c *StoreClient) CheckMagnet(params *store.CheckMagnetParams) (*store.CheckMagnetData, error) {
	if !params.IsTrustedRequest {
		if err := c.assertValidSubscription(params.GetAPIKey(c.client.apiKey)); err != nil {
			return nil, err
		}
	}

	hashes := []string{}
	for _, m := range params.Magnets {
		magnet, err := core.ParseMagnetLink(m)
		if err != nil {
			return nil, err
		}
		hashes = append(hashes, magnet.Hash)
	}

	data, err := buddy.CheckMagnet(c, hashes, params.GetAPIKey(c.client.apiKey), params.ClientIP, params.SId, true)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (c *StoreClient) AddMagnet(params *store.AddMagnetParams) (*store.AddMagnetData, error) {
	var magnet *core.MagnetLink
	var isPrivate bool
	if params.Magnet != "" {
		m, err := core.ParseMagnetLink(params.Magnet)
		if err != nil {
			return nil, err
		}
		magnet = &m
	} else {
		mi, mii, err := params.GetTorrentMeta()
		if err != nil {
			return nil, err
		}
		isPrivate = util.PtrToBool(mii.Private, false)
		m, err := core.ParseMagnetLink(mi.HashInfoBytes().HexString())
		if err != nil {
			return nil, err
		}
		magnet = &m
	}
	ast_params := &AddSeedboxTorrentParams{
		Ctx:           params.Ctx,
		StructureType: SeedboxTorrentStructureTypeList,
		IP:            params.ClientIP,
	}
	if params.Magnet != "" {
		ast_params.Url = magnet.RawLink
	} else {
		ast_params.File = params.Torrent
	}
	start := time.Now()
	res, err := c.client.AddSeedboxTorrent(ast_params)
	stats.Record(c.Name, "add_torz", time.Since(start), err != nil)
	if err != nil {
		return nil, err
	}

	t := res.Data

	data := &store.AddMagnetData{
		Id:      t.Id,
		Hash:    t.HashString,
		Magnet:  magnet.Link,
		Name:    t.Name,
		Size:    t.TotalSize,
		Status:  store.MagnetStatusQueued,
		Private: isPrivate,
		Files:   []store.MagnetFile{},
		AddedAt: t.GetAddedAt(),
	}

	if t.DownloadPercent == 100 {
		data.Status = store.MagnetStatusDownloaded

		source := string(c.GetName().Code())
		for idx, f := range t.Files {
			file := &store.MagnetFile{
				Idx:    idx,
				Name:   f.Name,
				Size:   f.Size,
				Link:   f.DownloadUrl,
				Source: source,
			}

			data.Files = append(data.Files, *file)
		}
	}

	return data, nil
}

func (c *StoreClient) GetMagnet(params *store.GetMagnetParams) (*store.GetMagnetData, error) {
	start := time.Now()
	res, err := c.client.ListSeedboxTorrents(&ListSeedboxTorrentsParams{
		Ctx: params.Ctx,
		Ids: []string{params.Id},
		IP:  params.ClientIP,
	})
	stats.Record(c.Name, "get_torz", time.Since(start), err != nil)
	if err != nil {
		return nil, err
	}
	if len(res.Data.Value) != 1 || res.Data.Value[0].Id != params.Id {
		err := core.NewAPIError("not found")
		err.StatusCode = http.StatusNotFound
		err.StoreName = string(store.StoreNameDebridLink)
		return nil, err
	}
	t := res.Data.Value[0]
	data := &store.GetMagnetData{
		Id:      t.Id,
		Hash:    t.HashString,
		Name:    t.Name,
		Size:    t.TotalSize,
		Status:  store.MagnetStatusUnknown,
		Files:   []store.MagnetFile{},
		AddedAt: t.GetAddedAt(),
	}
	if t.DownloadPercent == 100 {
		data.Status = store.MagnetStatusDownloaded
	} else if t.DownloadPercent < 100 {
		data.Status = store.MagnetStatusDownloading
	}
	source := string(c.GetName().Code())
	for idx, f := range t.Files {
		file := &store.MagnetFile{
			Idx:    idx,
			Link:   f.DownloadUrl,
			Name:   f.Name,
			Size:   f.Size,
			Source: source,
		}

		data.Files = append(data.Files, *file)
	}

	return data, nil
}

func (c *StoreClient) ListMagnets(params *store.ListMagnetsParams) (*store.ListMagnetsData, error) {
	origLimit := params.Limit
	origOffset := params.Offset

	data := &store.ListMagnetsData{
		Items:      []store.ListMagnetsDataItem{},
		TotalItems: 0,
	}
	totalPages := 0
	// Debrid-Link reports only the page count. The item count is exact once
	// the last page has been read; before that it is the upper bound.
	totalItems := -1

	limit := LIST_SEEDBOX_TORRENTS_PER_PAGE_MAX
	page := origOffset / limit
	offsetInPage := origOffset % limit
	remainingItems := origLimit
	hasMore := true
	for hasMore {
		start := time.Now()
		res, err := c.client.ListSeedboxTorrents(&ListSeedboxTorrentsParams{
			Ctx:     params.Ctx,
			PerPage: limit,
			Page:    page,
			IP:      params.ClientIP,
		})
		stats.Record(c.Name, "list_torz", time.Since(start), err != nil)
		if err != nil {
			return nil, err
		}

		resItems := res.Data.Value
		totalPages = res.Data.Pagination.Pages
		totalResItems := len(resItems)
		if totalPages == 0 {
			totalItems = 0
		} else if page == totalPages-1 {
			totalItems = page*limit + totalResItems
		}
		if totalResItems == 0 {
			break
		}

		if offsetInPage != 0 {
			resItems = resItems[min(offsetInPage, totalResItems):]
			totalResItems = len(resItems)
			offsetInPage = 0
		}

		for _, t := range resItems[:min(totalResItems, remainingItems)] {
			item := &store.ListMagnetsDataItem{
				Id:      t.Id,
				Hash:    t.HashString,
				Name:    t.Name,
				Size:    t.TotalSize,
				Status:  store.MagnetStatusUnknown,
				AddedAt: t.GetAddedAt(),
			}
			if t.DownloadPercent == 100 {
				item.Status = store.MagnetStatusDownloaded
			} else if t.DownloadPercent < 100 {
				item.Status = store.MagnetStatusDownloading
			}

			data.Items = append(data.Items, *item)
		}

		page++
		remainingItems -= totalResItems
		hasMore = page < totalPages && remainingItems > 0
	}

	if totalItems < 0 {
		totalItems = totalPages * limit
	}
	data.TotalItems = totalItems

	return data, nil
}

func (c *StoreClient) RemoveMagnet(params *store.RemoveMagnetParams) (*store.RemoveMagnetData, error) {
	start := time.Now()
	res, err := c.client.RemoveSeedboxTorrents(&RemoveSeedboxTorrentParams{
		Ctx: params.Ctx,
		Ids: []string{params.Id},
	})
	stats.Record(c.Name, "remove_torz", time.Since(start), err != nil)
	if err != nil {
		return nil, err
	}
	data := &store.RemoveMagnetData{
		Id: res.Data[0],
	}
	return data, nil
}

func (c *StoreClient) GenerateLink(params *store.GenerateLinkParams) (*store.GenerateLinkData, error) {
	data := &store.GenerateLinkData{Link: params.Link}
	return data, nil
}

func (c *StoreClient) ListWebz(params *store.ListWebzParams) (*store.ListWebzData, error) {
	origLimit := params.Limit
	origOffset := params.Offset

	data := &store.ListWebzData{
		Items:      []store.ListWebzDataItem{},
		TotalItems: 0,
	}
	totalPages := 0
	// Debrid-Link reports only the page count. The item count is exact once
	// the last page has been read; before that it is the upper bound.
	totalItems := -1

	limit := LIST_SEEDBOX_TORRENTS_PER_PAGE_MAX
	page := origOffset / limit
	offsetInPage := origOffset % limit
	remainingItems := origLimit
	hasMore := true
	for hasMore {
		start := time.Now()
		res, err := c.client.ListDownloaderLinks(&ListDownloaderLinksParams{
			Ctx:     params.Ctx,
			PerPage: limit,
			Page:    page,
			IP:      params.ClientIP,
		})
		stats.Record(c.Name, "list_webz", time.Since(start), err != nil)
		if err != nil {
			return nil, err
		}

		resItems := res.Data.Value
		totalPages = res.Data.Pagination.Pages
		totalResItems := len(resItems)
		if totalPages == 0 {
			totalItems = 0
		} else if page == totalPages-1 {
			totalItems = page*limit + totalResItems
		}
		if totalResItems == 0 {
			break
		}

		if offsetInPage != 0 {
			resItems = resItems[min(offsetInPage, totalResItems):]
			totalResItems = len(resItems)
			offsetInPage = 0
		}

		for _, link := range resItems[:min(totalResItems, remainingItems)] {
			item := store.ListWebzDataItem{
				Id:      link.ID,
				Hash:    "",
				Name:    link.Name,
				Size:    link.Size,
				Status:  string(store.MagnetStatusUnknown),
				AddedAt: link.GetAddedAt(),
				Files:   []store.WebzFile{},
			}
			if link.IsProcessing {
				item.Status = string(store.MagnetStatusProcessing)
			} else if link.Expired {
				item.Status = string(store.MagnetStatusInvalid)
			} else if link.DownloadURL != "" {
				item.Status = string(store.MagnetStatusDownloaded)
				item.Files = append(item.Files, store.WebzFile{
					Idx:  0,
					Link: link.DownloadURL,
					Name: link.Name,
					Path: "/" + link.Name,
					Size: link.Size,
				})
			}

			data.Items = append(data.Items, item)
		}

		page++
		remainingItems -= totalResItems
		hasMore = page < totalPages && remainingItems > 0
	}

	if totalItems < 0 {
		totalItems = totalPages * limit
	}
	data.TotalItems = totalItems

	return data, nil
}

func (c *StoreClient) GetWebz(params *store.GetWebzParams) (*store.GetWebzData, error) {
	start := time.Now()
	res, err := c.client.ListDownloaderLinks(&ListDownloaderLinksParams{
		Ctx: params.Ctx,
		IDs: []string{params.Id},
		IP:  params.ClientIP,
	})
	stats.Record(c.Name, "get_webz", time.Since(start), err != nil)
	if err != nil {
		return nil, err
	}
	if len(res.Data.Value) != 1 || res.Data.Value[0].ID != params.Id {
		err := core.NewAPIError("not found")
		err.StatusCode = http.StatusNotFound
		err.StoreName = string(store.StoreNameDebridLink)
		return nil, err
	}
	link := res.Data.Value[0]
	data := &store.GetWebzData{
		Id:      link.ID,
		Hash:    "",
		Name:    link.Name,
		Size:    link.Size,
		Status:  string(store.MagnetStatusUnknown),
		AddedAt: link.GetAddedAt(),
		Files:   []store.WebzFile{},
	}
	if link.IsProcessing {
		data.Status = string(store.MagnetStatusProcessing)
	} else if link.Expired {
		data.Status = string(store.MagnetStatusInvalid)
	} else if link.DownloadURL != "" {
		data.Status = string(store.MagnetStatusDownloaded)
		data.Files = append(data.Files, store.WebzFile{
			Idx:  0,
			Link: link.DownloadURL,
			Name: link.Name,
			Path: "/" + link.Name,
			Size: link.Size,
		})
	}

	return data, nil
}
