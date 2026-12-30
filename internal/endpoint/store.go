package endpoint

import (
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/buddy"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/kv"
	"github.com/MunifTanjim/stremthru/internal/peer_token"
	"github.com/MunifTanjim/stremthru/internal/server"
	"github.com/MunifTanjim/stremthru/internal/shared"
	storecontext "github.com/MunifTanjim/stremthru/internal/store/context"
	store_util "github.com/MunifTanjim/stremthru/internal/store/util"
	store_video "github.com/MunifTanjim/stremthru/internal/store/video"
	"github.com/MunifTanjim/stremthru/internal/torrent_info"
	"github.com/MunifTanjim/stremthru/internal/torz"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/MunifTanjim/stremthru/store"
)

var addMagnetMultipartMaxMemory = util.ToBytes("512KB")

func getUser(ctx *storecontext.Context) (*store.User, error) {
	params := &store.GetUserParams{}
	params.APIKey = ctx.StoreAuthToken
	return ctx.Store.GetUser(params)
}

func handleStoreUser(w http.ResponseWriter, r *http.Request) {
	if !shared.IsMethod(r, http.MethodGet) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	ctx := storecontext.Get(r)
	user, err := getUser(ctx)
	SendResponse(w, r, 200, user, err)
}

type AddMagnetPayload struct {
	Magnet  string `json:"magnet"`
	Torrent string `json:"torrent"`
}

func checkMagnet(r *http.Request, ctx *storecontext.Context, magnets []string, sid string, localOnly bool) (*store.CheckMagnetData, error) {
	log := server.GetReqCtx(r).Log

	basicInfoByHashCh := make(chan map[string]torrent_info.BasicInfo, 1)
	go func() {
		hashes := make([]string, 0, len(magnets))
		for _, m := range magnets {
			if magnet, err := core.ParseMagnetLink(m); err == nil && magnet.Hash != "" {
				hashes = append(hashes, magnet.Hash)
			}
		}
		data, err := torrent_info.GetBasicInfoByHash(hashes)
		if err != nil {
			log.Error("failed to get basic info by hashes", "error", err)
		}
		basicInfoByHashCh <- data
	}()

	params := &store.CheckMagnetParams{}
	params.APIKey = ctx.StoreAuthToken
	params.Magnets = magnets
	params.SId = sid
	params.LocalOnly = localOnly
	if ctx.ClientIP != "" {
		params.ClientIP = ctx.ClientIP
	}
	params.IsTrustedRequest, _ = peer_token.IsValid(peer_token.ExtractFromRequest(r))
	data, err := ctx.Store.CheckMagnet(params)
	if err != nil {
		return nil, err
	}
	if data.Items == nil {
		data.Items = []store.CheckMagnetDataItem{}
	}
	basicInfoByHash := <-basicInfoByHashCh
	for i := range data.Items {
		item := &data.Items[i]
		item.Hash = strings.ToLower(item.Hash)
		if info, ok := basicInfoByHash[item.Hash]; ok {
			item.Name = info.TorrentTitle
		}
	}
	return data, err
}

type TrackMagnetPayload struct {
	TorrentInfoCategory torrent_info.TorrentInfoCategory `json:"tinfo_category"`
	TorrentInfos        []buddy.TorrentInfoInput         `json:"tinfos"`
	Cached              map[string]bool                  `json:"cached"`
}

type TrackMagnetData struct {
}

func hadleStoreMagnetsTrack(w http.ResponseWriter, r *http.Request) {
	if !shared.IsMethod(r, http.MethodPost) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	ctx := storecontext.Get(r)

	log := server.GetReqCtx(r).Log

	isValidToken, err := peer_token.IsValid(peer_token.ExtractFromRequest(r))
	if err != nil {
		log.Error("failed to validate peer token", "error", err)
		SendError(w, r, err)
		return
	}
	if !isValidToken {
		shared.ErrorUnauthorized(r).Send(w, r)
		return
	}

	payload := &TrackMagnetPayload{}
	if err := shared.ReadRequestBodyJSON(r, payload); err != nil {
		SendError(w, r, err)
		return
	}

	go buddy.BulkTrackMagnet(ctx.Store, payload.TorrentInfos, payload.Cached, payload.TorrentInfoCategory, ctx.StoreAuthToken)

	SendResponse(w, r, 202, &TrackMagnetData{}, nil)
}

func handleStoreMagnetsCheck(w http.ResponseWriter, r *http.Request) {
	if shared.IsMethod(r, http.MethodPost) {
		hadleStoreMagnetsTrack(w, r)
		return
	}

	if !shared.IsMethod(r, http.MethodGet) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	queryParams := r.URL.Query()
	magnet, ok := queryParams["magnet"]
	if !ok {
		shared.ErrorBadRequest(r, "missing magnet").Send(w, r)
		return
	}

	magnets := []string{}
	for _, m := range magnet {
		magnets = append(magnets, strings.FieldsFunc(m, func(r rune) bool {
			return r == ','
		})...)
	}

	rCtx := server.GetReqCtx(r)
	rCtx.ReqQuery.Set("magnet", "..."+strconv.Itoa(len(magnets))+" items...")

	if len(magnets) == 0 {
		shared.ErrorBadRequest(r, "missing magnet").Send(w, r)
		return
	}

	if len(magnets) > 500 {
		shared.ErrorBadRequest(r, "too many magnets, max allowed 500").Send(w, r)
		return
	}

	sid := queryParams.Get("sid")

	ctx := storecontext.Get(r)
	data, err := checkMagnet(r, ctx, magnets, sid, queryParams.Get("local_only") != "")
	SendResponse(w, r, 200, data, err)
}

func listMagnets(ctx *storecontext.Context, r *http.Request) (*store.ListMagnetsData, error) {
	queryParams := r.URL.Query()
	limit, err := GetQueryInt(queryParams, "limit", 100)
	if err != nil {
		return nil, shared.ErrorBadRequest(r, err.Error())
	}
	if limit > 500 {
		limit = 500
	}
	offset, err := GetQueryInt(queryParams, "offset", 0)
	if err != nil {
		return nil, shared.ErrorBadRequest(r, err.Error())
	}

	params := &store.ListMagnetsParams{
		Limit:    limit,
		Offset:   offset,
		ClientIP: ctx.ClientIP,
	}
	if v := queryParams.Get("bypass_cache"); v != "" {
		bypassCache, err := strconv.ParseBool(v)
		if err != nil {
			return nil, shared.ErrorBadRequest(r, "invalid bypass_cache")
		}
		params.BypassCache = &bypassCache
	}
	params.APIKey = ctx.StoreAuthToken
	data, err := ctx.Store.ListMagnets(params)

	if err == nil {
		if data.Items == nil {
			data.Items = []store.ListMagnetsDataItem{}
		}
		// lowercase before the recorder goroutine reads the items
		for i := range data.Items {
			data.Items[i].Hash = strings.ToLower(data.Items[i].Hash)
		}
		go store_util.RecordTorrentInfoFromListMagnets(ctx.Store.GetName().Code(), data.Items)
	}

	return data, err
}

func handleStoreMagnetsList(w http.ResponseWriter, r *http.Request) {
	if !shared.IsMethod(r, http.MethodGet) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	ctx := storecontext.Get(r)
	data, err := listMagnets(ctx, r)
	SendResponse(w, r, 200, data, err)
}

func addMagnet(ctx *storecontext.Context, magnet string, torrent *multipart.FileHeader) (*store.AddMagnetData, error) {
	params := &store.AddMagnetParams{}
	params.APIKey = ctx.StoreAuthToken
	params.Magnet = magnet
	if ctx.ClientIP != "" {
		params.ClientIP = ctx.ClientIP
	}
	if torrent != nil {
		params.Torrent = torrent
		if _, _, err := params.GetTorrentMeta(); err != nil {
			e := shared.ErrorBadRequest(nil, "invalid torrent file").WithCause(err)
			return nil, e
		}
	}
	data, err := ctx.Store.AddMagnet(params)
	torz.TrackAddMagnet(ctx, magnet, data, err)
	return data, err
}

func handleStoreMagnetAdd(w http.ResponseWriter, r *http.Request) {
	if !shared.IsMethod(r, http.MethodPost) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	log := server.GetReqCtx(r).Log

	var data *store.AddMagnetData
	var err error
	contentType := r.Header.Get("Content-Type")
	switch {
	case strings.Contains(contentType, "application/json"):
		payload := &AddMagnetPayload{}
		if err := shared.ReadRequestBodyJSON(r, payload); err != nil {
			SendError(w, r, err)
			return
		}

		if payload.Magnet == "" && payload.Torrent == "" {
			shared.ErrorBadRequest(r, "missing magnet link").Send(w, r)
			return
		}

		ctx := storecontext.Get(r)

		if payload.Magnet != "" {
			data, err = addMagnet(ctx, payload.Magnet, nil)
		} else if payload.Torrent != "" {
			magnet, fileHeader, fetchErr := shared.FetchTorrentFile(payload.Torrent, &shared.FetchTorrentFileOptions{
				SkipCache: true,
				Log:       log,
			})
			if fetchErr != nil {
				shared.ErrorBadRequest(r, "unable to fetch torrent file").WithCause(fetchErr).Send(w, r)
				return
			}
			if magnet != "" {
				data, err = addMagnet(ctx, magnet, nil)
			} else {
				data, err = addMagnet(ctx, "", fileHeader)
			}
		}

	case strings.Contains(contentType, "multipart/form-data"):
		r.Body = http.MaxBytesReader(w, r.Body, config.Torz.TorrentFileMaxSize)
		if err := r.ParseMultipartForm(addMagnetMultipartMaxMemory); err != nil {
			SendError(w, r, err)
			return
		}

		var fileHeader *multipart.FileHeader
		if r.MultipartForm.File != nil {
			fileHeaders := r.MultipartForm.File["torrent"]
			if len(fileHeaders) == 0 {
				shared.ErrorBadRequest(r, "missing torrent file").Send(w, r)
				return
			}
			if len(fileHeaders) > 1 {
				shared.ErrorBadRequest(r, "multiple torrent files provided").Send(w, r)
				return
			}
			fileHeader = fileHeaders[0]
		}

		ctx := storecontext.Get(r)
		data, err = addMagnet(ctx, "", fileHeader)

	default:
		shared.ErrorUnsupportedMediaType(r).Send(w, r)
		return
	}

	if err == nil && data != nil {
		data.Hash = strings.ToLower(data.Hash)
		if data.Files == nil {
			data.Files = []store.MagnetFile{}
		}
	}
	SendResponse(w, r, 201, data, err)
}

func handleStoreMagnets(w http.ResponseWriter, r *http.Request) {
	if shared.IsMethod(r, http.MethodGet) {
		handleStoreMagnetsList(w, r)
		return
	}

	if shared.IsMethod(r, http.MethodPost) {
		handleStoreMagnetAdd(w, r)
		return
	}

	shared.ErrorMethodNotAllowed(r).Send(w, r)
}

func getMagnet(ctx *storecontext.Context, magnetId string) (*store.GetMagnetData, error) {
	params := &store.GetMagnetParams{}
	params.APIKey = ctx.StoreAuthToken
	params.Id = magnetId
	if ctx.ClientIP != "" {
		params.ClientIP = ctx.ClientIP
	}
	data, err := ctx.Store.GetMagnet(params)
	if err == nil {
		buddy.TrackMagnet(ctx.Store, data.Hash, data.Name, data.Size, data.Private, data.Files, "", data.Status != store.MagnetStatusDownloaded, ctx.StoreAuthToken)
	}
	return data, err
}

func handleStoreMagnetGet(w http.ResponseWriter, r *http.Request) {
	if !shared.IsMethod(r, http.MethodGet) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	magnetId := r.PathValue("magnetId")
	if magnetId == "" {
		shared.ErrorBadRequest(r, "missing magnetId").Send(w, r)
		return
	}

	ctx := storecontext.Get(r)
	data, err := getMagnet(ctx, magnetId)
	if err == nil && data != nil {
		data.Hash = strings.ToLower(data.Hash)
	}
	SendResponse(w, r, 200, data, err)
}

func removeMagnet(ctx *storecontext.Context, magnetId string) (*store.RemoveMagnetData, error) {
	params := &store.RemoveMagnetParams{}
	params.APIKey = ctx.StoreAuthToken
	params.Id = magnetId
	return ctx.Store.RemoveMagnet(params)
}

func handleStoreMagnetRemove(w http.ResponseWriter, r *http.Request) {
	if !shared.IsMethod(r, http.MethodDelete) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	magnetId := r.PathValue("magnetId")
	if magnetId == "" {
		shared.ErrorBadRequest(r, "missing magnetId").Send(w, r)
		return
	}

	ctx := storecontext.Get(r)
	data, err := removeMagnet(ctx, magnetId)
	SendResponse(w, r, 200, data, err)
}

func handleStoreMagnet(w http.ResponseWriter, r *http.Request) {
	if shared.IsMethod(r, http.MethodGet) {
		handleStoreMagnetGet(w, r)
		return
	}

	if shared.IsMethod(r, http.MethodDelete) {
		handleStoreMagnetRemove(w, r)
		return
	}

	shared.ErrorMethodNotAllowed(r).Send(w, r)
}

type GenerateLinkPayload struct {
	Link string `json:"link"`
}

func handleStoreLinkGenerate(w http.ResponseWriter, r *http.Request) {
	if !shared.IsMethod(r, http.MethodPost) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	payload := &GenerateLinkPayload{}
	err := shared.ReadRequestBodyJSON(r, payload)
	if err != nil {
		SendError(w, r, err)
		return
	}

	ctx := storecontext.Get(r)
	link, err := shared.GenerateStremThruLink(r, ctx, payload.Link, "")
	if err == nil && link != nil {
		go torz.TryQueueMediaInfoProbe(ctx, payload.Link, link)
	}
	SendResponse(w, r, 200, link, err)
}

type contentProxyConnection struct {
	IP   string `json:"ip"`
	Link string `json:"link"`
}

var contentProxyConnectionStore = kv.NewKVStore[contentProxyConnection](&kv.KVStoreConfig{
	Type: "cproxyconn",
})

func handleStatic(w http.ResponseWriter, r *http.Request) {
	if !shared.IsMethod(r, http.MethodGet) && !shared.IsMethod(r, http.MethodHead) {
		shared.ErrorMethodNotAllowed(r).Send(w, r)
		return
	}

	video := r.PathValue("video")

	if err := store_video.Serve(video, w, r); err != nil {
		SendError(w, r, err)
	}
}

func AddStoreEndpoints(mux *http.ServeMux) {
	withCors := server.Middleware(shared.EnableCORS)
	withStore := server.Middleware(StoreContext, RequireStore)

	mux.HandleFunc("/v0/store/user", withStore(handleStoreUser))

	if config.Feature.HasTorz() {
		mux.HandleFunc("/v0/store/magnets", withStore(handleStoreMagnets))
		mux.HandleFunc("/v0/store/magnets/check", withStore(handleStoreMagnetsCheck))
		mux.HandleFunc("/v0/store/magnets/{magnetId}", withStore(handleStoreMagnet))
		mux.HandleFunc("/v0/store/link/generate", withStore(handleStoreLinkGenerate))
	}

	mux.HandleFunc("/v0/store/_/static/{video}", withCors(handleStatic))
}
