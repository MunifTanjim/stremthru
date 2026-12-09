package dash_api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/MunifTanjim/stremthru/internal/ratelimit"
	torznab_indexer "github.com/MunifTanjim/stremthru/internal/torznab/indexer"
)

type TorznabIndexerResponse struct {
	Id                int64                    `json:"id"`
	Type              string                   `json:"type"`
	Name              string                   `json:"name"`
	URL               string                   `json:"url"`
	IsValid           bool                     `json:"is_valid"`
	RateLimitConfigId *string                  `json:"rate_limit_config_id"`
	SearchMode        string                   `json:"search_mode"`
	Disabled          bool                     `json:"disabled"`
	OnlyAnime         bool                     `json:"only_anime"`
	ScrapeFeed        bool                     `json:"scrape_feed"`
	FeedOnly          bool                     `json:"feed_only"`
	Settings          torznab_indexer.Settings `json:"settings"`
	CreatedAt         string                   `json:"created_at"`
	UpdatedAt         string                   `json:"updated_at"`
}

func toTorznabIndexerResponse(item *torznab_indexer.TorznabIndexer) TorznabIndexerResponse {
	var rateLimitConfigId *string
	if item.RateLimitConfigId.Valid {
		rateLimitConfigId = &item.RateLimitConfigId.String
	}

	return TorznabIndexerResponse{
		Id:                item.Id,
		Type:              string(item.Type),
		Name:              item.Name,
		URL:               item.URL,
		RateLimitConfigId: rateLimitConfigId,
		SearchMode:        string(item.SearchMode),
		Disabled:          item.Disabled,
		OnlyAnime:         item.OnlyAnime,
		ScrapeFeed:        item.ScrapeFeed,
		FeedOnly:          item.FeedOnly,
		Settings:          item.Settings.Data,
		CreatedAt:         item.CAt.Format(time.RFC3339),
		UpdatedAt:         item.UAt.Format(time.RFC3339),
	}
}

func handleGetTorznabIndexers(w http.ResponseWriter, r *http.Request) {
	items, err := torznab_indexer.GetAll()
	if err != nil {
		SendError(w, r, err)
		return
	}

	data := make([]TorznabIndexerResponse, len(items))
	for i := range items {
		data[i] = toTorznabIndexerResponse(&items[i])
	}

	SendData(w, r, 200, data)
}

type CreateTorznabIndexerRequest struct {
	Type              torznab_indexer.IndexerType `json:"type"`
	URL               string                      `json:"url"`
	APIKey            string                      `json:"api_key"`
	Name              string                      `json:"name,omitempty"`
	RateLimitConfigId *string                     `json:"rate_limit_config_id"`
	SearchMode        torznab_indexer.SearchMode  `json:"search_mode"`
	OnlyAnime         bool                        `json:"only_anime"`
	ScrapeFeed        bool                        `json:"scrape_feed"`
	Settings          *torznab_indexer.Settings   `json:"settings"`
}

var ErrorInvalidTorznabCredentials = errors.New("invalid torznab credentials or connection failed")

func handleCreateTorznabIndexer(w http.ResponseWriter, r *http.Request) {
	request := &CreateTorznabIndexerRequest{}
	if err := ReadRequestBodyJSON(r, request); err != nil {
		SendError(w, r, err)
		return
	}

	errs := []Error{}
	if request.URL == "" {
		errs = append(errs, Error{
			Location: "url",
			Message:  "missing url",
		})
	}
	if len(errs) > 0 {
		ErrorBadRequest(r).Append(errs...).Send(w, r)
		return
	}

	indexerType := request.Type
	if indexerType == "" {
		indexerType = torznab_indexer.IndexerTypeJackett
	}

	indexer, err := torznab_indexer.NewTorznabIndexer(indexerType, request.URL, request.APIKey)
	if err != nil {
		ErrorBadRequest(r).WithMessage("Invalid Torznab URL").WithCause(err).Send(w, r)
		return
	}

	if request.Name != "" {
		indexer.Name = request.Name
	}

	if request.SearchMode != "" {
		indexer.SearchMode = request.SearchMode
	} else {
		indexer.SearchMode = torznab_indexer.SearchModeAuto
	}

	indexer.OnlyAnime = request.OnlyAnime
	indexer.ScrapeFeed = request.ScrapeFeed

	if request.Settings != nil {
		if err := request.Settings.Validate(); err != nil {
			ErrorBadRequest(r).Append(Error{
				Location: "settings",
				Message:  err.Error(),
			}).Send(w, r)
			return
		}
		indexer.Settings.Data = *request.Settings
	}

	if !indexer.SearchMode.IsValid() {
		ErrorBadRequest(r).Append(Error{
			Location: "search_mode",
			Message:  "invalid search mode",
		}).Send(w, r)
		return
	}

	if request.RateLimitConfigId != nil && *request.RateLimitConfigId != "" {
		if rlc, err := ratelimit.GetById(*request.RateLimitConfigId); err != nil {
			SendError(w, r, err)
			return
		} else if rlc == nil {
			ErrorBadRequest(r).Append(Error{
				Location: "rate_limit_config_id",
				Message:  "rate limit config not found",
			}).Send(w, r)
			return
		}
		indexer.RateLimitConfigId = sql.NullString{
			String: *request.RateLimitConfigId,
			Valid:  true,
		}
	}

	if err := indexer.Validate(); err != nil {
		ErrorBadRequest(r).WithMessage("Invalid Torznab URL or API key").Send(w, r)
		return
	}

	if err := indexer.Insert(); err != nil {
		SendError(w, r, err)
		return
	}

	SendData(w, r, 201, toTorznabIndexerResponse(indexer))
}

func parseTorznabIndexerId(r *http.Request) (int64, error) {
	return strconv.ParseInt(r.PathValue("id"), 10, 64)
}

func handleGetTorznabIndexer(w http.ResponseWriter, r *http.Request) {
	id, err := parseTorznabIndexerId(r)
	if err != nil {
		ErrorBadRequest(r).WithMessage("invalid id").Send(w, r)
		return
	}

	indexer, err := torznab_indexer.GetById(id)
	if err != nil {
		SendError(w, r, err)
		return
	}
	if indexer == nil {
		ErrorNotFound(r).WithMessage("torznab indexer not found").Send(w, r)
		return
	}

	SendData(w, r, 200, toTorznabIndexerResponse(indexer))
}

type UpdateTorznabIndexerRequest struct {
	APIKey            string                     `json:"api_key"`
	Name              string                     `json:"name,omitempty"`
	RateLimitConfigId *string                    `json:"rate_limit_config_id"`
	SearchMode        torznab_indexer.SearchMode `json:"search_mode"`
	OnlyAnime         bool                       `json:"only_anime"`
	ScrapeFeed        bool                       `json:"scrape_feed"`
	Settings          *torznab_indexer.Settings  `json:"settings"`
}

func handleUpdateTorznabIndexer(w http.ResponseWriter, r *http.Request) {
	id, err := parseTorznabIndexerId(r)
	if err != nil {
		ErrorBadRequest(r).WithMessage("invalid id").Send(w, r)
		return
	}

	request := &UpdateTorznabIndexerRequest{}
	if err := ReadRequestBodyJSON(r, request); err != nil {
		SendError(w, r, err)
		return
	}

	indexer, err := torznab_indexer.GetById(id)
	if err != nil {
		SendError(w, r, err)
		return
	}
	if indexer == nil {
		ErrorNotFound(r).WithMessage("indexer not found").Send(w, r)
		return
	}

	if request.APIKey != "" {
		if err := indexer.SetAPIKey(request.APIKey); err != nil {
			SendError(w, r, err)
			return
		}
	}

	if request.Name != "" {
		indexer.Name = request.Name
	}

	if request.SearchMode != "" {
		indexer.SearchMode = request.SearchMode
	}

	indexer.OnlyAnime = request.OnlyAnime
	indexer.ScrapeFeed = request.ScrapeFeed

	if request.Settings != nil {
		if err := request.Settings.Validate(); err != nil {
			ErrorBadRequest(r).Append(Error{
				Location: "settings",
				Message:  err.Error(),
			}).Send(w, r)
			return
		}
		indexer.Settings.Data = *request.Settings
	}

	if !indexer.SearchMode.IsValid() {
		ErrorBadRequest(r).Append(Error{
			Location: "search_mode",
			Message:  "invalid search mode",
		}).Send(w, r)
		return
	}

	if request.RateLimitConfigId == nil || *request.RateLimitConfigId == "" {
		indexer.RateLimitConfigId = sql.NullString{Valid: false}
	} else if config, err := ratelimit.GetById(*request.RateLimitConfigId); err != nil {
		SendError(w, r, err)
		return
	} else if config == nil {
		ErrorBadRequest(r).Append(Error{
			Location: "rate_limit_config_id",
			Message:  "rate limit config not found",
		}).Send(w, r)
		return
	} else {
		indexer.RateLimitConfigId = sql.NullString{
			String: *request.RateLimitConfigId,
			Valid:  true,
		}
	}

	if err := indexer.Validate(); err != nil {
		ErrorBadRequest(r).WithMessage("Invalid Torznab API key").Send(w, r)
		return
	}

	if err := indexer.Update(); err != nil {
		SendError(w, r, err)
		return
	}

	SendData(w, r, 200, toTorznabIndexerResponse(indexer))
}

func handleDeleteTorznabIndexer(w http.ResponseWriter, r *http.Request) {
	id, err := parseTorznabIndexerId(r)
	if err != nil {
		ErrorBadRequest(r).WithMessage("invalid id").Send(w, r)
		return
	}

	existing, err := torznab_indexer.GetById(id)
	if err != nil {
		SendError(w, r, err)
		return
	}
	if existing == nil {
		ErrorNotFound(r).WithMessage("torznab indexer not found").Send(w, r)
		return
	}

	if err := torznab_indexer.Delete(id); err != nil {
		SendError(w, r, err)
		return
	}

	SendData(w, r, 204, nil)
}

func handleTestTorznabIndexer(w http.ResponseWriter, r *http.Request) {
	id, err := parseTorznabIndexerId(r)
	if err != nil {
		ErrorBadRequest(r).WithMessage("invalid id").Send(w, r)
		return
	}

	indexer, err := torznab_indexer.GetById(id)
	if err != nil {
		SendError(w, r, err)
		return
	}
	if indexer == nil {
		ErrorNotFound(r).WithMessage("torznab indexer not found").Send(w, r)
		return
	}

	if err := indexer.Validate(); err != nil {
		ErrorBadRequest(r).WithMessage("Connection test failed").Send(w, r)
		return
	}

	SendData(w, r, 200, toTorznabIndexerResponse(indexer))
}

func handleToggleTorznabIndexer(w http.ResponseWriter, r *http.Request) {
	id, err := parseTorznabIndexerId(r)
	if err != nil {
		ErrorBadRequest(r).WithMessage("invalid id").Send(w, r)
		return
	}

	indexer, err := torznab_indexer.GetById(id)
	if err != nil {
		SendError(w, r, err)
		return
	}
	if indexer == nil {
		ErrorNotFound(r).WithMessage("torznab indexer not found").Send(w, r)
		return
	}

	// Cycle the power state: enabled -> feed-only -> disabled -> enabled.
	switch {
	case !indexer.Disabled:
		indexer.Disabled, indexer.FeedOnly = true, true
	case indexer.FeedOnly:
		indexer.FeedOnly = false
	default:
		indexer.Disabled = false
	}
	if err := torznab_indexer.SetState(id, indexer.Disabled, indexer.FeedOnly); err != nil {
		SendError(w, r, err)
		return
	}

	SendData(w, r, 200, toTorznabIndexerResponse(indexer))
}

func AddVaultTorznabEndpoints(router *http.ServeMux) {
	authed := EnsureAuthed

	router.HandleFunc("/vault/torznab/indexers", authed(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleGetTorznabIndexers(w, r)
		case http.MethodPost:
			handleCreateTorznabIndexer(w, r)
		default:
			ErrorMethodNotAllowed(r).Send(w, r)
		}
	}))
	router.HandleFunc("/vault/torznab/indexers/{id}", authed(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handleGetTorznabIndexer(w, r)
		case http.MethodPatch:
			handleUpdateTorznabIndexer(w, r)
		case http.MethodDelete:
			handleDeleteTorznabIndexer(w, r)
		default:
			ErrorMethodNotAllowed(r).Send(w, r)
		}
	}))
	router.HandleFunc("/vault/torznab/indexers/{id}/test", authed(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handleTestTorznabIndexer(w, r)
		default:
			ErrorMethodNotAllowed(r).Send(w, r)
		}
	}))
	router.HandleFunc("/vault/torznab/indexers/{id}/toggle", authed(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			handleToggleTorznabIndexer(w, r)
		default:
			ErrorMethodNotAllowed(r).Send(w, r)
		}
	}))
}
