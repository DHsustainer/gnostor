package db_test

import (
	"context"
	"testing"

	"github.com/dhsustainer/gnostor/mnemos/internal/db"
)

func TestUpsertFact_Create(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	fact := &db.Fact{
		AgentID:  "agent1",
		UserID:   "user1",
		Title:    "Go is fast",
		Type:     db.FactTypeLearning,
		Content:  "Go compiles to native machine code and is very fast.",
		TopicKey: "go-performance",
	}

	opts := db.UpsertFactOptions{AgentID: "agent1", UserID: "user1", TopicKey: "go-performance"}
	if err := database.UpsertFact(ctx, opts, fact); err != nil {
		t.Fatalf("UpsertFact (create): %v", err)
	}
	if fact.ID == 0 {
		t.Fatal("expected non-zero ID after insert")
	}
	if fact.Revision != 1 {
		t.Errorf("initial revision: got %d, want 1", fact.Revision)
	}
}

func TestUpsertFact_Update(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	opts := db.UpsertFactOptions{AgentID: "agent1", UserID: "user1", TopicKey: "topic-a"}

	first := &db.Fact{
		AgentID: "agent1", UserID: "user1",
		Title: "First", Type: db.FactTypeLearning, Content: "First content", TopicKey: "topic-a",
	}
	if err := database.UpsertFact(ctx, opts, first); err != nil {
		t.Fatalf("first upsert: %v", err)
	}

	second := &db.Fact{
		AgentID: "agent1", UserID: "user1",
		Title: "Second", Type: db.FactTypeLearning, Content: "Updated content", TopicKey: "topic-a",
	}
	if err := database.UpsertFact(ctx, opts, second); err != nil {
		t.Fatalf("second upsert: %v", err)
	}

	if second.Revision != 2 {
		t.Errorf("revision after update: got %d, want 2", second.Revision)
	}
}

func TestUpdateFact(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	fact := &db.Fact{
		AgentID: "agent1", UserID: "user1",
		Title: "Original", Type: db.FactTypeLearning, Content: "original content", TopicKey: "upd-topic",
	}
	opts := db.UpsertFactOptions{AgentID: "agent1", UserID: "user1", TopicKey: "upd-topic"}
	if err := database.UpsertFact(ctx, opts, fact); err != nil {
		t.Fatalf("UpsertFact: %v", err)
	}

	if err := database.UpdateFact(ctx, fact.ID, "new content", "New Title"); err != nil {
		t.Fatalf("UpdateFact: %v", err)
	}

	got, err := database.GetFact(ctx, fact.ID)
	if err != nil {
		t.Fatalf("GetFact after update: %v", err)
	}
	if got.Content != "new content" {
		t.Errorf("got content %q, want %q", got.Content, "new content")
	}
}

func TestDeleteFact(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	fact := &db.Fact{
		AgentID: "agent1", UserID: "user1",
		Title: "Delete me", Type: db.FactTypeLearning, Content: "bye", TopicKey: "del-topic",
	}
	opts := db.UpsertFactOptions{AgentID: "agent1", UserID: "user1", TopicKey: "del-topic"}
	if err := database.UpsertFact(ctx, opts, fact); err != nil {
		t.Fatalf("UpsertFact: %v", err)
	}

	if err := database.DeleteFact(ctx, fact.ID); err != nil {
		t.Fatalf("DeleteFact: %v", err)
	}

	got, err := database.GetFact(ctx, fact.ID)
	if err != nil {
		t.Fatalf("GetFact after delete: %v", err)
	}
	if got != nil {
		t.Error("expected nil after delete, got fact")
	}
}

func TestGetAllFacts(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	for i, topic := range []string{"t1", "t2", "t3"} {
		f := &db.Fact{
			AgentID: "agent1", UserID: "user1",
			Title: "Fact", Type: db.FactTypeLearning, Content: "content", TopicKey: topic,
			Importance: i + 3,
		}
		opts := db.UpsertFactOptions{AgentID: "agent1", UserID: "user1", TopicKey: topic}
		if err := database.UpsertFact(ctx, opts, f); err != nil {
			t.Fatalf("UpsertFact %d: %v", i, err)
		}
	}

	facts, err := database.GetAllFacts(ctx, "agent1", "user1", 10)
	if err != nil {
		t.Fatalf("GetAllFacts: %v", err)
	}
	if len(facts) != 3 {
		t.Errorf("got %d facts, want 3", len(facts))
	}
}

func TestGetFactsByTopic(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	// Two facts on same topic with different agent (should filter correctly)
	for _, agent := range []string{"agent1", "agent2"} {
		f := &db.Fact{
			AgentID: agent, UserID: "user1",
			Title: "Fact", Type: db.FactTypeLearning, Content: "content", TopicKey: "shared-topic",
		}
		opts := db.UpsertFactOptions{AgentID: agent, UserID: "user1", TopicKey: "shared-topic"}
		if err := database.UpsertFact(ctx, opts, f); err != nil {
			t.Fatalf("UpsertFact %s: %v", agent, err)
		}
	}

	facts, err := database.GetFactsByTopic(ctx, "agent1", "user1", "shared-topic")
	if err != nil {
		t.Fatalf("GetFactsByTopic: %v", err)
	}
	if len(facts) != 1 {
		t.Errorf("got %d facts for agent1, want 1", len(facts))
	}
}
