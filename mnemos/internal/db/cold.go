package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Identity struct {
	AgentID      string
	UserID       string
	Name         string
	BornAt       time.Time
	LastSeen     time.Time
	SessionCount int
	Traits       string
	Skills       string
	Preferences  string
	Summary      string
	Personality  string
}

type UserProfile struct {
	UserID        string
	Name          string
	Nickname      string
	Language      string
	Timezone      string
	City          string
	Country       string
	Occupation    string
	Company       string
	BornAt        time.Time
	LastUpdated   time.Time
	Preferences   string
	Values        string
	HealthNotes   string
	Routine       string
	Relationships string
	Goals         string
	Summary       string
}

type CoreMemory struct {
	ID         int64
	AgentID    string
	UserID     string
	Title      string
	Content    string
	TopicKey   string
	Importance int
	Source     string
	Emotion    string
	CreatedAt  time.Time
	Tags       []string
}

func (db *DB) GetIdentity(ctx context.Context, agentID, userID string) (*Identity, error) {
	identity := &Identity{}
	query := `SELECT agent_id, user_id, name, born_at, last_seen, session_count, traits, skills, preferences, summary, personality 
		FROM identities WHERE agent_id = ? AND user_id = ?`

	err := db.QueryRowContext(ctx, query, agentID, userID).Scan(
		&identity.AgentID, &identity.UserID, &identity.Name, &identity.BornAt, &identity.LastSeen,
		&identity.SessionCount, &identity.Traits, &identity.Skills, &identity.Preferences,
		&identity.Summary, &identity.Personality,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get identity: %w", err)
	}

	return identity, nil
}

func (db *DB) UpdateIdentity(ctx context.Context, identity *Identity) error {
	identity.LastSeen = time.Now()

	query := `INSERT OR REPLACE INTO identities 
		(agent_id, user_id, name, born_at, last_seen, session_count, traits, skills, preferences, summary, personality)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.ExecContext(ctx, query,
		identity.AgentID, identity.UserID, identity.Name, identity.BornAt, identity.LastSeen,
		identity.SessionCount, identity.Traits, identity.Skills, identity.Preferences,
		identity.Summary, identity.Personality,
	)

	if err != nil {
		return fmt.Errorf("failed to update identity: %w", err)
	}

	return nil
}

func (db *DB) GetUserProfile(ctx context.Context, userID string) (*UserProfile, error) {
	profile := &UserProfile{}
	query := `SELECT user_id, name, nickname, language, timezone, city, country, occupation, company, 
		born_at, last_updated, preferences, "values", health_notes, routine, relationships, goals, summary 
		FROM user_profiles WHERE user_id = ?`

	err := db.QueryRowContext(ctx, query, userID).Scan(
		&profile.UserID, &profile.Name, &profile.Nickname, &profile.Language, &profile.Timezone,
		&profile.City, &profile.Country, &profile.Occupation, &profile.Company, &profile.BornAt,
		&profile.LastUpdated, &profile.Preferences, &profile.Values, &profile.HealthNotes,
		&profile.Routine, &profile.Relationships, &profile.Goals, &profile.Summary,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	return profile, nil
}

func (db *DB) UpdateUserProfile(ctx context.Context, profile *UserProfile) error {
	profile.LastUpdated = time.Now()

	query := `INSERT OR REPLACE INTO user_profiles 
		(user_id, name, nickname, language, timezone, city, country, occupation, company, born_at,
		 last_updated, preferences, "values", health_notes, routine, relationships, goals, summary)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.ExecContext(ctx, query,
		profile.UserID, profile.Name, profile.Nickname, profile.Language, profile.Timezone,
		profile.City, profile.Country, profile.Occupation, profile.Company, profile.BornAt,
		profile.LastUpdated, profile.Preferences, profile.Values, profile.HealthNotes,
		profile.Routine, profile.Relationships, profile.Goals, profile.Summary,
	)

	if err != nil {
		return fmt.Errorf("failed to update user profile: %w", err)
	}

	return nil
}

func (db *DB) CreateCoreMemory(ctx context.Context, memory *CoreMemory) error {
	if memory.CreatedAt.IsZero() {
		memory.CreatedAt = time.Now()
	}

	query := `INSERT INTO core_memories 
		(agent_id, user_id, title, content, topic_key, importance, source, emotion, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := db.ExecContext(ctx, query,
		memory.AgentID, memory.UserID, memory.Title, memory.Content, memory.TopicKey,
		memory.Importance, memory.Source, memory.Emotion, memory.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create core memory: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	memory.ID = id

	return nil
}

func (db *DB) UpdateCoreMemory(ctx context.Context, id int64, content, title string) error {
	_, err := db.ExecContext(ctx,
		`UPDATE core_memories SET content = ?, title = ? WHERE id = ?`,
		content, title, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update core memory: %w", err)
	}
	return nil
}

func (db *DB) DeleteCoreMemory(ctx context.Context, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM core_memories WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete core memory: %w", err)
	}
	return nil
}

func (db *DB) GetCoreMemoryByID(ctx context.Context, id int64) (*CoreMemory, error) {
	query := `SELECT id, agent_id, user_id, title, content, topic_key, importance, source, emotion, created_at
		FROM core_memories WHERE id = ?`

	memory := &CoreMemory{}
	err := db.QueryRowContext(ctx, query, id).Scan(
		&memory.ID, &memory.AgentID, &memory.UserID, &memory.Title, &memory.Content,
		&memory.TopicKey, &memory.Importance, &memory.Source, &memory.Emotion, &memory.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get core memory: %w", err)
	}
	return memory, nil
}

func (db *DB) GetCoreMemories(ctx context.Context, agentID, userID string, limit int) ([]*CoreMemory, error) {
	query := `SELECT id, agent_id, user_id, title, content, topic_key, importance, source, emotion, created_at 
		FROM core_memories 
		WHERE agent_id = ? AND user_id = ? 
		ORDER BY importance DESC, created_at DESC 
		LIMIT ?`

	rows, err := db.QueryContext(ctx, query, agentID, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get core memories: %w", err)
	}
	defer rows.Close()

	var memories []*CoreMemory
	for rows.Next() {
		memory := &CoreMemory{}
		err := rows.Scan(&memory.ID, &memory.AgentID, &memory.UserID, &memory.Title, &memory.Content,
			&memory.TopicKey, &memory.Importance, &memory.Source, &memory.Emotion, &memory.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan core memory: %w", err)
		}
		memories = append(memories, memory)
	}

	return memories, nil
}
