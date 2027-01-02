package db

import (
	"errors"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/MunifTanjim/stremthru/internal/util"
)

type DBDialect string

const (
	DBDialectPostgres DBDialect = "postgres"
	DBDialectSQLite   DBDialect = "sqlite"
)

type ConnectionURI struct {
	*url.URL
	DriverName    string
	Dialect       DBDialect
	MaxConnection int
	MinConnection int
}

type DSNModifier func(u *url.URL, q *url.Values)

func (uri ConnectionURI) DSN(mods ...DSNModifier) string {
	u, err := url.Parse(uri.URL.String())
	if err != nil {
		log.Fatalf("failed to generate dsn: %v\n", err)
	}

	switch u.Scheme {
	case "sqlite":
		q := u.Query()
		q.Set("mode", "rwc")
		busyTimeout := q.Get("_busy_timeout")
		if busyTimeout == "" {
			busyTimeout = q.Get("_timeout")
		}
		if ms, err := strconv.Atoi(busyTimeout); err != nil || ms < 5000 {
			busyTimeout = "5000"
		}
		q.Del("_timeout")
		q.Set("_busy_timeout", busyTimeout)
		q.Set("_cache_size", "-64000")
		q.Set("_journal_mode", "WAL")
		q.Set("_loc", "UTC")
		q.Set("_synchronous", "NORMAL")
		q.Set("_txlock", "immediate")
		for _, mod := range mods {
			mod(u, &q)
		}
		u.RawQuery = q.Encode()
		dsn := u.String()
		if u.Scheme == "file" {
			dsn = strings.Replace(dsn, "file://", "file:", 1)
		}
		return dsn
	case "postgresql":
		q := u.Query()
		if uri.MaxConnection != 0 {
			q.Set("pool_max_conns", strconv.Itoa(uri.MaxConnection))
		}
		if uri.MinConnection != 0 {
			q.Set("pool_min_conns", strconv.Itoa(uri.MinConnection))
		}
		for _, mod := range mods {
			mod(u, &q)
		}
		u.RawQuery = q.Encode()
		return u.String()
	default:
		return u.String()
	}
}

func ParseConnectionURI(connection_uri string) (ConnectionURI, error) {
	uri := ConnectionURI{}

	u, err := url.Parse(connection_uri)
	if err != nil {
		return uri, err
	}

	uri.URL = u

	switch u.Scheme {
	case "sqlite":
		uri.Dialect = DBDialectSQLite
		uri.DriverName = "sqlite3"
		if u.Host != "" && u.Host != "." {
			return uri, errors.New("invalid path, must start with '/' or './'")
		}
	case "postgresql":
		uri.Dialect = DBDialectPostgres
		uri.DriverName = "pgx"
	default:
		return uri, errors.New("unsupported scheme: " + u.Scheme)
	}

	q := u.Query()
	if q.Has("max_conns") {
		uri.MaxConnection = util.MustParseInt(q.Get("max_conns"))
		q.Del("max_conns")
	}
	if q.Has("min_conns") {
		uri.MinConnection = util.MustParseInt(q.Get("min_conns"))
		q.Del("min_conns")
	}
	u.RawQuery = q.Encode()

	return uri, nil
}

func adaptQuery(query string) string {
	if Dialect == DBDialectSQLite {
		return query
	}

	if !utf8.ValidString(query) {
		return adaptQueryRunes(query)
	}

	count := strings.Count(query, "?")
	if count == 0 {
		return query
	}

	var q strings.Builder
	// Each '?' becomes '$' plus at most len(Itoa(count)) digits.
	q.Grow(len(query) + count*len(strconv.Itoa(count)))
	var digits [20]byte
	pos := 1
	for {
		i := strings.IndexByte(query, '?')
		if i < 0 {
			q.WriteString(query)
			break
		}
		q.WriteString(query[:i])
		q.WriteByte('$')
		q.Write(strconv.AppendInt(digits[:0], int64(pos), 10))
		pos++
		query = query[i+1:]
	}

	return q.String()
}

// adaptQueryRunes is adaptQuery for a query that is not valid UTF-8: it writes
// each invalid byte as U+FFFD, like ranging over the string does.
func adaptQueryRunes(query string) string {
	var q strings.Builder
	pos := 1

	for _, char := range query {
		if char == '?' {
			q.WriteRune('$')
			q.WriteString(strconv.Itoa(pos))
			pos++
		} else {
			q.WriteRune(char)
		}
	}

	return q.String()
}

func JoinColumnNames(columns ...string) string {
	return `"` + strings.Join(columns, `","`) + `"`
}

func JoinPrefixedColumnNames(prefix string, columns ...string) string {
	return prefix + `"` + strings.Join(columns, `",`+prefix+`"`) + `"`
}

func ToValues[T any](values []T, format string) string {
	args := make([]any, len(values))
	for i, value := range values {
		args[i] = value
	}
	return fmt.Sprintf(util.RepeatJoin(format, len(values), ","), args...)
}

// TimeBucketExpr returns a dialect-specific SQL expression that buckets a
// unix timestamp column into ISO 8601 strings. interval must be "hour" or "day".
func TimeBucketExpr(column, interval string) (string, error) {
	switch Dialect {
	case DBDialectSQLite:
		switch interval {
		case "hour":
			return fmt.Sprintf(`strftime('%%Y-%%m-%%dT%%H:00:00Z', %s, 'unixepoch')`, column), nil
		case "day":
			return fmt.Sprintf(`strftime('%%Y-%%m-%%dT00:00:00Z', %s, 'unixepoch')`, column), nil
		}
	case DBDialectPostgres:
		switch interval {
		case "hour":
			return fmt.Sprintf(`to_char(date_trunc('hour', %s), 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`, column), nil
		case "day":
			return fmt.Sprintf(`to_char(date_trunc('day', %s), 'YYYY-MM-DD"T"HH24:MI:SS"Z"')`, column), nil
		}
	default:
		return "", fmt.Errorf("unsupported db dialect: %s", Dialect)
	}
	return "", fmt.Errorf("unsupported time bucket interval: %s", interval)
}

var nonAlphaNumericRegex = regexp.MustCompile(`[^a-z0-9]`)
var whitespacesRegex = regexp.MustCompile(`\s{2,}`)
var fts5SymbolRegex = regexp.MustCompile(`[-+*:^]`)

func PrepareFTS5Query(query string, lenient bool) string {
	query = whitespacesRegex.ReplaceAllLiteralString(fts5SymbolRegex.ReplaceAllLiteralString(strings.ReplaceAll(query, `"`, `""`), " "), " ")
	if strings.TrimSpace(query) == "" {
		return ""
	}
	sep := `" "`
	if lenient {
		sep = `" OR "`
	}
	return `"` + strings.Join(strings.Split(query, " "), sep) + `"`
}

func sqliteInStringValues(values []string) (query string, args []any) {
	if len(values) == 0 {
		return "IN (NULL)", nil
	}
	args = make([]any, len(values))
	for i := range values {
		args[i] = values[i]
	}
	query = "IN (" + util.RepeatJoin("?", len(values), ",") + ")"
	return query, args
}

func postgresInStringValues(values []string) (query string, args []any) {
	if len(values) == 0 {
		return "= ANY('{}'::text[])", nil
	}
	query = "= ANY(?::text[])"
	return query, []any{values}
}
