package torznab_indexer

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/MunifTanjim/stremthru/core"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/ratelimit"
	"github.com/MunifTanjim/stremthru/internal/torznab/generic"
	"github.com/MunifTanjim/stremthru/internal/torznab/jackett"
	rrl "github.com/nccapo/rate-limiter"
)

func encrypt(value string) (string, error) {
	return core.Encrypt(config.VaultSecret, value)
}

func decrypt(value string) (string, error) {
	return core.Decrypt(config.VaultSecret, value)
}

const TableName = "torznab_indexer"

type SearchMode string

const (
	SearchModeAuto  SearchMode = "auto"
	SearchModeQuery SearchMode = "query"
)

type IndexerType string

const (
	IndexerTypeGeneric IndexerType = "generic"
	IndexerTypeJackett IndexerType = "jackett"
)

func (sm SearchMode) IsValid() bool {
	switch sm {
	case SearchModeAuto, SearchModeQuery:
		return true
	default:
		return false
	}
}

func (it IndexerType) IsValid() bool {
	switch it {
	case IndexerTypeGeneric, IndexerTypeJackett:
		return true
	default:
		return false
	}
}

type TorznabIndexer struct {
	Id                int64
	Type              IndexerType
	Name              string
	URL               string
	APIKey            string
	RateLimitConfigId sql.NullString
	SearchMode        SearchMode
	Disabled          bool
	OnlyAnime         bool
	ScrapeFeed        bool
	// FeedOnly marks a disabled indexer that still searches feed titles.
	FeedOnly bool
	Settings db.JSONB[Settings]
	CAt      db.Timestamp
	UAt      db.Timestamp

	apikey string
}

type torznabIndexerRateLimiter struct {
	*ratelimit.Limiter
	prefix string
}

func (rl *torznabIndexerRateLimiter) Try() (*rrl.RateLimitResult, error) {
	return rl.Limiter.Try(rl.prefix)
}

func (rl *torznabIndexerRateLimiter) Wait() error {
	return rl.Limiter.Wait(rl.prefix)
}

// AllowPage reports whether one more search page may run now. A nil limiter
// (no rate limit configured) always allows.
func (rl *torznabIndexerRateLimiter) AllowPage() bool {
	if rl == nil {
		return true
	}
	result, err := rl.Try()
	return err == nil && result.Allowed
}

func (idxr TorznabIndexer) GetRateLimiter() (*torznabIndexerRateLimiter, error) {
	if !idxr.RateLimitConfigId.Valid {
		return nil, nil
	}
	rl, err := ratelimit.NewLimiterById(idxr.RateLimitConfigId.String)
	if err != nil {
		return nil, err
	}
	return &torznabIndexerRateLimiter{
		Limiter: rl,
		prefix:  fmt.Sprintf("torznab:%d", idxr.Id),
	}, nil
}

func NewTorznabIndexer(indexerType IndexerType, url, apiKey string) (*TorznabIndexer, error) {
	switch indexerType {
	case IndexerTypeGeneric:
		indexer := &TorznabIndexer{
			Type: indexerType,
			URL:  url,
		}
		err := indexer.SetAPIKey(apiKey)
		if err != nil {
			return nil, err
		}
		return indexer, nil
	case IndexerTypeJackett:
		u := jackett.TorznabURL(url)
		if err := u.Parse(); err != nil {
			return nil, fmt.Errorf("invalid torznab url: %w", err)
		}

		indexer := &TorznabIndexer{
			Type: indexerType,
			URL:  url,
		}
		err := indexer.SetAPIKey(apiKey)
		if err != nil {
			return nil, err
		}
		return indexer, nil
	default:
		return nil, fmt.Errorf("unsupported indexer type: %s", indexerType)
	}
}

func (i *TorznabIndexer) SetAPIKey(apiKey string) error {
	if apiKey == "" {
		return nil
	}
	encAPIKey, err := encrypt(apiKey)
	if err != nil {
		return err
	}
	i.APIKey = encAPIKey
	i.apikey = apiKey
	return nil
}

func (i *TorznabIndexer) GetAPIKey() (string, error) {
	if i.APIKey == "" {
		return "", nil
	}
	if i.apikey == "" {
		apikey, err := decrypt(i.APIKey)
		if err != nil {
			return "", err
		}
		i.apikey = apikey
	}
	return i.apikey, nil
}

func (i *TorznabIndexer) Validate() error {
	switch i.Type {
	case IndexerTypeGeneric:
		apiKey, err := i.GetAPIKey()
		if err != nil {
			return fmt.Errorf("failed to decrypt api key: %w", err)
		}

		client := generic.NewClient(&generic.TorznabClientConfig{
			BaseURL: i.URL,
			APIKey:  apiKey,
			ID:      i.Id,
			Name:    i.Name,
		})

		caps, err := client.GetCaps()
		if err != nil {
			return fmt.Errorf("failed to fetch capabilities: %w", err)
		}

		if i.Name == "" {
			if caps.Server.Title != "" {
				i.Name = caps.Server.Title
			} else {
				i.Name = client.BaseURL.Host
			}
		}

		return nil
	case IndexerTypeJackett:
		u := jackett.TorznabURL(i.URL)
		if err := u.Parse(); err != nil {
			return fmt.Errorf("invalid torznab url: %w", err)
		}

		apiKey, err := i.GetAPIKey()
		if err != nil {
			return fmt.Errorf("failed to decrypt api key: %w", err)
		}

		client := jackett.NewClient(&jackett.ClientConfig{
			BaseURL: u.BaseURL,
			APIKey:  apiKey,
		})

		torznabClient := client.GetTorznabClient(u.IndexerId)

		_, err = torznabClient.GetCaps()
		if err != nil {
			return fmt.Errorf("failed to fetch capabilities: %w", err)
		}

		if i.Name == "" {
			i.Name = jackett.GetIndexerName(u.IndexerId)
		}

		return nil
	default:
		return fmt.Errorf("unsupported indexer type: %s", i.Type)
	}
}

var Column = struct {
	Id                string
	Type              string
	Name              string
	URL               string
	APIKey            string
	RateLimitConfigId string
	SearchMode        string
	Disabled          string
	OnlyAnime         string
	ScrapeFeed        string
	FeedOnly          string
	Settings          string
	CAt               string
	UAt               string
}{
	Id:                "id",
	Type:              "type",
	Name:              "name",
	URL:               "url",
	APIKey:            "api_key",
	RateLimitConfigId: "rate_limit_config_id",
	SearchMode:        "search_mode",
	Disabled:          "disabled",
	OnlyAnime:         "only_anime",
	ScrapeFeed:        "scrape_feed",
	FeedOnly:          "feed_only",
	Settings:          "settings",
	CAt:               "cat",
	UAt:               "uat",
}

var columns = []string{
	Column.Id,
	Column.Type,
	Column.Name,
	Column.URL,
	Column.APIKey,
	Column.RateLimitConfigId,
	Column.SearchMode,
	Column.Disabled,
	Column.OnlyAnime,
	Column.ScrapeFeed,
	Column.FeedOnly,
	Column.Settings,
	Column.CAt,
	Column.UAt,
}

var query_exists = fmt.Sprintf(
	`SELECT 1 FROM %s`,
	TableName,
)

func Exists() bool {
	var one int
	err := db.QueryRow(query_exists).Scan(&one)
	return err == nil
}

var query_get_all = fmt.Sprintf(
	`SELECT %s FROM %s`,
	strings.Join(columns, ", "),
	TableName,
)

func GetAll() ([]TorznabIndexer, error) {
	rows, err := db.Query(query_get_all)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []TorznabIndexer{}
	for rows.Next() {
		item := TorznabIndexer{}
		if err := rows.Scan(&item.Id, &item.Type, &item.Name, &item.URL, &item.APIKey, &item.RateLimitConfigId, &item.SearchMode, &item.Disabled, &item.OnlyAnime, &item.ScrapeFeed, &item.FeedOnly, &item.Settings, &item.CAt, &item.UAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

var query_get_all_enabled = fmt.Sprintf(
	`SELECT %s FROM %s WHERE %s = %s`,
	strings.Join(columns, ", "),
	TableName,
	Column.Disabled,
	db.BooleanFalse,
)

func GetAllEnabled() ([]TorznabIndexer, error) {
	rows, err := db.Query(query_get_all_enabled)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []TorznabIndexer{}
	for rows.Next() {
		item := TorznabIndexer{}
		if err := rows.Scan(&item.Id, &item.Type, &item.Name, &item.URL, &item.APIKey, &item.RateLimitConfigId, &item.SearchMode, &item.Disabled, &item.OnlyAnime, &item.ScrapeFeed, &item.FeedOnly, &item.Settings, &item.CAt, &item.UAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

var query_is_enabled = fmt.Sprintf(
	`SELECT 1 FROM %s WHERE %s = ? AND %s = %s`,
	TableName,
	Column.Id,
	Column.Disabled,
	db.BooleanFalse,
)

// IsFeedOnly reports a yellow indexer: it searches titles found in any feed,
// never titles queued by requests, and scrapes its own feed if opted in.
func (i *TorznabIndexer) IsFeedOnly() bool {
	return i.Disabled && i.FeedOnly
}

// IsActive reports an indexer that is not switched fully off (red).
func (i *TorznabIndexer) IsActive() bool {
	return !i.Disabled || i.FeedOnly
}

// GetAllSearching returns the enabled and the feed-only indexers.
func GetAllSearching() ([]TorznabIndexer, error) {
	indexers, err := GetAll()
	if err != nil {
		return nil, err
	}
	searching := indexers[:0]
	for _, indexer := range indexers {
		if indexer.IsActive() {
			searching = append(searching, indexer)
		}
	}
	return searching, nil
}

func IsEnabled(id int64) bool {
	var one int
	err := db.QueryRow(query_is_enabled, id).Scan(&one)
	return err == nil
}

var query_get_by_id = fmt.Sprintf(
	`SELECT %s FROM %s WHERE %s = ?`,
	strings.Join(columns, ", "),
	TableName,
	Column.Id,
)

func GetById(id int64) (*TorznabIndexer, error) {
	row := db.QueryRow(query_get_by_id, id)

	item := TorznabIndexer{}
	if err := row.Scan(&item.Id, &item.Type, &item.Name, &item.URL, &item.APIKey, &item.RateLimitConfigId, &item.SearchMode, &item.Disabled, &item.OnlyAnime, &item.ScrapeFeed, &item.FeedOnly, &item.Settings, &item.CAt, &item.UAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

var query_get_by_url = fmt.Sprintf(
	`SELECT %s FROM %s WHERE %s = ?`,
	strings.Join(columns, ", "),
	TableName,
	Column.URL,
)

func GetByURL(url string) (*TorznabIndexer, error) {
	row := db.QueryRow(query_get_by_url, url)

	item := TorznabIndexer{}
	if err := row.Scan(&item.Id, &item.Type, &item.Name, &item.URL, &item.APIKey, &item.RateLimitConfigId, &item.SearchMode, &item.Disabled, &item.OnlyAnime, &item.ScrapeFeed, &item.FeedOnly, &item.Settings, &item.CAt, &item.UAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

var query_insert = fmt.Sprintf(
	`INSERT INTO %s (%s) VALUES (?,?,?,?,?,?,?,?,?)`,
	TableName,
	db.JoinColumnNames(
		Column.Type,
		Column.Name,
		Column.URL,
		Column.APIKey,
		Column.RateLimitConfigId,
		Column.SearchMode,
		Column.OnlyAnime,
		Column.ScrapeFeed,
		Column.Settings,
	),
)

func (i *TorznabIndexer) Insert() error {
	if i.SearchMode == "" {
		i.SearchMode = SearchModeAuto
	}
	_, err := db.Exec(query_insert,
		i.Type,
		i.Name,
		i.URL,
		i.APIKey,
		i.RateLimitConfigId,
		i.SearchMode,
		i.OnlyAnime,
		i.ScrapeFeed,
		i.Settings,
	)
	if err != nil {
		return err
	}
	inserted, err := GetByURL(i.URL)
	if err != nil {
		return err
	}
	i.Id = inserted.Id
	return nil
}

var query_update = fmt.Sprintf(
	`UPDATE %s SET %s WHERE %s = ?`,
	TableName,
	strings.Join([]string{
		fmt.Sprintf(`%s = ?`, Column.Name),
		fmt.Sprintf(`%s = ?`, Column.URL),
		fmt.Sprintf(`%s = ?`, Column.APIKey),
		fmt.Sprintf(`%s = ?`, Column.RateLimitConfigId),
		fmt.Sprintf(`%s = ?`, Column.SearchMode),
		fmt.Sprintf(`%s = ?`, Column.Disabled),
		fmt.Sprintf(`%s = ?`, Column.OnlyAnime),
		fmt.Sprintf(`%s = ?`, Column.ScrapeFeed),
		fmt.Sprintf(`%s = ?`, Column.Settings),
		fmt.Sprintf(`%s = %s`, Column.UAt, db.CurrentTimestamp),
	}, ", "),
	Column.Id,
)

func (i *TorznabIndexer) Update() error {
	_, err := db.Exec(query_update,
		i.Name,
		i.URL,
		i.APIKey,
		i.RateLimitConfigId,
		i.SearchMode,
		i.Disabled,
		i.OnlyAnime,
		i.ScrapeFeed,
		i.Settings,
		i.Id,
	)
	return err
}

var query_set_state = fmt.Sprintf(
	`UPDATE %s SET %s = ?, %s = ?, %s = %s WHERE %s = ?`,
	TableName,
	Column.Disabled,
	Column.FeedOnly,
	Column.UAt, db.CurrentTimestamp,
	Column.Id,
)

// SetState sets the power state: enabled, feed-only or disabled.
func SetState(id int64, disabled, feedOnly bool) error {
	_, err := db.Exec(query_set_state, disabled, feedOnly, id)
	return err
}

var query_delete = fmt.Sprintf(
	`DELETE FROM %s WHERE %s = ?`,
	TableName,
	Column.Id,
)

func Delete(id int64) error {
	_, err := db.Exec(query_delete, id)
	return err
}
