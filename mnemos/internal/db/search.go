package db

import (
	"context"
	"fmt"
)

type SearchMode string

const (
	SearchModeFTS     SearchMode = "fts"
	SearchModeVector  SearchMode = "vector"
	SearchModeHybrid  SearchMode = "hybrid"
)

type SearchOptions struct {
	Query       string
	Mode        SearchMode
	AgentID     string
	UserID      string
	Layer       string
	PrivacyTier PrivacyTier
	Limit       int
	Alpha       float64
}

type SearchResult struct {
	Results []interface{} `json:"results"`
	Score   float64       `json:"score"`
	Layer   string        `json:"layer"`
}

func (db *DB) Search(ctx context.Context, opts SearchOptions) (*SearchResult, error) {
	if opts.Query == "" {
		return nil, fmt.Errorf("query cannot be empty")
	}

	if opts.Limit <= 0 {
		opts.Limit = 10
	}

	if opts.Alpha < 0 {
		opts.Alpha = 0.4
	}
	if opts.Alpha > 1 {
		opts.Alpha = 1
	}

	switch opts.Layer {
	case "hot":
		return db.searchHot(ctx, opts)
	case "warm":
		return db.searchWarm(ctx, opts)
	case "cold":
		return db.searchCold(ctx, opts)
	case "shared":
		return db.searchShared(ctx, opts)
	default:
		return nil, fmt.Errorf("invalid layer: %s (must be hot, warm, cold, or shared)", opts.Layer)
	}
}

func (db *DB) searchHot(ctx context.Context, opts SearchOptions) (*SearchResult, error) {
	query := `SELECT id, session_id, agent_id, user_id, project, title, type, content, topic_key, importance, emotion, privacy_tier, language, created_at, expires_at 
		FROM episodes 
		WHERE episodes_fts MATCH ? 
		ORDER BY bm25(episodes_fts) DESC, importance DESC
		LIMIT ?`

	rows, err := db.QueryContext(ctx, query, opts.Query, opts.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search hot layer: %w", err)
	}
	defer rows.Close()

	var results []interface{}
	for rows.Next() {
		var ep Episode
		err := rows.Scan(&ep.ID, &ep.SessionID, &ep.AgentID, &ep.UserID, &ep.Project, &ep.Title, &ep.Type, &ep.Content, &ep.TopicKey, &ep.Importance, &ep.Emotion, &ep.PrivacyTier, &ep.Language, &ep.CreatedAt, &ep.ExpiresAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan episode: %w", err)
		}
		results = append(results, ep)
	}

	return &SearchResult{
		Results: results,
		Score:   1.0,
		Layer:   "hot",
	}, nil
}

func (db *DB) searchWarm(ctx context.Context, opts SearchOptions) (*SearchResult, error) {
	query := `SELECT id, agent_id, user_id, project, title, type, content, topic_key, importance, revision, source_count, source_ids, confidence, tags, privacy_tier, created_at, updated_at 
		FROM facts 
		WHERE facts_fts MATCH ? 
		ORDER BY bm25(facts_fts) DESC, importance DESC, updated_at DESC
		LIMIT ?`

	rows, err := db.QueryContext(ctx, query, opts.Query, opts.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search warm layer: %w", err)
	}
	defer rows.Close()

	var results []interface{}
	for rows.Next() {
		var fact Fact
		err := rows.Scan(&fact.ID, &fact.AgentID, &fact.UserID, &fact.Project, &fact.Title, &fact.Type, &fact.Content, &fact.TopicKey, &fact.Importance, &fact.Revision, &fact.SourceCount, &fact.SourceIDs, &fact.Confidence, &fact.Tags, &fact.PrivacyTier, &fact.CreatedAt, &fact.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan fact: %w", err)
		}
		results = append(results, fact)
	}

	return &SearchResult{
		Results: results,
		Score:   1.0,
		Layer:   "warm",
	}, nil
}

func (db *DB) searchCold(ctx context.Context, opts SearchOptions) (*SearchResult, error) {
	query := `SELECT id, agent_id, user_id, title, content, topic_key, importance, source, emotion, created_at
		FROM core_memories 
		WHERE core_fts MATCH ? 
		ORDER BY bm25(core_fts) DESC, importance DESC
		LIMIT ?`

	rows, err := db.QueryContext(ctx, query, opts.Query, opts.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search cold layer: %w", err)
	}
	defer rows.Close()

	var results []interface{}
	for rows.Next() {
		var cm CoreMemory
		err := rows.Scan(&cm.ID, &cm.AgentID, &cm.UserID, &cm.Title, &cm.Content, &cm.TopicKey, &cm.Importance, &cm.Source, &cm.Emotion, &cm.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan core memory: %w", err)
		}
		results = append(results, cm)
	}

	return &SearchResult{
		Results: results,
		Score:   1.0,
		Layer:   "cold",
	}, nil
}

func (db *DB) searchShared(ctx context.Context, opts SearchOptions) (*SearchResult, error) {
	query := `SELECT id, agent_id, user_id, project, title, type, content, topic_key, visibility, created_at
		FROM shared_facts 
		WHERE shared_fts MATCH ? 
		ORDER BY bm25(shared_fts) DESC, created_at DESC
		LIMIT ?`

	rows, err := db.QueryContext(ctx, query, opts.Query, opts.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search shared layer: %w", err)
	}
	defer rows.Close()

	var results []interface{}
	for rows.Next() {
		var sf SharedFact
		err := rows.Scan(&sf.ID, &sf.AgentID, &sf.UserID, &sf.Project, &sf.Title, &sf.Type, &sf.Content, &sf.TopicKey, &sf.Visibility, &sf.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan shared fact: %w", err)
		}
		results = append(results, sf)
	}

	return &SearchResult{
		Results: results,
		Score:   1.0,
		Layer:   "shared",
	}, nil
}
