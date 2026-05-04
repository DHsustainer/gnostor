package db_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/dhsustainer/gnostor/mnemos/internal/db"
)

// openTestDB creates a temporary file-based DB for tests (FTS5 works with files).
// Returns the DB and a cleanup function.
func openTestDB(t *testing.T) (*db.DB, func()) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatalf("openTestDB: %v", err)
	}
	cleanup := func() {
		database.Close()
		os.Remove(path)
	}
	return database, cleanup
}

// mustCreateSession inserts a minimal session row and returns its ID.
func mustCreateSession(t *testing.T, database *db.DB, agentID, userID string) string {
	t.Helper()
	id := "session-test-" + agentID
	_, err := database.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO sessions (id, agent_id, user_id) VALUES (?, ?, ?)`,
		id, agentID, userID,
	)
	if err != nil {
		t.Fatalf("mustCreateSession: %v", err)
	}
	return id
}
