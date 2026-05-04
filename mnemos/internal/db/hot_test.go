package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/dhsustainer/gnostor/mnemos/internal/db"
)

func TestEpisodeCRUD(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	sessionID := mustCreateSession(t, database, "agent1", "user1")

	ep := &db.Episode{
		SessionID:  sessionID,
		AgentID:    "agent1",
		UserID:     "user1",
		Title:      "Test episode",
		Type:       db.EpisodeTypeDiscovery,
		Content:    "This is test content",
		TopicKey:   "testing",
		Importance: 7,
	}

	if err := database.CreateEpisode(ctx, ep); err != nil {
		t.Fatalf("CreateEpisode: %v", err)
	}
	if ep.ID == 0 {
		t.Fatal("expected non-zero ID after create")
	}

	got, err := database.GetEpisode(ctx, ep.ID)
	if err != nil {
		t.Fatalf("GetEpisode: %v", err)
	}
	if got.Title != ep.Title {
		t.Errorf("got title %q, want %q", got.Title, ep.Title)
	}
	if got.Importance != ep.Importance {
		t.Errorf("got importance %d, want %d", got.Importance, ep.Importance)
	}
}

func TestDeleteEpisode(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	sessionID := mustCreateSession(t, database, "agent1", "user1")

	ep := &db.Episode{
		SessionID: sessionID,
		AgentID:   "agent1",
		UserID:    "user1",
		Title:     "Delete me",
		Type:      db.EpisodeTypePersonal,
		Content:   "content",
	}
	if err := database.CreateEpisode(ctx, ep); err != nil {
		t.Fatalf("CreateEpisode: %v", err)
	}

	if err := database.DeleteEpisode(ctx, ep.ID); err != nil {
		t.Fatalf("DeleteEpisode: %v", err)
	}

	got, err := database.GetEpisode(ctx, ep.ID)
	if err == nil && got != nil {
		t.Error("expected episode to be deleted but it still exists")
	}
}

func TestListEpisodes(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	sessionID := mustCreateSession(t, database, "agent1", "user1")

	for i := 0; i < 5; i++ {
		ep := &db.Episode{
			SessionID: sessionID,
			AgentID:   "agent1",
			UserID:    "user1",
			Title:     "Episode",
			Type:      db.EpisodeTypeDiscovery,
			Content:   "content",
			TopicKey:  "topic1",
		}
		if err := database.CreateEpisode(ctx, ep); err != nil {
			t.Fatalf("CreateEpisode %d: %v", i, err)
		}
	}

	episodes, err := database.ListEpisodes(ctx, db.ListEpisodesOptions{
		AgentID: "agent1",
		UserID:  "user1",
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("ListEpisodes: %v", err)
	}
	if len(episodes) != 5 {
		t.Errorf("got %d episodes, want 5", len(episodes))
	}
}

func TestPruneExpiredEpisodes(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	sessionID := mustCreateSession(t, database, "agent1", "user1")

	// Insert one expired episode manually
	_, err := database.ExecContext(ctx,
		`INSERT INTO episodes (session_id, agent_id, user_id, title, type, content, expires_at)
		 VALUES (?, 'agent1', 'user1', 'old', 'discovery', 'old content', ?)`,
		sessionID, time.Now().Add(-24*time.Hour),
	)
	if err != nil {
		t.Fatalf("insert expired episode: %v", err)
	}

	count, err := database.PruneExpiredEpisodes(ctx)
	if err != nil {
		t.Fatalf("PruneExpiredEpisodes: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 pruned, got %d", count)
	}
}
