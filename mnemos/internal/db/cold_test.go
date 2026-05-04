package db_test

import (
	"context"
	"testing"

	"github.com/dhsustainer/gnostor/mnemos/internal/db"
)

func TestCoreMemoryCRUD(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	cm := &db.CoreMemory{
		AgentID:    "agent1",
		UserID:     "user1",
		Title:      "Core fact",
		Content:    "This is permanent",
		TopicKey:   "core-topic",
		Importance: 9,
		Source:     "test",
	}

	if err := database.CreateCoreMemory(ctx, cm); err != nil {
		t.Fatalf("CreateCoreMemory: %v", err)
	}
	if cm.ID == 0 {
		t.Fatal("expected non-zero ID after create")
	}

	got, err := database.GetCoreMemoryByID(ctx, cm.ID)
	if err != nil {
		t.Fatalf("GetCoreMemoryByID: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil core memory")
	}
	if got.Title != cm.Title {
		t.Errorf("title: got %q, want %q", got.Title, cm.Title)
	}

	if err := database.UpdateCoreMemory(ctx, cm.ID, "updated content", "Updated Title"); err != nil {
		t.Fatalf("UpdateCoreMemory: %v", err)
	}

	updated, err := database.GetCoreMemoryByID(ctx, cm.ID)
	if err != nil {
		t.Fatalf("GetCoreMemoryByID after update: %v", err)
	}
	if updated.Content != "updated content" {
		t.Errorf("content after update: got %q, want %q", updated.Content, "updated content")
	}

	if err := database.DeleteCoreMemory(ctx, cm.ID); err != nil {
		t.Fatalf("DeleteCoreMemory: %v", err)
	}

	deleted, err := database.GetCoreMemoryByID(ctx, cm.ID)
	if err != nil {
		t.Fatalf("GetCoreMemoryByID after delete: %v", err)
	}
	if deleted != nil {
		t.Error("expected nil after delete")
	}
}

func TestGetCoreMemories(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	for i := 0; i < 3; i++ {
		cm := &db.CoreMemory{
			AgentID: "agent1", UserID: "user1",
			Title:      "Core memory",
			Content:    "content",
			TopicKey:   "topic",
			Importance: 8,
			Source:     "test",
		}
		if err := database.CreateCoreMemory(ctx, cm); err != nil {
			t.Fatalf("CreateCoreMemory %d: %v", i, err)
		}
	}

	memories, err := database.GetCoreMemories(ctx, "agent1", "user1", 10)
	if err != nil {
		t.Fatalf("GetCoreMemories: %v", err)
	}
	if len(memories) != 3 {
		t.Errorf("got %d memories, want 3", len(memories))
	}
}

func TestIdentityCRUD(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	identity := &db.Identity{
		AgentID:     "agent1",
		UserID:      "user1",
		Name:        "Gnostor",
		Traits:      "helpful,precise",
		Skills:      "coding,research",
		Preferences: "concise responses",
		Summary:     "An AI assistant with memory",
		Personality: "professional",
	}

	if err := database.UpdateIdentity(ctx, identity); err != nil {
		t.Fatalf("UpdateIdentity: %v", err)
	}

	got, err := database.GetIdentity(ctx, "agent1", "user1")
	if err != nil {
		t.Fatalf("GetIdentity: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil identity")
	}
	if got.Name != identity.Name {
		t.Errorf("name: got %q, want %q", got.Name, identity.Name)
	}
}

func TestUserProfileCRUD(t *testing.T) {
	database, cleanup := openTestDB(t)
	defer cleanup()

	ctx := context.Background()
	profile := &db.UserProfile{
		UserID:     "user1",
		Name:       "Daniel",
		Nickname:   "Dan",
		Language:   "es",
		Timezone:   "America/Bogota",
		Occupation: "Developer",
	}

	if err := database.UpdateUserProfile(ctx, profile); err != nil {
		t.Fatalf("UpdateUserProfile: %v", err)
	}

	got, err := database.GetUserProfile(ctx, "user1")
	if err != nil {
		t.Fatalf("GetUserProfile: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil profile")
	}
	if got.Name != profile.Name {
		t.Errorf("name: got %q, want %q", got.Name, profile.Name)
	}
	if got.Language != profile.Language {
		t.Errorf("language: got %q, want %q", got.Language, profile.Language)
	}
}
