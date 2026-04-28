package db

import (
	"context"
	"fmt"
	"time"
)

type SharedFact struct {
	ID         int64
	AgentID    string
	UserID     string
	Project    string
	Title      string
	Type       string
	Content    string
	TopicKey   string
	Visibility string
	CreatedAt  time.Time
}

func (db *DB) CreateSharedFact(ctx context.Context, fact *SharedFact) error {
	fact.CreatedAt = time.Now()

	query := `INSERT INTO shared_facts 
		(agent_id, user_id, project, title, type, content, topic_key, visibility, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := db.ExecContext(ctx, query,
		fact.AgentID, fact.UserID, fact.Project, fact.Title, fact.Type, fact.Content, fact.TopicKey,
		fact.Visibility, fact.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert shared fact: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	fact.ID = id

	return nil
}

func (db *DB) GetSharedFacts(ctx context.Context, project string, limit int) ([]*SharedFact, error) {
	query := `SELECT id, agent_id, user_id, project, title, type, content, topic_key, visibility, created_at
		FROM shared_facts 
		WHERE project = ? AND visibility = 'public'
		ORDER BY created_at DESC 
		LIMIT ?`

	rows, err := db.QueryContext(ctx, query, project, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get shared facts: %w", err)
	}
	defer rows.Close()

	var facts []*SharedFact
	for rows.Next() {
		fact := &SharedFact{}
		err := rows.Scan(&fact.ID, &fact.AgentID, &fact.UserID, &fact.Project, &fact.Title, &fact.Type,
			&fact.Content, &fact.TopicKey, &fact.Visibility, &fact.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan shared fact: %w", err)
		}
		facts = append(facts, fact)
	}

	return facts, nil
}
