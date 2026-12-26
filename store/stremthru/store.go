package stremthru

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/cache"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/job/job_queue"
	"github.com/MunifTanjim/stremthru/internal/newznab"
	usenetmanager "github.com/MunifTanjim/stremthru/internal/usenet/manager"
	"github.com/MunifTanjim/stremthru/internal/usenet/nzb_info"
	usenet_pool "github.com/MunifTanjim/stremthru/internal/usenet/pool"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/MunifTanjim/stremthru/store"
	"github.com/golang-jwt/jwt/v5"
)

var (
	_ store.Store     = (*StoreClient)(nil)
	_ store.NewzStore = (*StoreClient)(nil)
)

type StoreClientConfig struct {
}

type StoreClient struct {
	Name store.StoreName
}

func NewStoreClient(config *StoreClientConfig) *StoreClient {
	c := &StoreClient{}
	c.Name = store.StoreNameStremThru
	return c
}

func notImplementedError() error {
	err := core.NewStoreError("not implemented")
	err.StoreName = string(store.StoreNameStremThru)
	err.StatusCode = http.StatusNotImplemented
	return err
}

func notFoundError() error {
	err := core.NewStoreError("not found")
	err.StoreName = string(store.StoreNameStremThru)
	err.StatusCode = http.StatusNotFound
	return err
}

func invalidAPIKeyError() error {
	err := core.NewStoreError("invalid api key")
	err.StoreName = string(store.StoreNameStremThru)
	err.StatusCode = http.StatusForbidden
	return err
}

func (c *StoreClient) ensureAuthed(params *store.Ctx) (*util.BasicAuth, error) {
	ba, err := util.ParseBasicAuth(params.APIKey)
	if err != nil || ba.Password == "" || ba.Password != config.Auth.GetPassword(ba.Username) {
		return nil, invalidAPIKeyError()
	}
	return &ba, nil
}

func (c *StoreClient) GetName() store.StoreName {
	return c.Name
}

func (c *StoreClient) GetUser(params *store.GetUserParams) (*store.User, error) {
	ba, err := c.ensureAuthed(&params.Ctx)
	if err != nil {
		return nil, err
	}
	user := &store.User{
		Id:                 ba.Username,
		SubscriptionStatus: store.UserSubscriptionStatusPremium,
	}

	pool, err := usenetmanager.GetPool()
	if err == nil && pool != nil && pool.CountProviders() > 0 {
		user.HasUsenet = true
	}

	return user, nil
}

func (c *StoreClient) AddMagnet(params *store.AddMagnetParams) (*store.AddMagnetData, error) {
	return nil, notImplementedError()
}

func (c *StoreClient) CheckMagnet(params *store.CheckMagnetParams) (*store.CheckMagnetData, error) {
	return nil, notImplementedError()
}

func (c *StoreClient) GenerateLink(params *store.GenerateLinkParams) (*store.GenerateLinkData, error) {
	return nil, notImplementedError()
}

func (c *StoreClient) GetMagnet(params *store.GetMagnetParams) (*store.GetMagnetData, error) {
	return nil, notImplementedError()
}

func (c *StoreClient) ListMagnets(params *store.ListMagnetsParams) (*store.ListMagnetsData, error) {
	return nil, notImplementedError()
}

func (c *StoreClient) RemoveMagnet(params *store.RemoveMagnetParams) (*store.RemoveMagnetData, error) {
	return nil, notImplementedError()
}

func (c *StoreClient) CheckNewz(params *store.CheckNewzParams) (*store.CheckNewzData, error) {
	_, err := c.ensureAuthed(&params.Ctx)
	if err != nil {
		return nil, err
	}
	infoByHash, err := nzb_info.GetByHashes(params.Hashes)
	if err != nil {
		return nil, err
	}
	items := make([]store.CheckNewzDataItem, len(params.Hashes))
	for i, hash := range params.Hashes {
		item := store.CheckNewzDataItem{
			Hash:   hash,
			Status: store.NewzStatusUnknown,
		}
		if info, ok := infoByHash[hash]; ok && info.Streamable {
			item.Status = store.NewzStatusCached
			item.Files = flattenContentFiles(info.ContentFiles.Data, "")
		}
		items[i] = item
	}
	return &store.CheckNewzData{Items: items}, nil
}

func (c *StoreClient) AddNewz(params *store.AddNewzParams) (*store.AddNewzData, error) {
	ba, err := c.ensureAuthed(&params.Ctx)
	if err != nil {
		return nil, err
	}
	if params.Link == "" {
		err := core.NewStoreError("missing link")
		err.StoreName = string(store.StoreNameStremThru)
		err.StatusCode = http.StatusBadRequest
		return nil, err
	}

	link, indexerId := params.Link, int64(0)

	if u, err := url.Parse(link); err != nil {
		err := core.NewStoreError("invalid link").WithCause(err)
		err.StoreName = string(store.StoreNameStremThru)
		err.StatusCode = http.StatusBadRequest
		return nil, err
	} else if u.Host == config.BaseURL.Host {
		nzbId := u.Query().Get("id")
		if nzbIndexerId, nzbLink, err := newznab.StremThruIndexer.UnwrapLink(nzbId, false); err != nil {
			err := core.NewStoreError("invalid link").WithCause(err)
			err.StoreName = string(store.StoreNameStremThru)
			err.StatusCode = http.StatusBadRequest
			return nil, err
		} else {
			link = nzbLink.String()
			indexerId = nzbIndexerId
		}
	}

	id, err := nzb_info.QueueJob(ba.Username, "", link, "", 0, "", indexerId)
	if err != nil {
		return nil, err
	}

	data := &store.AddNewzData{
		Id:     id,
		Hash:   id,
		Status: store.NewzStatusQueued,
	}
	return data, nil
}

func flattenContentFiles(files []usenet_pool.NZBContentFile, parentPath string) []store.NewzFile {
	var result []store.NewzFile
	for _, f := range files {
		fileName := f.Name
		if parentPath == "" && f.Alias != "" {
			fileName = f.Alias
		}
		filePath := "/" + fileName
		if parentPath != "" {
			filePath = parentPath + "::" + filePath
		}
		if len(f.Files) > 0 {
			for _, f := range f.Parts {
				if f.Size == 0 || !f.Streamable {
					continue
				}
				partPath := "/" + f.Name
				if parentPath != "" {
					partPath = parentPath + "::" + partPath
				}
				result = append(result, store.NewzFile{
					Idx:  -1,
					Path: partPath,
					Name: filepath.Base(f.Name),
					Size: f.Size,
				})
			}
			result = append(result, flattenContentFiles(f.Files, filePath)...)
		} else {
			if f.Size == 0 || !f.Streamable {
				continue
			}
			result = append(result, store.NewzFile{
				Idx:  -1,
				Path: filePath,
				Name: filepath.Base(f.Name),
				Size: f.Size,
			})
		}
	}
	return result
}

func calculateNewzStatus(job_status string, info *nzb_info.NZBInfo) store.NewzStatus {
	if info != nil && info.Status != "" {
		return store.NewzStatus(info.Status)
	}
	switch job_queue.EntryStatus(job_status) {
	case job_queue.EntryStatusQueued:
		return store.NewzStatusQueued
	case job_queue.EntryStatusProcessing:
		return store.NewzStatusDownloading
	case job_queue.EntryStatusFailed:
		return store.NewzStatusQueued
	case job_queue.EntryStatusDead:
		return store.NewzStatusFailed
	case job_queue.EntryStatusDone:
		if info == nil {
			return store.NewzStatusInvalid
		}
		if info.Streamable {
			return store.NewzStatusDownloaded
		}
		return store.NewzStatusFailed
	default:
		if info != nil {
			if info.Streamable {
				return store.NewzStatusDownloaded
			}
			return store.NewzStatusFailed
		}
		return store.NewzStatusUnknown
	}
}

type LockedFileLink string

const lockedFileLinkPrefix = "stremthru://store/stremthru/"

func (l LockedFileLink) encodeData(id, path string) string {
	return util.Base64Encode(id + ":" + path)
}

func (l LockedFileLink) decodeData(encoded string) (id, path string, err error) {
	decoded, err := util.Base64Decode(encoded)
	if err != nil {
		return "", "", err
	}
	id, path, found := strings.Cut(decoded, ":")
	if !found {
		return "", "", errors.New("invalid locked file link")
	}
	return id, path, nil
}

func (l LockedFileLink) Create(id, path string) string {
	return lockedFileLinkPrefix + l.encodeData(id, path)
}

func (l LockedFileLink) Parse() (id, path string, err error) {
	encoded := strings.TrimPrefix(string(l), lockedFileLinkPrefix)
	return l.decodeData(encoded)
}

func (c *StoreClient) GetNewz(params *store.GetNewzParams) (*store.GetNewzData, error) {
	_, err := c.ensureAuthed(&params.Ctx)
	if err != nil {
		return nil, err
	}

	info, err := nzb_info.GetByHash(params.Id)
	if err != nil {
		return nil, err
	}
	job, err := nzb_info.GetJobById(params.Id)
	if err != nil {
		return nil, err
	}

	if info == nil && job == nil {
		return nil, notFoundError()
	}

	data := &store.GetNewzData{
		Status: store.NewzStatusUnknown,
		Files:  []store.NewzFile{},
	}
	if info != nil {
		data.Id = info.Hash
		data.Hash = info.Hash
		data.Name = info.Name
		data.Size = info.Size
		data.AddedAt = info.CAt.Time

		if info.Streamable {
			files := flattenContentFiles(info.ContentFiles.Data, "")
			for i := range files {
				file := &files[i]
				file.Link = LockedFileLink("").Create(info.Hash, file.Path)
			}
			data.Files = files
		}
		jobStatus := ""
		if job != nil {
			jobStatus = job.Status
		}
		data.Status = calculateNewzStatus(jobStatus, info)
	}

	if job != nil && info == nil {
		data.Id = job.Key
		data.Hash = job.Key
		data.Name = job.Payload.Data.Name
		data.Status = calculateNewzStatus(job.Status, nil)
		data.AddedAt = job.CreatedAt.Time
	}

	return data, nil
}

func (c *StoreClient) ListNewz(params *store.ListNewzParams) (*store.ListNewzData, error) {
	ba, err := c.ensureAuthed(&params.Ctx)
	if err != nil {
		return nil, err
	}
	limit := params.Limit
	if limit <= 0 {
		limit = 100
	}
	offset := max(params.Offset, 0)

	allInfos, err := nzb_info.GetAll()
	if err != nil {
		return nil, err
	}

	jobs, err := nzb_info.GetAllJob()
	if err != nil {
		return nil, err
	}
	jobByKey := make(map[string]nzb_info.JobEntry, len(jobs))
	for _, job := range jobs {
		// only own/legacy jobs may contribute a status to a visible row
		if job.Payload.Data.User != "" && job.Payload.Data.User != ba.Username {
			continue
		}
		jobByKey[job.Key] = job
	}

	seen := make(map[string]struct{}, len(allInfos))
	items := []store.ListNewzDataItem{}
	for _, info := range allInfos {
		seen[info.Hash] = struct{}{}
		// same rule as the stream handler: own rows plus legacy rows without a user
		if info.User != "" && info.User != ba.Username {
			continue
		}
		item := store.ListNewzDataItem{
			Id:      info.Hash,
			Hash:    info.Hash,
			Name:    info.Name,
			Size:    info.Size,
			Status:  store.NewzStatusDownloaded,
			AddedAt: info.CAt.Time,
		}
		jobStatus := ""
		if job, exists := jobByKey[info.Hash]; exists {
			jobStatus = job.Status
		}
		item.Status = calculateNewzStatus(jobStatus, &info)
		items = append(items, item)
	}

	for _, job := range jobs {
		if _, exists := seen[job.Key]; exists {
			continue
		}
		if job.Payload.Data.User != "" && job.Payload.Data.User != ba.Username {
			continue
		}
		items = append(items, store.ListNewzDataItem{
			Id:      job.Key,
			Hash:    job.Key,
			Name:    job.Payload.Data.Name,
			Status:  calculateNewzStatus(job.Status, nil),
			AddedAt: job.CreatedAt.Time,
		})
	}

	total := len(items)
	items = items[min(offset, total):min(offset+limit, total)]

	return &store.ListNewzData{
		Items:      items,
		TotalItems: total,
	}, nil
}

func (c *StoreClient) RemoveNewz(params *store.RemoveNewzParams) (*store.RemoveNewzData, error) {
	_, err := c.ensureAuthed(&params.Ctx)
	if err != nil {
		return nil, err
	}
	info, err := nzb_info.GetByHash(params.Id)
	if err != nil {
		return nil, err
	}

	if info != nil {
		if err := nzb_info.DeleteById(info.Id); err != nil {
			return nil, err
		}
	}

	err = nzb_info.DeleteJob(params.Id)
	if err != nil {
		return nil, err
	}

	return &store.RemoveNewzData{Id: params.Id}, nil
}

type newzStreamTokenData struct {
	EncLink   string `json:"enc_link"`
	EncFormat string `json:"enc_format"`
}

func (c *StoreClient) GenerateNewzLink(params *store.GenerateNewzLinkParams) (*store.GenerateNewzLinkData, error) {
	ba, err := c.ensureAuthed(&params.Ctx)
	if err != nil {
		return nil, err
	}
	id, path, err := LockedFileLink(params.Link).Parse()
	if err != nil {
		return nil, err
	}

	newz, err := c.GetNewz(&store.GetNewzParams{
		Ctx:      params.Ctx,
		Id:       id,
		ClientIP: params.ClientIP,
	})
	if err != nil {
		return nil, err
	}

	var file *store.NewzFile
	for i := range newz.Files {
		f := &newz.Files[i]
		if f.Path == path {
			file = f
			break
		}
	}

	if file == nil {
		return nil, notFoundError()
	}

	encLink, err := core.Encrypt(ba.Password, params.Link)
	if err != nil {
		return nil, err
	}

	claims := core.JWTClaims[newzStreamTokenData]{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "stremthru",
			Subject:   ba.Username,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(12 * time.Hour)),
		},
		Data: &newzStreamTokenData{
			EncLink:   encLink,
			EncFormat: core.EncryptionFormat,
		},
	}
	token, err := core.CreateJWT(ba.Password, claims)
	if err != nil {
		return nil, err
	}

	link := config.BaseURL.JoinPath("/v0/store/newz/stream", token, file.Name).String()

	return &store.GenerateNewzLinkData{Link: link}, nil
}

type unwrappedNewzStreamTokenData struct {
	User     string `json:"u"`
	ID       string `json:"id"`
	FilePath string `json:"fp"`
}

var newzStreamTokenDataCache = cache.NewCache[unwrappedNewzStreamTokenData](&cache.CacheConfig{
	Name:     "store:stremthru:newz-stream-token:v2",
	Lifetime: 30 * time.Minute,
})

func getUserCredsFromJWT(t *jwt.Token) (user, password string, err error) {
	user, err = t.Claims.GetSubject()
	if err != nil {
		return "", "", err
	}
	password = config.Auth.GetPassword(user)
	if password == "" {
		return "", "", fmt.Errorf("%w: unknown subject", jwt.ErrTokenInvalidClaims)
	}
	return user, password, nil
}

func UnwrapNewzStreamToken(encodedToken string) (user, id, path string, err error) {
	linkData := &unwrappedNewzStreamTokenData{}
	if found := newzStreamTokenDataCache.Get(encodedToken, linkData); found {
		return linkData.User, linkData.ID, linkData.FilePath, nil
	}

	claims := &core.JWTClaims[newzStreamTokenData]{}
	password := ""
	_, err = core.ParseJWT(func(t *jwt.Token) (any, error) {
		user, password, err = getUserCredsFromJWT(t)
		return []byte(password), err
	}, encodedToken, claims)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenInvalidClaims) {
			rerr := core.NewAPIError("unauthorized")
			rerr.StatusCode = http.StatusUnauthorized
			rerr.Cause = err
			err = rerr
		}

		return "", "", "", err
	}

	if claims.Data == nil {
		rerr := core.NewAPIError("unauthorized")
		rerr.StatusCode = http.StatusUnauthorized
		return "", "", "", rerr
	}

	link, err := core.Decrypt(password, claims.Data.EncLink)
	if err != nil {
		return "", "", "", core.NewMalformedTokenError(err)
	}

	id, path, err = LockedFileLink(link).Parse()
	if err != nil {
		return "", "", "", core.NewMalformedTokenError(err)
	}

	linkData.User = user
	linkData.ID = id
	linkData.FilePath = path

	newzStreamTokenDataCache.Add(encodedToken, *linkData)

	return linkData.User, linkData.ID, linkData.FilePath, nil
}
