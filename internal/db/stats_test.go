package db

import (
	"database/sql"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func TestNewPoolStats(t *testing.T) {
	database, err := sql.Open("sqlite3", "file:"+t.TempDir()+"/stats.db?mode=rwc")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	database.SetMaxOpenConns(1)

	conn, err := database.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		database.Exec("SELECT 1")
	}()
	for database.Stats().WaitCount == 0 {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(5 * time.Millisecond)
	conn.Close()
	<-done

	stats := newPoolStats(database.Stats())
	if stats.MaxOpen != 1 || stats.Open != 1 || stats.InUse != 0 || stats.Idle != 1 {
		t.Errorf("unexpected pool counts: %+v", stats)
	}
	if stats.WaitCount != 1 {
		t.Errorf("wait_count = %d, want 1", stats.WaitCount)
	}
	if stats.WaitDurationMs < 5 {
		t.Errorf("wait_duration_ms = %v, want >= 5", stats.WaitDurationMs)
	}
}
