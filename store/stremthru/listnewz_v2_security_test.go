package stremthru

import (
	"database/sql"
	"testing"

	"github.com/MunifTanjim/stremthru/internal/config"
	"github.com/MunifTanjim/stremthru/internal/db"
	"github.com/MunifTanjim/stremthru/internal/usenet/nzb_info"
	"github.com/MunifTanjim/stremthru/store"
)

// (3) ListNewz only shows the caller's NZBs and jobs, plus legacy rows without a user.
func TestV2ListNewzScopedToUser(t *testing.T) {
	user := "reviewuser"
	password := config.Auth.GetPassword(user)
	if password == "" {
		t.Skip("reviewuser not configured")
	}
	sqlDB, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	for _, q := range []string{
		`CREATE TABLE nzb_info (id TEXT, hash TEXT, name TEXT, size INTEGER, file_count INTEGER, password TEXT, url TEXT, files TEXT, streamable INTEGER, user TEXT, date INTEGER, status TEXT, indexer_id INTEGER, inspection_meta TEXT, cat INTEGER, uat INTEGER)`,
		`CREATE TABLE job_queue (name TEXT, key TEXT, payload TEXT, status TEXT, error TEXT, priority INTEGER, process_after INTEGER, cat INTEGER, uat INTEGER)`,
	} {
		if _, err := sqlDB.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	db.SetForTesting(sqlDB, t.Cleanup)
	for _, r := range [][2]string{{"own", user}, {"other", "someone-else"}, {"legacy", ""}} {
		if _, err := sqlDB.Exec(`INSERT INTO nzb_info VALUES (?,?,?,1,1,'','http://127.0.0.1:9/nzb','[]',1,?,0,'downloaded',NULL,'null',0,0)`, "id-"+r[0], "info-"+r[0], r[0], r[1]); err != nil {
			t.Fatal(err)
		}
		if _, err := sqlDB.Exec(`INSERT INTO job_queue VALUES (?,?,?,'queued','[]',0,0,0,0)`, nzb_info.JobQueueName, "job-"+r[0], `{"name":"`+r[0]+`","url":"u","user":"`+r[1]+`"}`); err != nil {
			t.Fatal(err)
		}
	}

	c := NewStoreClient(&StoreClientConfig{})
	data, err := c.ListNewz(&store.ListNewzParams{Ctx: store.Ctx{APIKey: user + ":" + password}})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	got := map[string]bool{}
	for _, it := range data.Items {
		got[it.Id] = true
	}
	for _, id := range []string{"info-own", "info-legacy", "job-own", "job-legacy"} {
		if !got[id] {
			t.Errorf("missing %s", id)
		}
	}
	for _, id := range []string{"info-other", "job-other"} {
		if got[id] {
			t.Errorf("leaked %s", id)
		}
	}
	if data.TotalItems != 4 {
		t.Errorf("total = %d, want 4", data.TotalItems)
	}

	if _, err := c.ListNewz(&store.ListNewzParams{Ctx: store.Ctx{APIKey: user + ":wrong"}}); err == nil {
		t.Error("wrong password listed newz")
	}
}
