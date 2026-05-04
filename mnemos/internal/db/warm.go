package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type FactType string

const (
	FactTypeBugfix       FactType = "bugfix"
	FactTypeDecision     FactType = "decision"
	FactTypeArchitecture FactType = "architecture"
	FactTypeDiscovery    FactType = "discovery"
	FactTypePattern      FactType = "pattern"
	FactTypeConfig       FactType = "config"
	FactTypePreference   FactType = "preference"
	FactTypePersonal     FactType = "personal"
	FactTypeContact      FactType = "contact"
	FactTypeHealth       FactType = "health"
	FactTypeFinance      FactType = "finance"
	FactTypeRoutine      FactType = "routine"
	FactTypeTravel       FactType = "travel"
	FactTypeRecipe       FactType = "recipe"
	FactTypeReminder     FactType = "reminder"
	FactTypeEmotion      FactType = "emotion"
	FactTypeGoal         FactType = "goal"
	FactTypeConversation FactType = "conversation_summary"
	FactTypeLearning     FactType = "learning"
	FactTypeIdentity     FactType = "identity"
	FactTypeEvent        FactType = "event"
	FactTypePurchase     FactType = "purchase"
)

type Fact struct {
	ID           int64
	AgentID      string
	UserID       string
	Project      string
	Title        string
	Type         FactType
	Content      string
	TopicKey     string
	Importance   int
	Revision     int
	SourceCount  int
	SourceIDs    string
	Confidence   float64
	Tags         string
	PrivacyTier  PrivacyTier
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type UpsertFactOptions struct {
	AgentID  string
	UserID   string
	Project  string
	TopicKey string
}

func (db *DB) UpsertFact(ctx context.Context, opts UpsertFactOptions, fact *Fact) error {
	now := time.Now()

	query := `SELECT id, importance, revision, source_count, source_ids, confidence, tags, created_at 
		FROM facts 
		WHERE agent_id = ? AND user_id = ? AND topic_key = ?`

	var existingFact Fact
	err := db.QueryRowContext(ctx, query, opts.AgentID, opts.UserID, opts.TopicKey).Scan(
		&existingFact.ID, &existingFact.Importance, &existingFact.Revision,
		&existingFact.SourceCount, &existingFact.SourceIDs, &existingFact.Confidence,
		&existingFact.Tags, &existingFact.CreatedAt,
	)
	
	if err == sql.ErrNoRows {
		fact.Revision = 1
		fact.SourceCount = 1
		fact.SourceIDs = ""
		fact.CreatedAt = now
		fact.UpdatedAt = now

		insertQuery := `INSERT INTO facts 
			(agent_id, user_id, project, title, type, content, topic_key, importance, revision, source_count, source_ids, confidence, tags, privacy_tier, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

		result, err := db.ExecContext(ctx, insertQuery,
			fact.AgentID, fact.UserID, fact.Project, fact.Title, fact.Type, fact.Content, fact.TopicKey,
			fact.Importance, fact.Revision, fact.SourceCount, fact.SourceIDs, fact.Confidence,
			fact.Tags, fact.PrivacyTier, fact.CreatedAt, fact.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("failed to insert fact: %w", err)
		}

		id, err := result.LastInsertId()
		if err != nil {
			return fmt.Errorf("failed to get last insert id: %w", err)
		}
		fact.ID = id
		return nil
	}

	if err != nil {
		return fmt.Errorf("failed to query existing fact: %w", err)
	}

	existingFact.Revision++
	existingFact.SourceCount++
	existingFact.UpdatedAt = now

	updateQuery := `UPDATE facts 
		SET title = ?, type = ?, content = ?, importance = ?, revision = ?, source_count = ?, 
		    source_ids = ?, confidence = ?, tags = ?, updated_at = ?
		WHERE id = ?`

	_, err = db.ExecContext(ctx, updateQuery,
		fact.Title, fact.Type, fact.Content, fact.Importance, existingFact.Revision, existingFact.SourceCount,
		existingFact.SourceIDs, fact.Confidence, fact.Tags, existingFact.UpdatedAt, existingFact.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update fact: %w", err)
	}

	fact.ID = existingFact.ID
	fact.Revision = existingFact.Revision
	fact.UpdatedAt = existingFact.UpdatedAt

	return nil
}

func (db *DB) GetFact(ctx context.Context, id int64) (*Fact, error) {
	fact := &Fact{}
	query := `SELECT id, agent_id, user_id, project, title, type, content, topic_key, importance, revision, 
	         source_count, source_ids, confidence, tags, privacy_tier, created_at, updated_at 
		FROM facts WHERE id = ?`

	err := db.QueryRowContext(ctx, query, id).Scan(
		&fact.ID, &fact.AgentID, &fact.UserID, &fact.Project,
		&fact.Title, &fact.Type, &fact.Content, &fact.TopicKey, &fact.Importance, &fact.Revision,
		&fact.SourceCount, &fact.SourceIDs, &fact.Confidence, &fact.Tags, &fact.PrivacyTier,
		&fact.CreatedAt, &fact.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get fact: %w", err)
	}

	return fact, nil
}

func (db *DB) UpdateFact(ctx context.Context, id int64, content, title string) error {
	_, err := db.ExecContext(ctx,
		`UPDATE facts SET content = ?, title = ?, updated_at = datetime('now') WHERE id = ?`,
		content, title, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update fact: %w", err)
	}
	return nil
}

func (db *DB) DeleteFact(ctx context.Context, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM facts WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete fact: %w", err)
	}
	return nil
}

func (db *DB) GetAllFacts(ctx context.Context, agentID, userID string, limit int) ([]*Fact, error) {
	query := `SELECT id, agent_id, user_id, project, title, type, content, topic_key, importance, revision,
		source_count, source_ids, confidence, tags, privacy_tier, created_at, updated_at
		FROM facts
		WHERE agent_id = ? AND user_id = ?
		ORDER BY importance DESC, updated_at DESC
		LIMIT ?`

	rows, err := db.QueryContext(ctx, query, agentID, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get all facts: %w", err)
	}
	defer rows.Close()

	var facts []*Fact
	for rows.Next() {
		fact := &Fact{}
		err := rows.Scan(&fact.ID, &fact.AgentID, &fact.UserID, &fact.Project,
			&fact.Title, &fact.Type, &fact.Content, &fact.TopicKey, &fact.Importance, &fact.Revision,
			&fact.SourceCount, &fact.SourceIDs, &fact.Confidence, &fact.Tags, &fact.PrivacyTier,
			&fact.CreatedAt, &fact.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan fact row: %w", err)
		}
		facts = append(facts, fact)
	}
	return facts, nil
}

func (db *DB) GetFactsByTopic(ctx context.Context, agentID, userID, topicKey string) ([]*Fact, error) {
	query := `SELECT id, agent_id, user_id, project, title, type, content, topic_key, importance, revision,
		source_count, source_ids, confidence, tags, privacy_tier, created_at, updated_at
		FROM facts
		WHERE agent_id = ? AND user_id = ? AND topic_key = ?
		ORDER BY importance DESC, updated_at DESC`

	rows, err := db.QueryContext(ctx, query, agentID, userID, topicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get facts by topic: %w", err)
	}
	defer rows.Close()

	var facts []*Fact
	for rows.Next() {
		fact := &Fact{}
		err := rows.Scan(&fact.ID, &fact.AgentID, &fact.UserID, &fact.Project,
			&fact.Title, &fact.Type, &fact.Content, &fact.TopicKey, &fact.Importance, &fact.Revision,
			&fact.SourceCount, &fact.SourceIDs, &fact.Confidence, &fact.Tags, &fact.PrivacyTier,
			&fact.CreatedAt, &fact.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan fact row: %w", err)
		}
		facts = append(facts, fact)
	}
	return facts, nil
}

func (db *DB) ListAllFacts(ctx context.Context, limit int) ([]*Fact, error) {
	query := `SELECT id, agent_id, user_id, project, title, type, content, topic_key, importance, revision,
		source_count, source_ids, confidence, tags, privacy_tier, created_at, updated_at
		FROM facts
		ORDER BY importance DESC, revision DESC, updated_at DESC
		LIMIT ?`

	rows, err := db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to list all facts: %w", err)
	}
	defer rows.Close()

	var facts []*Fact
	for rows.Next() {
		fact := &Fact{}
		err := rows.Scan(&fact.ID, &fact.AgentID, &fact.UserID, &fact.Project,
			&fact.Title, &fact.Type, &fact.Content, &fact.TopicKey, &fact.Importance, &fact.Revision,
			&fact.SourceCount, &fact.SourceIDs, &fact.Confidence, &fact.Tags, &fact.PrivacyTier,
			&fact.CreatedAt, &fact.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan fact row: %w", err)
		}
		facts = append(facts, fact)
	}
	return facts, nil
}

func (db *DB) SearchFacts(ctx context.Context, query string, limit int) ([]*Fact, error) {
	sqlQuery := `SELECT id, agent_id, user_id, project, title, type, content, topic_key, importance, revision, 
		source_count, source_ids, confidence, tags, privacy_tier, created_at, updated_at 
		FROM facts 
		WHERE facts_fts MATCH ? 
		ORDER BY importance DESC, updated_at DESC 
		LIMIT ?`

	rows, err := db.QueryContext(ctx, sqlQuery, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search facts: %w", err)
	}
	defer rows.Close()

	var facts []*Fact
	for rows.Next() {
		fact := &Fact{}
		err := rows.Scan(&fact.ID, &fact.AgentID, &fact.UserID, &fact.Project,
			&fact.Title, &fact.Type, &fact.Content, &fact.TopicKey, &fact.Importance, &fact.Revision,
			&fact.SourceCount, &fact.SourceIDs, &fact.Confidence, &fact.Tags, &fact.PrivacyTier,
			&fact.CreatedAt, &fact.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan fact row: %w", err)
		}
		facts = append(facts, fact)
	}

	return facts, nil
}
