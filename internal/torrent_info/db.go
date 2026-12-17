package torrent_info

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MunifTanjim/go-ptt"
	"github.com/MunifTanjim/stremthru/internal/anidb"
	"github.com/MunifTanjim/stremthru/internal/cache"
	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/imdb_torrent"
	"github.com/MunifTanjim/stremthru/internal/matchlab"
	ts "github.com/MunifTanjim/stremthru/internal/torrent_stream"
	"github.com/MunifTanjim/stremthru/internal/util"
	"github.com/MunifTanjim/stremthru/store"
	"github.com/zeebo/xxh3"
)

type CommaSeperatedString []string

func (css CommaSeperatedString) Value() (driver.Value, error) {
	return strings.Join(css, ","), nil
}

func (css *CommaSeperatedString) Scan(value any) error {
	if value == nil {
		*css = []string{}
		return nil
	}
	var str string
	switch v := value.(type) {
	case string:
		str = v
	case []byte:
		str = string(v)
	default:
		return errors.New("failed to convert value to string")
	}
	if str == "" {
		*css = []string{}
		return nil
	}
	*css = strings.Split(str, ",")
	return nil
}

type CommaSeperatedInt []int

const maxCommaSeperatedIntLen = 2048

func (csi CommaSeperatedInt) Value() (driver.Value, error) {
	if len(csi) > maxCommaSeperatedIntLen {
		return nil, fmt.Errorf("CommaSeperatedInt length %d exceeds max %d", len(csi), maxCommaSeperatedIntLen)
	}
	css := make(CommaSeperatedString, len(csi))
	for i := range csi {
		css[i] = strconv.Itoa(csi[i])
	}
	return css.Value()
}

func (csi *CommaSeperatedInt) Scan(value any) error {
	css := CommaSeperatedString{}
	if err := css.Scan(value); err != nil {
		return err
	}
	*csi = make([]int, len(css))
	for i := range css {
		v, err := strconv.Atoi(css[i])
		if err != nil {
			return err
		}
		(*csi)[i] = v
	}
	return nil
}

type TorrentInfoSource string

const (
	TorrentInfoSourceAnimeTosho  TorrentInfoSource = "ato"
	TorrentInfoSourceDHT         TorrentInfoSource = "dht"
	TorrentInfoSourceDMM         TorrentInfoSource = "dmm"
	TorrentInfoSourceIndexer     TorrentInfoSource = "ixr"
	TorrentInfoSourceMediaFusion TorrentInfoSource = "mfn"
	TorrentInfoSourceTorrentio   TorrentInfoSource = "tio"
	TorrentInfoSourceAllDebrid   TorrentInfoSource = "ad"
	TorrentInfoSourceDebrider    TorrentInfoSource = "dr"
	TorrentInfoSourceDebridLink  TorrentInfoSource = "dl"
	TorrentInfoSourceEasyDebrid  TorrentInfoSource = "ed"
	TorrentInfoSourceOffcloud    TorrentInfoSource = "oc"
	TorrentInfoSourcePikPak      TorrentInfoSource = "pp"
	TorrentInfoSourcePremiumize  TorrentInfoSource = "pm"
	TorrentInfoSourceRealDebrid  TorrentInfoSource = "rd"
	TorrentInfoSourceTorBox      TorrentInfoSource = "tb"
	TorrentInfoSourceTorrin      TorrentInfoSource = "ti"
	TorrentInfoSourceUnknown     TorrentInfoSource = ""
)

func (s TorrentInfoSource) HasUntrustedData() bool {
	return s == TorrentInfoSourceMediaFusion || store.StoreCode(s).HasUntrustedData()
}

type TorrentInfoCategory string

const (
	TorrentInfoCategoryMovie   TorrentInfoCategory = "movie"
	TorrentInfoCategorySeries  TorrentInfoCategory = "series"
	TorrentInfoCategoryXXX     TorrentInfoCategory = "xxx"
	TorrentInfoCategoryUnknown TorrentInfoCategory = ""
)

type TorrentInfo struct {
	Hash         string `json:"hash"`
	TorrentTitle string `json:"t_title"`

	Indexer       string              `json:"indexer"`
	Source        string              `json:"src"`
	Category      TorrentInfoCategory `json:"category"`
	CreatedAt     db.Timestamp        `json:"created_at"`
	UpdatedAt     db.Timestamp        `json:"updated_at"`
	ParsedAt      db.Timestamp        `json:"parsed_at"`
	ParserVersion int                 `json:"parser_version"`
	ParserInput   string              `json:"parser_input"`

	Seeders  int  `json:"seeders"`
	Leechers int  `json:"leechers"`
	Private  bool `json:"private"`

	Audio        CommaSeperatedString `json:"audio"`
	BitDepth     string               `json:"bit_depth"`
	Channels     CommaSeperatedString `json:"channels"`
	Codec        string               `json:"codec"`
	Commentary   bool                 `json:"commentary"`
	Complete     bool                 `json:"complete"`
	Container    string               `json:"container"`
	Convert      bool                 `json:"convert"`
	Date         db.DateOnly          `json:"date"`
	Documentary  bool                 `json:"documentary"`
	Dubbed       bool                 `json:"dubbed"`
	Edition      string               `json:"edition"`
	EpisodeCode  string               `json:"episode_code"`
	Episodes     CommaSeperatedInt    `json:"episodes"`
	Extended     bool                 `json:"extended"`
	Extension    string               `json:"extension"`
	Group        string               `json:"group"`
	HDR          CommaSeperatedString `json:"hdr"`
	Hardcoded    bool                 `json:"hardcoded"`
	Languages    CommaSeperatedString `json:"languages"`
	Network      string               `json:"network"`
	Proper       bool                 `json:"proper"`
	Quality      string               `json:"quality"`
	Region       string               `json:"region"`
	ReleaseTypes CommaSeperatedString `json:"release_types"`
	Remastered   bool                 `json:"remastered"`
	Repack       bool                 `json:"repack"`
	Resolution   string               `json:"resolution"`
	Retail       bool                 `json:"retail"`
	Seasons      CommaSeperatedInt    `json:"seasons"`
	Site         string               `json:"site"`
	Size         int64                `json:"size"`
	Subbed       bool                 `json:"subbed"`
	ThreeD       string               `json:"three_d"`
	Title        string               `json:"title"`
	Uncensored   bool                 `json:"uncensored"`
	Unrated      bool                 `json:"unrated"`
	Upscaled     bool                 `json:"upscaled"`
	Volumes      CommaSeperatedInt    `json:"volumes"`
	Year         int                  `json:"year"`
	YearEnd      int                  `json:"year_end"`
}

func (ti TorrentInfo) IsParsed() bool {
	return ti.TorrentTitle == ti.ParserInput
}

func (ti TorrentInfo) ToParsedResult() (*ptt.Result, error) {
	err := ti.Parse()
	if err != nil {
		return nil, err
	}

	pttr := &ptt.Result{
		Audio:        ti.Audio,
		BitDepth:     ti.BitDepth,
		Channels:     ti.Channels,
		Codec:        ti.Codec,
		Commentary:   ti.Commentary,
		Complete:     ti.Complete,
		Container:    ti.Container,
		Convert:      ti.Convert,
		Date:         ti.Date.String(),
		Documentary:  ti.Documentary,
		Dubbed:       ti.Dubbed,
		Edition:      ti.Edition,
		EpisodeCode:  ti.EpisodeCode,
		Episodes:     ti.Episodes,
		Extended:     ti.Extended,
		Extension:    ti.Extension,
		Group:        ti.Group,
		HDR:          ti.HDR,
		Hardcoded:    ti.Hardcoded,
		Languages:    ti.Languages,
		Network:      ti.Network,
		Proper:       ti.Proper,
		Quality:      ti.Quality,
		Region:       ti.Region,
		ReleaseTypes: ti.ReleaseTypes,
		Remastered:   ti.Remastered,
		Repack:       ti.Repack,
		Resolution:   ti.Resolution,
		Retail:       ti.Retail,
		Seasons:      ti.Seasons,
		Site:         ti.Site,
		Subbed:       ti.Subbed,
		ThreeD:       ti.ThreeD,
		Title:        ti.Title,
		Uncensored:   ti.Uncensored,
		Unrated:      ti.Unrated,
		Upscaled:     ti.Upscaled,
		Volumes:      ti.Volumes,
	}
	if ti.Size > 0 {
		pttr.Size = util.ToSize(ti.Size)
	}
	if ti.Year != 0 {
		pttr.Year = strconv.Itoa(ti.Year)
	}
	if ti.YearEnd != 0 {
		pttr.Year += "-" + strconv.Itoa(ti.YearEnd)
	}
	return pttr, nil
}

func (ti *TorrentInfo) Parse() error {
	if ti.IsParsed() {
		return nil
	}

	return ti.parse()
}

func (ti *TorrentInfo) ForceParse() error {
	return ti.parse()
}

func (ti *TorrentInfo) parse() error {
	var r *ptt.Result
	var err error
	if matchlab.Enabled() {
		r, err = matchlab.Default.Parse(context.Background(), ti.TorrentTitle)
	} else {
		r, err = util.ParseTorrentTitle(ti.TorrentTitle)
	}
	if err != nil {
		return err
	}

	if len(r.Episodes) > maxCommaSeperatedIntLen {
		log.Warn("parsed episodes oversized, dropping", "title", ti.TorrentTitle, "count", len(r.Episodes))
		r.Episodes = nil
	}
	if len(r.Seasons) > maxCommaSeperatedIntLen {
		log.Warn("parsed seasons oversized, dropping", "title", ti.TorrentTitle, "count", len(r.Seasons))
		r.Seasons = nil
	}
	if len(r.Volumes) > maxCommaSeperatedIntLen {
		log.Warn("parsed volumes oversized, dropping", "title", ti.TorrentTitle, "count", len(r.Volumes))
		r.Volumes = nil
	}

	ti.ParsedAt = db.Timestamp{Time: time.Now()}
	ti.ParserVersion = ptt.Version().Int()
	if matchlab.Enabled() {
		ti.ParserVersion = matchlab.ParserVersion
	}
	ti.ParserInput = ti.TorrentTitle

	ti.Audio = r.Audio
	ti.BitDepth = r.BitDepth
	ti.Channels = r.Channels
	ti.Codec = r.Codec
	ti.Commentary = r.Commentary
	ti.Complete = r.Complete
	ti.Container = r.Container
	ti.Convert = r.Convert
	ti.Date = db.DateOnly{}
	if r.Date != "" {
		if date, err := time.Parse(time.DateOnly, r.Date); err == nil {
			ti.Date.Time = date
		}
	}
	ti.Documentary = r.Documentary
	ti.Dubbed = r.Dubbed
	ti.Edition = r.Edition
	ti.EpisodeCode = r.EpisodeCode
	ti.Episodes = r.Episodes
	ti.Extended = r.Extended
	ti.Extension = r.Extension
	ti.Group = r.Group
	ti.HDR = r.HDR
	ti.Hardcoded = r.Hardcoded
	ti.Languages = r.Languages
	ti.Network = r.Network
	ti.Proper = r.Proper
	ti.Quality = r.Quality
	ti.Region = r.Region
	ti.ReleaseTypes = r.ReleaseTypes
	ti.Remastered = r.Remastered
	ti.Repack = r.Repack
	ti.Resolution = r.Resolution
	ti.Retail = r.Retail
	ti.Seasons = r.Seasons
	ti.Site = r.Site
	if ti.Size < 1 && r.Size != "" {
		ti.Size = util.ToBytes(r.Size)
	}
	ti.Subbed = r.Subbed
	ti.ThreeD = r.ThreeD
	ti.Title = strings.ToValidUTF8(r.Title, "�")
	ti.Uncensored = r.Uncensored
	ti.Unrated = r.Unrated
	ti.Upscaled = r.Upscaled
	ti.Volumes = r.Volumes
	ti.Year = 0
	ti.YearEnd = 0
	if r.Year != "" {
		year, year_end, _ := strings.Cut(r.Year, "-")
		ti.Year, _ = strconv.Atoi(year)
		if year_end != "" {
			ti.YearEnd, _ = strconv.Atoi(year_end)
		}
	}

	return nil
}

const TableName = "torrent_info"

var Column = struct {
	Hash         string
	TorrentTitle string

	Indexer       string
	Source        string
	Category      string
	CreatedAt     string
	UpdatedAt     string
	ParsedAt      string
	ParserVersion string
	ParserInput   string

	Seeders  string
	Leechers string
	Private  string

	Audio        string
	BitDepth     string
	Channels     string
	Codec        string
	Commentary   string
	Complete     string
	Container    string
	Convert      string
	Date         string
	Documentary  string
	Dubbed       string
	Edition      string
	EpisodeCode  string
	Episodes     string
	Extended     string
	Extension    string
	Group        string
	HDR          string
	Hardcoded    string
	Languages    string
	Network      string
	Proper       string
	Quality      string
	Region       string
	ReleaseTypes string
	Remastered   string
	Repack       string
	Resolution   string
	Retail       string
	Seasons      string
	Site         string
	Size         string
	Subbed       string
	ThreeD       string
	Title        string
	Uncensored   string
	Unrated      string
	Upscaled     string
	Volumes      string
	Year         string
	YearEnd      string
}{
	Hash:         "hash",
	TorrentTitle: "t_title",

	Indexer:       "indexer",
	Source:        "src",
	Category:      "category",
	CreatedAt:     "created_at",
	UpdatedAt:     "updated_at",
	ParsedAt:      "parsed_at",
	ParserVersion: "parser_version",
	ParserInput:   "parser_input",

	Seeders:  "seeders",
	Leechers: "leechers",
	Private:  "private",

	Audio:        "audio",
	BitDepth:     "bit_depth",
	Channels:     "channels",
	Codec:        "codec",
	Commentary:   "commentary",
	Complete:     "complete",
	Container:    "container",
	Convert:      "convert",
	Date:         "date",
	Documentary:  "documentary",
	Dubbed:       "dubbed",
	Edition:      "edition",
	EpisodeCode:  "episode_code",
	Episodes:     "episodes",
	Extended:     "extended",
	Extension:    "extension",
	Group:        "group",
	HDR:          "hdr",
	Hardcoded:    "hardcoded",
	Languages:    "languages",
	Network:      "network",
	Proper:       "proper",
	Quality:      "quality",
	Region:       "region",
	ReleaseTypes: "release_types",
	Remastered:   "remastered",
	Repack:       "repack",
	Resolution:   "resolution",
	Retail:       "retail",
	Seasons:      "seasons",
	Site:         "site",
	Size:         "size",
	Subbed:       "subbed",
	ThreeD:       "three_d",
	Title:        "title",
	Uncensored:   "uncensored",
	Unrated:      "unrated",
	Upscaled:     "upscaled",
	Volumes:      "volumes",
	Year:         "year",
	YearEnd:      "year_end",
}

var Columns = []string{
	Column.Hash,
	Column.TorrentTitle,

	Column.Indexer,
	Column.Source,
	Column.Category,
	Column.CreatedAt,
	Column.UpdatedAt,
	Column.ParsedAt,
	Column.ParserVersion,
	Column.ParserInput,

	Column.Seeders,
	Column.Leechers,
	Column.Private,

	Column.Audio,
	Column.BitDepth,
	Column.Channels,
	Column.Codec,
	Column.Commentary,
	Column.Complete,
	Column.Container,
	Column.Convert,
	Column.Date,
	Column.Documentary,
	Column.Dubbed,
	Column.Edition,
	Column.EpisodeCode,
	Column.Episodes,
	Column.Extended,
	Column.Extension,
	Column.Group,
	Column.HDR,
	Column.Hardcoded,
	Column.Languages,
	Column.Network,
	Column.Proper,
	Column.Quality,
	Column.Region,
	Column.ReleaseTypes,
	Column.Remastered,
	Column.Repack,
	Column.Resolution,
	Column.Retail,
	Column.Seasons,
	Column.Site,
	Column.Size,
	Column.Subbed,
	Column.ThreeD,
	Column.Title,
	Column.Uncensored,
	Column.Unrated,
	Column.Upscaled,
	Column.Volumes,
	Column.Year,
	Column.YearEnd,
}

var get_by_hash_query = fmt.Sprintf(`SELECT %s FROM %s WHERE %s = ?`,
	db.JoinColumnNames(Columns...),
	TableName,
	Column.Hash,
)

func GetByHash(hash string) (*TorrentInfo, error) {
	row := db.QueryRow(get_by_hash_query, hash)

	var tInfo TorrentInfo
	if err := row.Scan(
		&tInfo.Hash,
		&tInfo.TorrentTitle,

		&tInfo.Indexer,
		&tInfo.Source,
		&tInfo.Category,
		&tInfo.CreatedAt,
		&tInfo.UpdatedAt,
		&tInfo.ParsedAt,
		&tInfo.ParserVersion,
		&tInfo.ParserInput,

		&tInfo.Seeders,
		&tInfo.Leechers,
		&tInfo.Private,

		&tInfo.Audio,
		&tInfo.BitDepth,
		&tInfo.Channels,
		&tInfo.Codec,
		&tInfo.Commentary,
		&tInfo.Complete,
		&tInfo.Container,
		&tInfo.Convert,
		&tInfo.Date,
		&tInfo.Documentary,
		&tInfo.Dubbed,
		&tInfo.Edition,
		&tInfo.EpisodeCode,
		&tInfo.Episodes,
		&tInfo.Extended,
		&tInfo.Extension,
		&tInfo.Group,
		&tInfo.HDR,
		&tInfo.Hardcoded,
		&tInfo.Languages,
		&tInfo.Network,
		&tInfo.Proper,
		&tInfo.Quality,
		&tInfo.Region,
		&tInfo.ReleaseTypes,
		&tInfo.Remastered,
		&tInfo.Repack,
		&tInfo.Resolution,
		&tInfo.Retail,
		&tInfo.Seasons,
		&tInfo.Site,
		&tInfo.Size,
		&tInfo.Subbed,
		&tInfo.ThreeD,
		&tInfo.Title,
		&tInfo.Uncensored,
		&tInfo.Unrated,
		&tInfo.Upscaled,
		&tInfo.Volumes,
		&tInfo.Year,
		&tInfo.YearEnd,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &tInfo, nil
}

var query_get_by_hashes = fmt.Sprintf(
	"SELECT %s FROM %s WHERE %s",
	`"`+strings.Join(Columns, `","`)+`"`,
	TableName,
	Column.Hash,
)

func GetByHashes(hashes []string) (map[string]TorrentInfo, error) {
	byHash := map[string]TorrentInfo{}

	if len(hashes) == 0 {
		return byHash, nil
	}

	query_in_hashes, args := db.InStringValues(hashes)
	query := fmt.Sprintf("%s %s", query_get_by_hashes, query_in_hashes)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		tInfo := TorrentInfo{}
		if err := rows.Scan(
			&tInfo.Hash,
			&tInfo.TorrentTitle,

			&tInfo.Indexer,
			&tInfo.Source,
			&tInfo.Category,
			&tInfo.CreatedAt,
			&tInfo.UpdatedAt,
			&tInfo.ParsedAt,
			&tInfo.ParserVersion,
			&tInfo.ParserInput,

			&tInfo.Seeders,
			&tInfo.Leechers,
			&tInfo.Private,

			&tInfo.Audio,
			&tInfo.BitDepth,
			&tInfo.Channels,
			&tInfo.Codec,
			&tInfo.Commentary,
			&tInfo.Complete,
			&tInfo.Container,
			&tInfo.Convert,
			&tInfo.Date,
			&tInfo.Documentary,
			&tInfo.Dubbed,
			&tInfo.Edition,
			&tInfo.EpisodeCode,
			&tInfo.Episodes,
			&tInfo.Extended,
			&tInfo.Extension,
			&tInfo.Group,
			&tInfo.HDR,
			&tInfo.Hardcoded,
			&tInfo.Languages,
			&tInfo.Network,
			&tInfo.Proper,
			&tInfo.Quality,
			&tInfo.Region,
			&tInfo.ReleaseTypes,
			&tInfo.Remastered,
			&tInfo.Repack,
			&tInfo.Resolution,
			&tInfo.Retail,
			&tInfo.Seasons,
			&tInfo.Site,
			&tInfo.Size,
			&tInfo.Subbed,
			&tInfo.ThreeD,
			&tInfo.Title,
			&tInfo.Uncensored,
			&tInfo.Unrated,
			&tInfo.Upscaled,
			&tInfo.Volumes,
			&tInfo.Year,
			&tInfo.YearEnd,
		); err != nil {
			return nil, err
		}
		byHash[tInfo.Hash] = tInfo
	}

	return byHash, nil
}

// GetForTorznab fetches the compact feed projection rather than the full
// parser record. Hash chunks keep requests below SQLite parameter limits.
func GetForTorznab(hashes []string) (map[string]TorrentInfo, error) {
	result := make(map[string]TorrentInfo, len(hashes))
	for chunk := range slices.Chunk(hashes, 400) {
		cond, args := db.InStringValues(chunk)
		query := `SELECT hash,t_title,category,audio,channels,codec,"group",languages,
			leechers,created_at,resolution,seeders,site,size,year,indexer,private
			FROM torrent_info WHERE hash ` + cond
		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var item TorrentInfo
			if err := rows.Scan(
				&item.Hash, &item.TorrentTitle, &item.Category, &item.Audio,
				&item.Channels, &item.Codec, &item.Group, &item.Languages,
				&item.Leechers, &item.CreatedAt, &item.Resolution, &item.Seeders,
				&item.Site, &item.Size, &item.Year, &item.Indexer, &item.Private,
			); err != nil {
				rows.Close()
				return nil, err
			}
			result[item.Hash] = item
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	return result, nil
}

type TorrentInfoInsertDataFile = ts.File

type TorrentInfoInsertData = TorrentItem

var query_upsert_before_values = fmt.Sprintf(
	`INSERT INTO %s AS ti (%s) VALUES `,
	TableName,
	strings.Join([]string{
		Column.Hash,
		Column.TorrentTitle,
		Column.Size,
		Column.Indexer,
		Column.Source,
		Column.Category,
		Column.Seeders,
		Column.Leechers,
		Column.Private,
	}, ","),
)
var query_upsert_values_placeholder = "(" + util.RepeatJoin("?", 9, ",") + ")"

var query_upsert_cond_new_source_is_dht = fmt.Sprintf(
	`EXCLUDED.%s = 'dht'`,
	Column.Source,
)

// A weak source replaces a weak source only if the stored title is less than
// half the length of its title. Store titles (for example, tb) can be a bare
// file or folder name. Each replacement at least doubles the title length, so
// two weak sources cannot replace each other in turn.
var query_upsert_cond_new_source_more_reliable = func() string {
	src, title := Column.Source, Column.TorrentTitle
	const strong = `'tio','ad','dl','rd'`
	return fmt.Sprintf(
		`(EXCLUDED.%s != 'ato' AND (ti.%s IN ('', 'ato', 'mfn') OR (ti.%s NOT IN ('dht',%s) AND (EXCLUDED.%s IN (%s) OR (EXCLUDED.%s NOT IN ('', 'mfn') AND length(ti.%s) < length(EXCLUDED.%s) / 2)))))`,
		src, src, src, strong, src, strong, src, title, title,
	)
}()
var query_upsert_cond_old_size_missing = fmt.Sprintf(
	`(EXCLUDED.%s > 0 AND ti.%s < 1)`,
	Column.Size, Column.Size,
)

// Any source can set missing seeders. Only an indexer can update them, only on
// a row that is not from dht, and only if the row had no write since the cutoff
// (the `?` placeholder). dht updates seeders through its own condition.
var query_upsert_cond_seeders_changed = fmt.Sprintf(
	`(EXCLUDED.%s > 0 AND ti.%s != EXCLUDED.%s AND (ti.%s < 1 OR (EXCLUDED.%s = '%s' AND ti.%s != 'dht' AND ti.%s < ?)))`,
	Column.Seeders, Column.Seeders, Column.Seeders,
	Column.Seeders,
	Column.Source, TorrentInfoSourceIndexer, Column.Source, Column.UpdatedAt,
)

const seedersUpdateInterval = 6 * time.Hour

// upsertConflictArgs returns the args for the placeholders in
// query_upsert_on_conflict: the seeders cutoff, once in SET and once in WHERE.
func upsertConflictArgs() []any {
	cutoff := db.Timestamp{Time: time.Now().Add(-seedersUpdateInterval)}
	return []any{cutoff, cutoff}
}

var query_upsert_cond_should_update_source = fmt.Sprintf(
	`(%s OR %s)`,
	query_upsert_cond_new_source_is_dht, query_upsert_cond_new_source_more_reliable,
)
var query_upsert_cond_should_update_size = fmt.Sprintf(
	`(%s OR %s)`,
	query_upsert_cond_new_source_is_dht, query_upsert_cond_old_size_missing,
)

// The indexer is set only once, else two indexers that list the same torrent
// rewrite the row in turn.
var query_upsert_cond_should_update_indexer = fmt.Sprintf(
	`(EXCLUDED.%s NOT IN ('', 'bitmagnet') AND ti.%s IN ('', 'bitmagnet'))`,
	Column.Indexer, Column.Indexer,
)
var query_upsert_cond_should_update_category = fmt.Sprintf(
	`(EXCLUDED.%s != '' AND ti.%s = '')`,
	Column.Category, Column.Category,
)
var query_upsert_cond_should_update_seeders = fmt.Sprintf(
	`(%s OR %s)`,
	query_upsert_cond_new_source_is_dht, query_upsert_cond_seeders_changed,
)
var query_upsert_cond_should_update_private = fmt.Sprintf(
	`(EXCLUDED.%s = %s AND ti.%s = %s)`,
	Column.Private, db.BooleanTrue, Column.Private, db.BooleanFalse,
)

// The SET conditions for dht and more_reliable do not check for a change, so
// the WHERE clause must, else SQLite rewrites the row with identical values.
var query_upsert_cond_any_changed = func(cols ...string) string {
	old := make([]string, len(cols))
	new := make([]string, len(cols))
	for i, col := range cols {
		old[i] = "ti." + col
		new[i] = "EXCLUDED." + col
	}
	return fmt.Sprintf("(%s) != (%s)", strings.Join(old, ","), strings.Join(new, ","))
}
var query_upsert_cond_dht_info_changed = fmt.Sprintf(
	`(%s AND %s)`,
	query_upsert_cond_new_source_is_dht,
	query_upsert_cond_any_changed(Column.TorrentTitle, Column.Size, Column.Source, Column.Seeders, Column.Leechers),
)
var query_upsert_cond_more_reliable_info_changed = fmt.Sprintf(
	`(%s AND %s)`,
	query_upsert_cond_new_source_more_reliable,
	query_upsert_cond_any_changed(Column.TorrentTitle, Column.Source),
)

var query_upsert_on_conflict_set_cond = func(col, cond string) string {
	return fmt.Sprintf(
		"%s = CASE WHEN %s THEN EXCLUDED.%s ELSE ti.%s END",
		col, cond, col, col,
	)
}

var query_upsert_on_conflict = fmt.Sprintf(
	` ON CONFLICT (%s) DO UPDATE SET %s, %s, %s, %s, %s, %s, %s, %s, %s WHERE %s`,
	Column.Hash,
	query_upsert_on_conflict_set_cond(Column.TorrentTitle, query_upsert_cond_should_update_source),
	query_upsert_on_conflict_set_cond(Column.Size, query_upsert_cond_should_update_size),
	query_upsert_on_conflict_set_cond(Column.Indexer, query_upsert_cond_should_update_indexer),
	query_upsert_on_conflict_set_cond(Column.Source, query_upsert_cond_should_update_source),
	query_upsert_on_conflict_set_cond(Column.Category, query_upsert_cond_should_update_category),
	query_upsert_on_conflict_set_cond(Column.Seeders, query_upsert_cond_should_update_seeders),
	query_upsert_on_conflict_set_cond(Column.Leechers, query_upsert_cond_new_source_is_dht),
	query_upsert_on_conflict_set_cond(Column.Private, query_upsert_cond_should_update_private),
	fmt.Sprintf("%s = %s", Column.UpdatedAt, db.CurrentTimestamp),
	strings.Join([]string{
		query_upsert_cond_dht_info_changed,
		query_upsert_cond_more_reliable_info_changed,
		query_upsert_cond_old_size_missing,
		query_upsert_cond_should_update_indexer,
		query_upsert_cond_should_update_category,
		query_upsert_cond_seeders_changed,
		query_upsert_cond_should_update_private,
	}, " OR "),
)

var noTorrentInfo = !config.Feature.HasTorz()

var upsertSkipCount atomic.Int64
var upsertAllowCount atomic.Int64

func GetUpsertCacheStats() (skipped int64, allowed int64) {
	return upsertSkipCount.Load(), upsertAllowCount.Load()
}

type prevRecordData struct {
	Source      string
	Fingerprint uint64
}

var prevRecordCache = cache.NewLRUCache[prevRecordData](&cache.CacheConfig{
	Name:     "torrent_info:prev_record",
	Lifetime: 4 * time.Hour,
	MaxSize:  500_000,
})

func get_upsert_query(count int) string {
	return query_upsert_before_values +
		util.RepeatJoin(query_upsert_values_placeholder, count, ",") +
		query_upsert_on_conflict
}

func shouldDiscardTorrentTitle(hash, ttitle string) bool {
	return ttitle == "" || ttitle == hash || strings.HasPrefix(ttitle, "magnet:?") || strings.ToLower(filepath.Ext(ttitle)) == ".exe"
}

func Upsert(items []TorrentInfoInsertData, category TorrentInfoCategory, discardFileIdx bool) error {
	if len(items) == 0 {
		return nil
	}

	streamItems := []ts.InsertData{}

	errs := []error{}
	for cItems := range slices.Chunk(items, 150) {
		count := len(cItems)
		seenHash := map[string]struct{}{}
		recordDataByHash := map[string]prevRecordData{}
		args := make([]any, 0, 7*count)
		for _, t := range cItems {
			if _, seen := seenHash[t.Hash]; seen {
				count--
				continue
			}
			seenHash[t.Hash] = struct{}{}

			if len(t.Hash) != 40 {
				count--
				continue
			}

			if t.Source.HasUntrustedData() {
				count--
				continue
			}

			tSource := string(t.Source)
			hasVideoFile := t.Files.HasVideo()
			shouldIgnoreFiles := t.Source == TorrentInfoSourceOffcloud || (t.Source == TorrentInfoSourcePremiumize && !hasVideoFile) || (!hasVideoFile && t.Files.HasMaliciousFile())
			if !shouldIgnoreFiles {
				for _, f := range t.Files {
					if !strings.HasPrefix(f.Path, "/") {
						continue
					}
					if t.Source == TorrentInfoSourceDebrider && strings.HasSuffix(f.Path, "__archive__.zip") {
						continue
					}
					if f.Source == "" {
						f.Source = tSource
					}
					streamItems = append(streamItems, ts.InsertData{
						Hash: t.Hash,
						File: f,
					})
				}
			}

			if shouldDiscardTorrentTitle(t.Hash, t.TorrentTitle) {
				count--
				continue
			}

			fingerprint := xxh3.HashString(t.TorrentTitle + "|" + strconv.FormatInt(t.Size, 10) + "|" + strconv.FormatBool(t.Private))
			var prev prevRecordData
			if prevRecordCache.Get(t.Hash, &prev) && (prev.Source == tSource || prev.Source == string(TorrentInfoSourceDHT) || prev.Fingerprint == fingerprint) {
				upsertSkipCount.Add(1)
				count--
				continue
			}

			tCategory := t.Category
			if tCategory == "" {
				tCategory = category
			}

			upsertAllowCount.Add(1)
			args = append(args, t.Hash, t.TorrentTitle, t.Size, t.Indexer, t.Source, tCategory, t.Seeders, t.Leechers, t.Private)
			recordDataByHash[t.Hash] = prevRecordData{Source: tSource, Fingerprint: fingerprint}
		}

		if noTorrentInfo || count == 0 {
			continue
		}

		args = append(args, upsertConflictArgs()...)
		_, err := db.Exec(get_upsert_query(count), args...)
		if err != nil {
			log.Error("failed to upsert torrent info", "error", err, "count", count)
			errs = append(errs, err)
		} else {
			log.Debug("upserted torrent info", "count", count)
			for hash, data := range recordDataByHash {
				prevRecordCache.Add(hash, data)
			}
		}
	}

	if err := ts.Record(streamItems, discardFileIdx); err != nil {
		errs = append(errs, err)
	}

	return errors.Join(errs...)
}

var get_unparsed_query = fmt.Sprintf(
	"SELECT %s FROM %s WHERE %s != %s LIMIT ?",
	db.JoinColumnNames(Columns...),
	TableName,
	Column.TorrentTitle,
	Column.ParserInput,
)

var get_local_reparse_query = fmt.Sprintf(
	"SELECT %s FROM %s WHERE %s != %s OR %s = %d LIMIT ?",
	db.JoinColumnNames(Columns...),
	TableName,
	Column.TorrentTitle,
	Column.ParserInput,
	Column.ParserVersion,
	matchlab.ParserVersion,
)

var get_matchlab_unparsed_query = fmt.Sprintf(
	"SELECT %s FROM %s WHERE (%s != %s OR %s != %d) AND (matchlab_parse_retry_at IS NULL OR matchlab_parse_retry_at <= %s) LIMIT ?",
	db.JoinColumnNames(Columns...),
	TableName,
	Column.TorrentTitle,
	Column.ParserInput,
	Column.ParserVersion,
	matchlab.ParserVersion,
	db.CurrentTimestamp,
)

func GetUnparsed(limit int) ([]TorrentInfo, error) {
	if limit == 0 {
		limit = 5000
	}

	query := get_local_reparse_query
	if matchlab.Enabled() {
		query = get_matchlab_unparsed_query
	}
	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tInfos := []TorrentInfo{}
	for rows.Next() {
		tInfo := TorrentInfo{}
		if err := rows.Scan(
			&tInfo.Hash,
			&tInfo.TorrentTitle,

			&tInfo.Indexer,
			&tInfo.Source,
			&tInfo.Category,
			&tInfo.CreatedAt,
			&tInfo.UpdatedAt,
			&tInfo.ParsedAt,
			&tInfo.ParserVersion,
			&tInfo.ParserInput,

			&tInfo.Seeders,
			&tInfo.Leechers,
			&tInfo.Private,

			&tInfo.Audio,
			&tInfo.BitDepth,
			&tInfo.Channels,
			&tInfo.Codec,
			&tInfo.Commentary,
			&tInfo.Complete,
			&tInfo.Container,
			&tInfo.Convert,
			&tInfo.Date,
			&tInfo.Documentary,
			&tInfo.Dubbed,
			&tInfo.Edition,
			&tInfo.EpisodeCode,
			&tInfo.Episodes,
			&tInfo.Extended,
			&tInfo.Extension,
			&tInfo.Group,
			&tInfo.HDR,
			&tInfo.Hardcoded,
			&tInfo.Languages,
			&tInfo.Network,
			&tInfo.Proper,
			&tInfo.Quality,
			&tInfo.Region,
			&tInfo.ReleaseTypes,
			&tInfo.Remastered,
			&tInfo.Repack,
			&tInfo.Resolution,
			&tInfo.Retail,
			&tInfo.Seasons,
			&tInfo.Site,
			&tInfo.Size,
			&tInfo.Subbed,
			&tInfo.ThreeD,
			&tInfo.Title,
			&tInfo.Uncensored,
			&tInfo.Unrated,
			&tInfo.Upscaled,
			&tInfo.Volumes,
			&tInfo.Year,
			&tInfo.YearEnd,
		); err != nil {
			return nil, err
		}
		tInfos = append(tInfos, tInfo)
	}

	return tInfos, nil
}

var upsert_parsed_on_conflict_columns = append([]string{
	Column.ParserVersion,
	Column.ParserInput,
}, Columns[slices.Index(Columns, Column.Audio):]...)
var query_upsert_parsed_before_values = fmt.Sprintf(
	`INSERT INTO %s AS ti (%s) VALUES `,
	TableName,
	db.JoinColumnNames(Columns...),
)
var query_upsert_parsed_values_placeholder = fmt.Sprintf("(%s)", util.RepeatJoin("?", len(Columns), ","))
var query_upsert_parsed_on_confict = fmt.Sprintf(
	` ON CONFLICT (%s) DO UPDATE SET (%s) = (%s), %s = %s, matchlab_mapped_at = NULL, matchlab_retry_at = NULL, matchlab_retry_count = 0, matchlab_parse_retry_at = NULL`,
	Column.Hash,
	db.JoinColumnNames(upsert_parsed_on_conflict_columns...),
	strings.Join(
		func() []string {
			cols := make([]string, len(upsert_parsed_on_conflict_columns))
			for i := range upsert_parsed_on_conflict_columns {
				column := upsert_parsed_on_conflict_columns[i]
				switch column {
				case Column.Size:
					cols[i] = fmt.Sprintf(
						`CASE WHEN EXCLUDED.%s = 'dht' OR ti.%s < 1 THEN EXCLUDED.%s ELSE ti.%s END`,
						Column.Source,
						Column.Size,
						Column.Size,
						Column.Size,
					)
				default:
					cols[i] = `EXCLUDED."` + column + `"`
				}
			}
			return cols
		}(),
		",",
	),
	// updated_at is not set: a parse is not new data from a source.
	Column.ParsedAt,
	db.CurrentTimestamp,
)

func get_upsert_parsed_query(count int) string {
	return query_upsert_parsed_before_values +
		util.RepeatJoin(query_upsert_parsed_values_placeholder, count, ",") +
		query_upsert_parsed_on_confict
}

func UpsertParsed(tInfos []*TorrentInfo) error {
	for cTInfos := range slices.Chunk(tInfos, 200) {
		count := len(cTInfos)
		query := get_upsert_parsed_query(count)

		args := make([]any, 0, len(Columns)*count)
		for i := range cTInfos {
			tInfo := cTInfos[i]
			args = append(
				args,

				tInfo.Hash,
				tInfo.TorrentTitle,

				tInfo.Indexer,
				tInfo.Source,
				tInfo.Category,
				tInfo.CreatedAt,
				tInfo.UpdatedAt,
				tInfo.ParsedAt,
				tInfo.ParserVersion,
				tInfo.ParserInput,

				tInfo.Seeders,
				tInfo.Leechers,
				tInfo.Private,

				tInfo.Audio,
				tInfo.BitDepth,
				tInfo.Channels,
				tInfo.Codec,
				tInfo.Commentary,
				tInfo.Complete,
				tInfo.Container,
				tInfo.Convert,
				tInfo.Date,
				tInfo.Documentary,
				tInfo.Dubbed,
				tInfo.Edition,
				tInfo.EpisodeCode,
				tInfo.Episodes,
				tInfo.Extended,
				tInfo.Extension,
				tInfo.Group,
				tInfo.HDR,
				tInfo.Hardcoded,
				tInfo.Languages,
				tInfo.Network,
				tInfo.Proper,
				tInfo.Quality,
				tInfo.Region,
				tInfo.ReleaseTypes,
				tInfo.Remastered,
				tInfo.Repack,
				tInfo.Resolution,
				tInfo.Retail,
				tInfo.Seasons,
				tInfo.Site,
				tInfo.Size,
				tInfo.Subbed,
				tInfo.ThreeD,
				tInfo.Title,
				tInfo.Uncensored,
				tInfo.Unrated,
				tInfo.Upscaled,
				tInfo.Volumes,
				tInfo.Year,
				tInfo.YearEnd,
			)
		}

		if _, err := db.Exec(query, args...); err != nil {
			return err
		}
	}
	return nil
}

var query_list_hashes_for_anime_by_anidb_id_from_torrent_stream = fmt.Sprintf(
	`SELECT DISTINCT %s FROM %s WHERE %s LIKE ?`,
	ts.Column.Hash,
	ts.TableName,
	ts.Column.ASId,
)
var query_list_hashes_for_anime_by_anidb_id_from_anidb_torrent = fmt.Sprintf(
	"SELECT ato.%s FROM %s ato WHERE ato.%s = ? AND ato.%s = '%s' AND (ato.%s = ? OR ato.%s = -1 OR ? = -1)",
	anidb.TorrentColumn.Hash,
	anidb.TorrentTableName,
	anidb.TorrentColumn.TId,
	anidb.TorrentColumn.SeasonType,
	anidb.TorrentSeasonTypeAnime,
	anidb.TorrentColumn.Season,
	anidb.TorrentColumn.Season,
)
var query_list_hashes_for_anime_by_anidb_id_from_anidb_torrent_with_episode = fmt.Sprintf(
	"SELECT ato.%s FROM %s ato WHERE ato.%s = ? AND ato.%s = '%s' AND (ato.%s = ? OR ato.%s = -1 OR ? = -1) AND ((ato.eps != '' AND CONCAT(',', ato.eps, ',') LIKE ?) OR (ato.eps = '' AND (ato.%s = 0 OR ato.%s <= ?) AND (ato.%s = 0 OR ato.%s >= ?)))",
	anidb.TorrentColumn.Hash,
	anidb.TorrentTableName,
	anidb.TorrentColumn.TId,
	anidb.TorrentColumn.SeasonType,
	anidb.TorrentSeasonTypeAnime,
	anidb.TorrentColumn.Season,
	anidb.TorrentColumn.Season,
	anidb.TorrentColumn.EpisodeStart,
	anidb.TorrentColumn.EpisodeStart,
	anidb.TorrentColumn.EpisodeEnd,
	anidb.TorrentColumn.EpisodeEnd,
)

func listHashesForAnimeByAniDBId(anidbId, season, episode string) ([]string, error) {
	if anidbId == "" {
		return []string{}, nil
	}

	var query strings.Builder
	var args []any

	s := util.SafeParseInt(season, -1)
	query.WriteString(query_list_hashes_for_anime_by_anidb_id_from_torrent_stream)
	query.WriteString(" UNION ")
	if episode == "" {
		args = []any{anidbId + ":%"}

		query.WriteString(query_list_hashes_for_anime_by_anidb_id_from_anidb_torrent)
		args = append(args, anidbId, s, s)
	} else {
		args = []any{anidbId + ":" + episode}

		ep := util.SafeParseInt(episode, -1)
		query.WriteString(query_list_hashes_for_anime_by_anidb_id_from_anidb_torrent_with_episode)
		args = append(args, anidbId, s, s, "%,"+episode+",%", ep, ep)
	}
	rows, err := db.Query(query.String(), args...)
	if err != nil {
		log.Error("failed to list hashes by anidb id", "error", err, "anidb_id", anidbId, "episode", episode)
		return nil, err
	}
	defer rows.Close()

	hashes := []string{}
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		hashes = append(hashes, hash)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hashes, nil
}

var query_list_hashes_by_stremid_from_torrent_stream = fmt.Sprintf(
	"SELECT DISTINCT %s FROM %s WHERE %s = ? OR %s LIKE ?",
	ts.Column.Hash,
	ts.TableName,
	ts.Column.SId,
	ts.Column.SId,
)
var query_list_hashes_by_stremid_from_imdb_torrent = fmt.Sprintf(
	"SELECT %s FROM %s WHERE %s = ?",
	imdb_torrent.Column.Hash,
	imdb_torrent.TableName,
	imdb_torrent.Column.TId,
)
var query_list_hashes_by_stremid_from_imdb_torrent_for_series = fmt.Sprintf(
	"SELECT ito.%s FROM %s ito JOIN %s ti ON ito.%s = ti.%s WHERE ito.%s = ? AND CONCAT(',', ti.%s, ',') LIKE ? AND (ti.%s = '' OR CONCAT(',', ti.%s, ',') LIKE ?)",
	imdb_torrent.Column.Hash,
	imdb_torrent.TableName,
	TableName,
	imdb_torrent.Column.Hash,
	Column.Hash,
	imdb_torrent.Column.TId,
	Column.Seasons,
	Column.Episodes,
	Column.Episodes,
)

// ListHashesByStremIdFast returns only verified, pre-mapped episode/season
// streams. The expensive IMDb torrent_info season/episode fallback is left
// to background mapping instead of running on each live search.
// Non-scoped requests keep the original complete lookup semantics.
func ListHashesByStremIdFast(stremId string) ([]string, error) {
	nsid, err := ts.NormalizeStreamId(stremId)
	if err != nil {
		return nil, err
	}
	if nsid.IsAnime || !nsid.IsSeries() {
		return ListHashesByStremId(stremId)
	}

	query := "SELECT DISTINCT " + ts.Column.Hash + " FROM " + ts.TableName +
		" WHERE " + ts.Column.SId + " = ?"
	args := []any{stremId}
	if nsid.Episode == "" {
		query += " OR " + ts.Column.SId + " LIKE ?"
		args = append(args, stremId+":%")
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hashes := []string{}
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		hashes = append(hashes, hash)
	}
	return hashes, rows.Err()
}

func ListHashesByStremId(stremId string) ([]string, error) {
	nsid, err := ts.NormalizeStreamId(stremId)
	if err != nil {
		return nil, err
	}

	if nsid.IsAnime {
		return listHashesForAnimeByAniDBId(nsid.Id, nsid.Season, nsid.Episode)
	}

	query := ""
	var args []any

	if strings.Contains(stremId, ":") {
		args = make([]any, 0, 5)
		query += query_list_hashes_by_stremid_from_torrent_stream
		args = append(args, stremId)
		parts := strings.SplitN(stremId, ":", 3)
		args = append(args, parts[0])
		switch len(parts) {
		case 3:
			query += " UNION " + query_list_hashes_by_stremid_from_imdb_torrent_for_series
			args = append(args, parts[0], "%,"+parts[1]+",%", "%,"+parts[2]+",%")
		case 2:
			query += " UNION " + query_list_hashes_by_stremid_from_imdb_torrent_for_series
			args = append(args, parts[0], "%,"+parts[1]+",%", "%")
		}
	} else {
		args = make([]any, 0, 3)
		query += query_list_hashes_by_stremid_from_torrent_stream + " UNION " + query_list_hashes_by_stremid_from_imdb_torrent
		args = append(args, stremId, stremId+":%", stremId)
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		log.Error("failed to list hashes by strem id", "error", err, "stremId", stremId)
		return nil, err
	}
	defer rows.Close()

	hashes := []string{}
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		hashes = append(hashes, hash)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return hashes, nil
}

// IsTorrentInfoHash reports whether query is a complete v1 BTIH hash.
// The check is intentionally strict: only exact hashes bypass the title search.
func IsTorrentInfoHash(query string) bool {
	if len(query) != 40 {
		return false
	}
	for _, c := range query {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// ListHashesByTitleOrHash uses the primary key for a complete info hash.
// All other inputs retain the existing wildcard-capable title search.
func ListHashesByTitleOrHash(query string, limit int) ([]string, error) {
	query = strings.TrimSpace(query)
	if !IsTorrentInfoHash(query) {
		return ListHashesByTitleQuery(query, limit)
	}

	var hash string
	err := db.QueryRow("SELECT hash FROM "+TableName+" WHERE hash = ?", strings.ToLower(query)).Scan(&hash)
	if err == sql.ErrNoRows {
		return []string{}, nil
	}
	if err != nil {
		return nil, err
	}
	return []string{hash}, nil
}

func ListHashesByTitleQuery(query string, limit int) ([]string, error) {
	// Convert glob to SQL LIKE
	query = strings.ReplaceAll(query, "*", "%")
	query = strings.ReplaceAll(query, "?", "_")
	if !strings.ContainsAny(query, "%_") {
		query = "%" + query + "%"
	}

	sqlQuery := fmt.Sprintf("SELECT %s FROM %s WHERE %s LIKE ? LIMIT ?", Column.Hash, TableName, Column.TorrentTitle)
	rows, err := db.Query(sqlQuery, query, limit)
	if err != nil {
		log.Error("failed to list hashes by title query", "error", err, "query", query)
		return nil, err
	}
	defer rows.Close()

	hashes := []string{}
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		hashes = append(hashes, hash)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return hashes, nil
}

type TorrentItem struct {
	Hash         string              `json:"hash"`
	TorrentTitle string              `json:"name"`
	Size         int64               `json:"size"`
	Indexer      string              `json:"indexer"`
	Source       TorrentInfoSource   `json:"src"`
	Category     TorrentInfoCategory `json:"category"`
	Seeders      int                 `json:"seeders"`
	Leechers     int                 `json:"leechers"`
	Private      bool                `json:"private"`

	Files ts.Files `json:"files"`
}

type ListTorrentsData struct {
	Items      []TorrentItem `json:"items"`
	TotalItems int           `json:"total_items"`
}

var list_query_columns = strings.Join(
	func() []string {
		columns := []string{
			Column.Hash,
			Column.TorrentTitle,
			Column.Size,
			Column.Indexer,
			Column.Source,
			Column.Category,
			Column.Seeders,
			Column.Leechers,
			Column.Private,
		}
		cols := make([]string, len(columns))
		for i := range columns {
			cols[i] = `ti."` + columns[i] + `"`
		}
		return cols
	}(),
	",",
)

var query_list_by_stremid_select = fmt.Sprintf(
	"SELECT %s, %s(%s('p',ts.%s,'i',ts.%s,'s',ts.%s,'sid',ts.%s,'asid',ts.%s,'src',ts.%s,'vhash',ts.%s,'mi',jsonb(mi))) AS files",
	list_query_columns,
	db.FnJSONGroupArray,
	db.FnJSONObject,
	ts.Column.Path,
	ts.Column.Idx,
	ts.Column.Size,
	ts.Column.SId,
	ts.Column.ASId,
	ts.Column.Source,
	ts.Column.VideoHash,
)

var query_list_by_stremid_after_select = fmt.Sprintf(
	" FROM %s ti LEFT JOIN %s ts ON ti.%s = ts.%s AND ts.%s != ''",
	TableName,
	ts.TableName,
	Column.Hash,
	ts.Column.Hash,
	ts.Column.Source,
)
var query_list_by_stremid_cond_hashes_for_series = fmt.Sprintf(
	"%s IN (%s UNION %s)",
	Column.Hash,
	query_list_hashes_by_stremid_from_torrent_stream,
	query_list_hashes_by_stremid_from_imdb_torrent_for_series,
)
var query_list_by_stremid_cond_hashes_for_movie = fmt.Sprintf(
	"%s IN (%s UNION %s)",
	Column.Hash,
	query_list_hashes_by_stremid_from_torrent_stream,
	query_list_hashes_by_stremid_from_imdb_torrent,
)
var query_list_by_stremid_cond_no_missing_size = fmt.Sprintf(
	"%s > 0",
	Column.Size,
)
var query_list_by_stremid_after_cond = fmt.Sprintf(
	" GROUP BY %s",
	Column.Hash,
)

func ListByStremId(stremId string, excludeMissingSize bool) (*ListTorrentsData, error) {
	nsid, err := ts.NormalizeStreamId(stremId)
	if err != nil {
		return nil, err
	}

	if nsid.Id == "" {
		return &ListTorrentsData{
			Items:      []TorrentItem{},
			TotalItems: 0,
		}, nil
	}

	var query strings.Builder
	query.WriteString(query_list_by_stremid_select)
	query.WriteString(query_list_by_stremid_after_select)
	query.WriteString(" WHERE ")
	var args []any

	if nsid.IsAnime {
		query.WriteString(Column.Hash)
		query.WriteString(" IN (")
		s := util.SafeParseInt(nsid.Season, -1)
		query.WriteString(query_list_hashes_for_anime_by_anidb_id_from_torrent_stream)
		query.WriteString(" UNION ")
		if nsid.Episode == "" {
			args = make([]any, 0, 3)
			args = append(args, nsid.Id+":%")
			query.WriteString(query_list_hashes_for_anime_by_anidb_id_from_anidb_torrent)
			args = append(args, nsid.Id, s, s)
		} else {
			args = make([]any, 0, 5)
			args = append(args, nsid.Id+":"+nsid.Episode)

			ep := util.SafeParseInt(nsid.Episode, -1)
			query.WriteString(query_list_hashes_for_anime_by_anidb_id_from_anidb_torrent_with_episode)
			args = append(args, nsid.Id, s, s, "%,"+nsid.Episode+",%", ep, ep)
		}
		query.WriteString(")")
	} else {
		if nsid.Season != "" && nsid.Episode != "" {
			args = make([]any, 0, 5)
			query.WriteString(query_list_by_stremid_cond_hashes_for_series)
			args = append(args, stremId, nsid.Id, nsid.Id, "%,"+nsid.Season+",%", "%,"+nsid.Episode+",%")
		} else {
			args = make([]any, 0, 3)
			query.WriteString(query_list_by_stremid_cond_hashes_for_movie)
			args = append(args, stremId, stremId+":%", stremId)
		}
	}

	if excludeMissingSize {
		query.WriteString(" AND ")
		query.WriteString(query_list_by_stremid_cond_no_missing_size)
	}
	query.WriteString(query_list_by_stremid_after_cond)

	rows, err := db.Query(query.String(), args...)
	if err != nil {
		log.Error("failed to list torrents by strem id", "error", err, "stremId", stremId)
		return nil, err
	}
	defer rows.Close()

	items := []TorrentItem{}
	for rows.Next() {
		var item TorrentItem
		if err := rows.Scan(&item.Hash, &item.TorrentTitle, &item.Size, &item.Indexer, &item.Source, &item.Category, &item.Seeders, &item.Leechers, &item.Private, &item.Files); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	data := &ListTorrentsData{
		Items:      items,
		TotalItems: len(items),
	}
	return data, nil
}

var query_dump_torrents_before_cond = fmt.Sprintf(`
SELECT ti.%s,
       ti.%s,
       CASE WHEN ti.%s > 0 THEN ti.%s ELSE COALESCE(SUM(ts.%s), -1) END,
       (ti.%s <= 0)
FROM %s ti
         LEFT JOIN %s ts
                   ON ti.%s <= 0 AND ts.%s = ti.%s AND ts.%s >= 0
                       AND ts.%s != '' AND ts.%s NOT LIKE '%%:%%'
WHERE %s = %s `,
	Column.Hash,
	Column.TorrentTitle,
	Column.Size, Column.Size, ts.Column.Size,
	Column.Size,
	TableName,
	ts.TableName,
	Column.Size, ts.Column.Hash, Column.Hash, ts.Column.Size,
	ts.Column.SId, ts.Column.SId,
	Column.Private, db.BooleanFalse,
)
var query_dump_torrents_after_cond = fmt.Sprintf(
	" GROUP BY ti.%s",
	Column.Hash,
)

type DumpTorrentsItem struct {
	Hash         string `json:"hash"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	IsSizeApprox bool   `json:"_size_approx"`
}

func DumpTorrents(noApproxSize bool, noMissingSize bool, excludeSource []string) ([]DumpTorrentsItem, error) {
	var query string
	args := make([]any, len(excludeSource))

	if len(excludeSource) == 0 {
		query = query_dump_torrents_before_cond + query_dump_torrents_after_cond
	} else {
		query = query_dump_torrents_before_cond +
			"AND ti." + Column.Source + " NOT IN (" + util.RepeatJoin("?", len(excludeSource), ",") + ")" +
			query_dump_torrents_after_cond
		for i, src := range excludeSource {
			args[i] = src
		}
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []DumpTorrentsItem{}
	for rows.Next() {
		var item DumpTorrentsItem
		if err := rows.Scan(&item.Hash, &item.Name, &item.Size, &item.IsSizeApprox); err != nil {
			return nil, err
		}
		if noApproxSize && item.IsSizeApprox {
			item.Size = -1
			item.IsSizeApprox = false
		}
		if noMissingSize && item.Size <= 0 {
			continue
		}
		items = append(items, item)
	}
	return items, nil
}

type Stats struct {
	TotalCount    int            `json:"total_count"`
	CountBySource map[string]int `json:"count_by_source"`
	Streams       *ts.Stats      `json:"streams,omitempty"`
}

var stats_query = fmt.Sprintf(
	"SELECT %s, COUNT(%s) FROM %s GROUP BY %s",
	Column.Source,
	Column.Hash,
	TableName,
	Column.Source,
)

func GetStats() (*Stats, error) {
	totalCount := 0
	rows, err := db.Query(stats_query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	countBySource := map[string]int{}
	for rows.Next() {
		var source string
		var count int
		if err := rows.Scan(&source, &count); err != nil {
			return nil, err
		}
		countBySource[source] = count
		totalCount += count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	stats := &Stats{
		CountBySource: countBySource,
		TotalCount:    totalCount,
	}
	if tsStats, err := ts.GetStats(); err != nil {
		log.Error("failed to get torrent stream stats", "error", err)
	} else {
		stats.Streams = tsStats
	}
	return stats, nil
}

var exists_by_hash_query = fmt.Sprintf(
	"SELECT %s FROM %s WHERE %s IN ",
	Column.Hash,
	TableName,
	Column.Hash,
)

func ExistsByHash(hashes []string) (map[string]bool, error) {
	exists := make(map[string]bool, len(hashes))
	if len(hashes) == 0 {
		return exists, nil
	}

	for cHashes := range slices.Chunk(hashes, 2000) {
		query := exists_by_hash_query + "(" + util.RepeatJoin("?", len(cHashes), ",") + ")"
		args := make([]any, len(cHashes))
		for i, hash := range cHashes {
			args[i] = hash
		}
		rows, err := db.Query(query, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		for rows.Next() {
			var hash string
			if err := rows.Scan(&hash); err != nil {
				return nil, err
			}
			exists[hash] = true
		}

		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return exists, nil
}

// MatchLabResetStats reports how much data the reset actually touched.
// It helps distinguish a successful reset from a dashboard using another DB.
type MatchLabResetStats struct {
	Torrents int64 `json:"torrents"`
}

// ResetAllMatchLabMappings keeps the original programmatic error-only API.
func ResetAllMatchLabMappings(includeParsing bool) error {
	_, err := ResetAllMatchLabMappingsWithStats(includeParsing)
	return err
}

// matchLabResetBatchSize bounds how many torrent_info rows one reset batch
// rewrites, and so how long writers pause for it.
const matchLabResetBatchSize = 5000

// ResetAllMatchLabMappingsWithStats only invalidates MatchLab's per-torrent
// processing state. Unlike a destructive identity reset, this does not touch
// imdb_torrent, anidb_torrent or torrent_stream. The ordinary MatchLab mapping
// worker replaces derived identities for each torrent as it reprocesses it.
// Only rows that hold MatchLab state (or, with includeParsing, parser state)
// are rewritten: an already-pending row has nothing to reset. Rewritten rows
// get a new revision, so an older in-flight response cannot commit for them.
func ResetAllMatchLabMappingsWithStats(includeParsing bool) (MatchLabResetStats, error) {
	return ResetAllMatchLabMappingsInBatches(includeParsing, matchLabResetBatchSize, nil)
}

// ResetAllMatchLabMappingsInBatches resets every torrent in hash order,
// batchSize rows per short transaction. Each batch takes the global
// maintenance writer gate: workers that write several torrent_info rows per
// transaction (parser, MatchLab mapping, feed scraping, stream updates) cannot
// run alongside it and deadlock, yet they only pause for one batch at a time
// and keep working between batches. A torrent mapped between batches is
// either already reset (and correctly remapped) or still ahead (and reset).
// Only state from before the reset started is reset: a torrent the workers
// map (or parse) again between batches keeps that new result. The start time
// comes from the database clock, the same clock that stamps mapped_at and
// parsed_at. Retry times record no moment of their own and are always reset.
// onProgress, if set, receives the running total after every batch.
func ResetAllMatchLabMappingsInBatches(
	includeParsing bool, batchSize int, onProgress func(MatchLabResetStats),
) (MatchLabResetStats, error) {
	var stats MatchLabResetStats
	var started db.Timestamp
	if err := db.QueryRow("SELECT " + db.CurrentTimestamp).Scan(&started); err != nil {
		return stats, err
	}
	set := "matchlab_mapped_at = NULL, matchlab_retry_at = NULL, matchlab_retry_count = 0, " +
		"matchlab_parse_retry_at = NULL, matchlab_file_revision = matchlab_file_revision + 1"
	holds := "(matchlab_mapped_at <= ? OR (matchlab_mapped_at IS NULL AND " +
		"(matchlab_retry_at IS NOT NULL OR matchlab_parse_retry_at IS NOT NULL))"
	args := []any{started}
	if includeParsing {
		set += ", parser_version = 0, parser_input = '', parsed_at = NULL"
		holds += " OR parsed_at <= ? OR (parsed_at IS NULL AND (parser_version != 0 OR parser_input != ''))"
		args = append(args, started)
	}
	holds += ")"
	after := ""
	for {
		reset, last, err := resetMatchLabBatch(set, holds, args, after, max(1, batchSize))
		if err != nil {
			return stats, err
		}
		if last == "" {
			return stats, nil
		}
		stats.Torrents += reset
		after = last
		if onProgress != nil {
			onProgress(stats)
		}
	}
}

// resetMatchLabBatch resets the next batchSize hashes after `after` that
// hold state, and returns the batch's last hash, or "" when none is left.
// Resuming after the last hash reads the table once in total, in hash order.
func resetMatchLabBatch(set, holds string, holdsArgs []any, after string, batchSize int) (int64, string, error) {
	tx, err := db.BeginMaintenance()
	if err != nil {
		return 0, "", err
	}
	defer tx.Rollback()

	var last sql.NullString
	selectArgs := append(append([]any{after}, holdsArgs...), batchSize)
	if err := tx.QueryRow(
		"SELECT MAX(hash) FROM (SELECT hash FROM torrent_info WHERE hash > ? AND "+holds+
			" ORDER BY hash LIMIT ?) batch",
		selectArgs...,
	).Scan(&last); err != nil {
		return 0, "", err
	}
	if !last.Valid {
		return 0, "", tx.Commit()
	}
	updateArgs := append([]any{after, last.String}, holdsArgs...)
	res, err := tx.Exec("UPDATE torrent_info SET "+set+" WHERE hash > ? AND hash <= ? AND "+holds,
		updateArgs...)
	if err != nil {
		return 0, "", err
	}
	reset, err := res.RowsAffected()
	if err != nil {
		return 0, "", err
	}
	return reset, last.String, tx.Commit()
}

// ResetMatchLabMappingsByHashes requeues selected hashes for the external
// parser/matcher. Both identity families must be reset together: MatchLab owns
// IMDb, AniDB and the file-level coordinates as one atomic mapping result.
// Revision bumps prevent an older in-flight MatchLab response from restoring
// pre-reset identities. Only derived metadata is changed, never file records.
func ResetMatchLabMappingsByHashes(hashes []string, includeParsing bool) error {
	if len(hashes) == 0 {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for chunk := range slices.Chunk(hashes, 200) {
		cond, args := db.InStringValues(chunk)
		query := "UPDATE torrent_info SET matchlab_mapped_at = NULL, matchlab_retry_at = NULL, matchlab_retry_count = 0, " +
			"matchlab_parse_retry_at = NULL, matchlab_file_revision = matchlab_file_revision + 1"
		if includeParsing {
			query += ", parser_version = 0, parser_input = '', parsed_at = NULL"
		}
		if _, err = tx.Exec(query+" WHERE hash "+cond, args...); err != nil {
			return err
		}
		if _, err = tx.Exec("DELETE FROM imdb_torrent WHERE hash "+cond, args...); err != nil {
			return err
		}
		if _, err = tx.Exec("DELETE FROM anidb_torrent WHERE hash "+cond, args...); err != nil {
			return err
		}
		if _, err = tx.Exec("UPDATE torrent_stream SET sid = '*', asid = '' WHERE h "+cond+
			" AND (sid != '*' OR asid != '')", args...); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	for _, hash := range hashes {
		ts.InvalidateFilesByHash(hash)
	}
	return nil
}

// ResetMatchLabIdentitiesForNativeMatching clears identity data only for
// hashes that are about to be reparsed by Go-PTT after disconnecting MatchLab.
// Parse metadata and identity mappings are intentionally separate: a locally
// parsed torrent must not keep MatchLab's authoritative IMDb/AniDB mappings
// and thereby be skipped by native IMDb/AniDB matching workers.
// The operation is transactional and bounded to the successfully parsed hashes.
func ResetMatchLabIdentitiesForNativeMatching(hashes []string) error {
	if len(hashes) == 0 {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for chunk := range slices.Chunk(hashes, 200) {
		cond, args := db.InStringValues(chunk)
		if _, err := tx.Exec("DELETE FROM imdb_torrent WHERE hash "+cond, args...); err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM anidb_torrent WHERE hash "+cond, args...); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE torrent_stream SET sid = '', asid = '' WHERE h "+cond, args...); err != nil {
			return err
		}
		if _, err := tx.Exec(
			"UPDATE torrent_info SET matchlab_mapped_at = NULL, matchlab_retry_at = NULL, matchlab_parse_retry_at = NULL WHERE hash "+cond,
			args...,
		); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	for _, hash := range hashes {
		ts.InvalidateFilesByHash(hash)
	}
	return nil
}

// MatchLabPendingHash describes a torrent awaiting identity matching.
// FileRevision is an optimistic lock: fresh stream data during HTTP matching
// invalidates the in-flight snapshot and schedules a safe retry.
type MatchLabPendingHash struct {
	Hash         string
	FileRevision int64
	// Retry is set for a hash whose earlier mapping attempt failed.
	Retry bool
}

// GetMatchLabPendingHashes returns up to limit hashes to map: never-tried
// rows after the cursor in hash order first, then retries that are due. It
// also returns the cursor for the next call. Restarting from the first hash
// for every batch would walk again past every pending row that sorts before
// the eligible ones.
//
// New torrents go first: with a large backlog of no-match retries, retries
// first would fill every batch and new torrents would never be mapped.
//
// Each half has its own partial index (pending_unmapped, pending_retry), so
// rows waiting for a future retry and rows already mapped are never scanned.
// Both index predicates are IS NULL tests only: Postgres must be able to
// prove them from the query, or it walks the whole table.
func GetMatchLabPendingHashes(after string, limit int) ([]MatchLabPendingHash, string, error) {
	limit = max(1, min(limit, 500))
	hashes, err := queryMatchLabPending(
		"SELECT hash, matchlab_file_revision FROM torrent_info "+
			"WHERE matchlab_mapped_at IS NULL AND matchlab_retry_at IS NULL AND t_title = parser_input "+
			"AND parser_version = ? AND hash > ? ORDER BY hash LIMIT ?",
		matchlab.ParserVersion, after, limit,
	)
	if err != nil {
		return nil, after, err
	}
	if len(hashes) > 0 {
		after = hashes[len(hashes)-1].Hash
	}
	if len(hashes) >= limit {
		return hashes, after, nil
	}
	retries, err := queryMatchLabPending(
		"SELECT hash, matchlab_file_revision FROM torrent_info "+
			"WHERE matchlab_mapped_at IS NULL AND matchlab_retry_at IS NOT NULL AND matchlab_retry_at <= "+db.CurrentTimestamp+
			" AND t_title = parser_input AND parser_version = ? ORDER BY matchlab_retry_at LIMIT ?",
		matchlab.ParserVersion, limit-len(hashes),
	)
	if err != nil {
		return nil, after, err
	}
	for i := range retries {
		retries[i].Retry = true
	}
	return append(hashes, retries...), after, nil
}

func queryMatchLabPending(query string, args ...any) ([]MatchLabPendingHash, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	hashes := []MatchLabPendingHash{}
	for rows.Next() {
		var item MatchLabPendingHash
		if err := rows.Scan(&item.Hash, &item.FileRevision); err != nil {
			return nil, err
		}
		hashes = append(hashes, item)
	}
	return hashes, rows.Err()
}

// RetryMatchLabParse defers an invalid release or a temporarily failing API.
// The title check prevents an old request from suppressing a changed title.
func RetryMatchLabParse(hash string, title string, after time.Duration) error {
	when := db.Timestamp{Time: time.Now().Add(after)}
	_, err := db.Exec("UPDATE torrent_info SET matchlab_parse_retry_at = ? "+
		"WHERE hash = ? AND t_title = ? AND (parser_version != ? OR parser_input != t_title)",
		when, hash, title, matchlab.ParserVersion,
	)
	return err
}

// RetryMatchLabHash schedules retry after a transport or database error.
// Guarding by revision avoids delaying a newer file snapshot.
func RetryMatchLabHash(hash string, fileRevision int64, after time.Duration) error {
	when := db.Timestamp{Time: time.Now().Add(after)}
	_, err := db.Exec("UPDATE torrent_info SET matchlab_retry_at = ? "+
		"WHERE hash = ? AND matchlab_file_revision = ? AND matchlab_mapped_at IS NULL",
		when, hash, fileRevision,
	)
	return err
}

var query_get_imdb_unmapped_hashes = fmt.Sprintf(
	"SELECT ti.%s FROM %s ti LEFT JOIN %s ito ON ti.%s = ito.%s WHERE ti.%s = ti.%s AND ito.%s IS NULL LIMIT ?",
	Column.Hash,
	TableName,
	imdb_torrent.TableName,
	Column.Hash,
	imdb_torrent.Column.Hash,
	Column.TorrentTitle,
	Column.ParserInput,
	imdb_torrent.Column.TId,
)

func GetIMDBUnmappedHashes(limit int) ([]string, error) {
	hashes := []string{}
	limit = max(1, min(limit, 20000))

	rows, err := db.Query(query_get_imdb_unmapped_hashes, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		hashes = append(hashes, hash)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hashes, nil
}

var query_get_anidb_unmapped_hashes = fmt.Sprintf(
	"SELECT ti.%s FROM %s ti LEFT JOIN %s ato ON ti.%s = ato.%s WHERE ti.%s = ti.%s AND ato.%s IS NULL LIMIT ?",
	Column.Hash,
	TableName,
	anidb.TorrentTableName,
	Column.Hash,
	anidb.TorrentColumn.Hash,
	Column.TorrentTitle,
	Column.ParserInput,
	anidb.TorrentColumn.TId,
)

func GetAniDBUnmappedHashes(limit int) ([]string, error) {
	hashes := []string{}
	limit = max(1, min(limit, 20000))

	rows, err := db.Query(query_get_anidb_unmapped_hashes, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, err
		}
		hashes = append(hashes, hash)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hashes, nil
}

var query_set_missing_category = fmt.Sprintf(
	"UPDATE %s SET %s = ? WHERE %s = '' AND %s IN ",
	TableName,
	Column.Category,
	Column.Category,
	Column.Hash,
)

func SetMissingCategory(hashesByCategory map[TorrentInfoCategory][]string) {
	var wg sync.WaitGroup
	for category, hashes := range hashesByCategory {
		count := len(hashes)
		if count == 0 {
			continue
		}

		wg.Go(func() {

			query := query_set_missing_category + "(" + util.RepeatJoin("?", count, ",") + ")"
			args := make([]any, count+1)
			args[0] = category
			for i, hash := range hashes {
				args[i+1] = hash
			}
			if _, err := db.Exec(query, args...); err != nil {
				log.Error("failed to update missing category", "error", err, "category", category, "count", count)
			} else {
				log.Info("updated missing category", "category", category, "count", count)
			}
		})
	}
	wg.Wait()
}

var query_get_basic_info_by_hash = fmt.Sprintf(
	"SELECT %s, %s, %s FROM %s WHERE %s IN ",
	Column.Hash,
	Column.TorrentTitle,
	Column.Size,
	TableName,
	Column.Hash,
)

type BasicInfo struct {
	TorrentTitle string
	Size         int64
}

func GetBasicInfoByHash(hashes []string) (map[string]BasicInfo, error) {
	count := len(hashes)

	basicInfos := make(map[string]BasicInfo, count)

	if count == 0 {
		return basicInfos, nil
	}

	query := query_get_basic_info_by_hash + "(" + util.RepeatJoin("?", count, ",") + ")"
	args := make([]any, count)
	for i := range hashes {
		args[i] = hashes[i]
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var hash string
		basicInfo := BasicInfo{}
		if err := rows.Scan(&hash, &basicInfo.TorrentTitle, &basicInfo.Size); err != nil {
			return nil, err
		}
		basicInfos[hash] = basicInfo
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return basicInfos, nil
}

var query_mark_for_reparse_below_version = fmt.Sprintf(
	`UPDATE %s SET %s = '' WHERE %s < ? AND %s != ''`,
	TableName,
	Column.ParserInput,
	Column.ParserVersion,
	Column.ParserInput,
)

func MarkForReparseBelowVersion(version int) error {
	_, err := db.Exec(query_mark_for_reparse_below_version, version)
	return err
}
