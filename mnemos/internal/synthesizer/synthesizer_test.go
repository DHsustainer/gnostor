package synthesizer_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/dhsustainer/gnostor/mnemos/internal/config"
	"github.com/dhsustainer/gnostor/mnemos/internal/db"
	"github.com/dhsustainer/gnostor/mnemos/internal/synthesizer"
)

func openTestDB(t *testing.T) (*db.DB, func()) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "synth_test.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatalf("openTestDB: %v", err)
	}
	return database, func() {
		database.Close()
		os.Remove(path)
	}
}

func mustCreateSession(t *testing.T, database *db.DB, agentID, userID string) string {
	t.Helper()
	id := "session-" + agentID
	_, err := database.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO sessions (id, agent_id, user_id) VALUES (?, ?, ?)`,
		id, agentID, userID,
	)
	if err != nil {
		t.Fatalf("mustCreateSession: %v", err)
	}
	return id
}

func TestSynthesize_HotToWarm(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	sessionID := mustCreateSession(t, database, "agent1", "user1")

	// Insert enough episodes on the same topic to trigger consolidation
	cfg := config.Default()
	threshold := cfg.Synthesis.HotToWarmThreshold // default 5

	for i := 0; i < threshold+2; i++ {
		ep := &db.Episode{
			SessionID: sessionID,
			AgentID:   "agent1",
			UserID:    "user1",
			Title:     "Go performance test",
			Type:      db.EpisodeTypeLearning,
			Content:   "Go is fast and efficient for concurrent workloads",
			TopicKey:  "go-perf",
			Importance: 7,
		}
		if err := database.CreateEpisode(ctx, ep); err != nil {
			t.Fatalf("CreateEpisode %d: %v", i, err)
		}
	}

	result, err := synthesizer.Synthesize(ctx, database, cfg)
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}

	if result.Hot.EpisodesScanned == 0 {
		t.Error("expected episodes to be scanned")
	}
	if result.Hot.FactsCreated == 0 {
		t.Errorf("expected at least 1 fact created, got %d created, %d updated",
			result.Hot.FactsCreated, result.Hot.FactsUpdated)
	}

	// Verify the fact was actually persisted
	facts, err := database.GetFactsByTopic(ctx, "agent1", "user1", "go-perf")
	if err != nil {
		t.Fatalf("GetFactsByTopic: %v", err)
	}
	if len(facts) == 0 {
		t.Error("expected at least 1 fact in warm layer after synthesis")
	}
}

func TestSynthesize_WarmToCold(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	cfg := config.Default()

	// Insert a fact with enough revisions and importance to be promoted
	minRevisions := cfg.Synthesis.WarmToColdRevisions // default 3
	fact := &db.Fact{
		AgentID:    "agent1",
		UserID:     "user1",
		Title:      "Important fact",
		Type:       db.FactTypeLearning,
		Content:    "This fact has been seen many times",
		TopicKey:   "important-topic",
		Importance: cfg.Layers.Cold.ImportanceThreshold + 2,
		Revision:   minRevisions,
		Confidence: 0.9,
	}
	opts := db.UpsertFactOptions{AgentID: "agent1", UserID: "user1", TopicKey: "important-topic"}
	if err := database.UpsertFact(ctx, opts, fact); err != nil {
		t.Fatalf("UpsertFact: %v", err)
	}

	// Manually bump the revision count to trigger warm→cold
	for i := 1; i < minRevisions; i++ {
		f2 := &db.Fact{
			AgentID: "agent1", UserID: "user1",
			Title: "Important fact", Type: db.FactTypeLearning,
			Content: "Updated content", TopicKey: "important-topic",
			Importance: cfg.Layers.Cold.ImportanceThreshold + 2,
		}
		if err := database.UpsertFact(ctx, opts, f2); err != nil {
			t.Fatalf("UpsertFact revision %d: %v", i, err)
		}
	}

	result, err := synthesizer.Synthesize(ctx, database, cfg)
	if err != nil {
		t.Fatalf("Synthesize: %v", err)
	}

	if result.Warm.FactsScanned == 0 {
		t.Error("expected facts to be scanned in warm→cold pass")
	}
	if result.Warm.CoreMemoriesAdded == 0 {
		t.Errorf("expected at least 1 core memory added, got %d", result.Warm.CoreMemoriesAdded)
	}
}

func TestSynthesize_Empty(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	cfg := config.Default()
	result, err := synthesizer.Synthesize(context.Background(), database, cfg)
	if err != nil {
		t.Fatalf("Synthesize on empty DB: %v", err)
	}
	if result.Hot.EpisodesScanned != 0 {
		t.Errorf("expected 0 episodes scanned on empty DB, got %d", result.Hot.EpisodesScanned)
	}
}
