package nzb_info

import (
	"database/sql"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/db"
)

func review2NZBInfoDB(t *testing.T) *sql.DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	_, err = sqlDB.Exec(`CREATE TABLE nzb_info (
		id TEXT, hash TEXT, name TEXT, size INTEGER, file_count INTEGER,
		password TEXT, url TEXT, files TEXT, streamable INTEGER, user TEXT,
		date INTEGER, status TEXT, indexer_id INTEGER, inspection_meta TEXT,
		cat INTEGER, uat INTEGER
	)`)
	if err != nil {
		t.Fatalf("create nzb_info table: %v", err)
	}
	db.SetForTesting(sqlDB, t.Cleanup)
	return sqlDB
}

func review2InsertNZBInfo(t *testing.T, sqlDB *sql.DB, hash, user string) {
	t.Helper()
	_, err := sqlDB.Exec(`INSERT INTO nzb_info
		(id, hash, name, size, file_count, password, url, files, streamable, user, date, status, indexer_id, inspection_meta, cat, uat)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"id-"+hash, hash, "name", 1, 1, "", "http://127.0.0.1:9/nzb", "[]", 1, user, 0, "downloaded", nil, "null", 0, 0)
	if err != nil {
		t.Fatalf("insert nzb_info: %v", err)
	}
}

func TestGetByHashForUser(t *testing.T) {
	sqlDB := review2NZBInfoDB(t)
	review2InsertNZBInfo(t, sqlDB, "hash-a", "user-a")
	review2InsertNZBInfo(t, sqlDB, "hash-b", "user-b")
	review2InsertNZBInfo(t, sqlDB, "hash-legacy", "")

	cases := []struct {
		name string
		hash string
		user string
		want bool
	}{
		{"owner", "hash-a", "user-a", true},
		{"other-user", "hash-b", "user-a", false},
		{"other-user-missing", "hash-missing", "user-a", false},
		{"legacy-unowned", "hash-legacy", "user-a", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			info, err := GetByHashForUser(tc.hash, tc.user)
			if err != nil {
				t.Fatalf("lookup: %v", err)
			}
			if got := info != nil; got != tc.want {
				t.Fatalf("found = %v, want %v", got, tc.want)
			}
		})
	}

	if info, err := GetByHash("hash-b"); err != nil || info == nil {
		t.Fatalf("unscoped lookup regressed: info=%v err=%v", info != nil, err)
	}
}
