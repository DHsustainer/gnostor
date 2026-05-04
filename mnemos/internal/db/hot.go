package db

import (
	"context"
	"fmt"
	"time"
)

type EpisodeType string

const (
	EpisodeTypeBugfix       EpisodeType = "bugfix"
	EpisodeTypeDecision    EpisodeType = "decision"
	EpisodeTypeArchitecture EpisodeType = "architecture"
	EpisodeTypeDiscovery   EpisodeType = "discovery"
	EpisodeTypePattern     EpisodeType = "pattern"
	EpisodeTypeConfig     EpisodeType = "config"
	EpisodeTypePreference  EpisodeType = "preference"
	EpisodeTypePersonal   EpisodeType = "personal"
	EpisodeTypeContact    EpisodeType = "contact"
	EpisodeTypeHealth     EpisodeType = "health"
	EpisodeTypeFinance    EpisodeType = "finance"
	EpisodeTypeRoutine    EpisodeType = "routine"
	EpisodeTypeTravel     EpisodeType = "travel"
	EpisodeTypeRecipe     EpisodeType = "recipe"
	EpisodeTypeReminder   EpisodeType = "reminder"
	EpisodeTypeEmotion    EpisodeType = "emotion"
	EpisodeTypeGoal        EpisodeType = "goal"
	EpisodeTypeConversation EpisodeType = "conversation_summary"
	EpisodeTypeLearning    EpisodeType = "learning"
	EpisodeTypeIdentity    EpisodeType = "identity"
	EpisodeTypeEvent       EpisodeType = "event"
	EpisodeTypePurchase    EpisodeType = "purchase"
)

type PrivacyTier string

const (
	PrivacyTierPublic       PrivacyTier = "public"
	PrivacyTierConfidential PrivacyTier = "confidential"
	PrivacyTierVault        PrivacyTier = "vault"
)

type Episode struct {
	ID          int64
	SessionID   string
	AgentID     string
	UserID      string
	Project     string
	Title       string
	Type        EpisodeType
	Content     string
	TopicKey    string
	Importance  int
	Emotion     string
	PrivacyTier PrivacyTier
	Language    string
	CreatedAt   time.Time
	ExpiresAt   time.Time
	Tags        []string
}

type ListEpisodesOptions struct {
	AgentID    string
	UserID     string
	SessionID  string
	Project    string
	Type       EpisodeType
	TopicKey   string
	MinImportance int
	Limit      int
	Offset     int
	OrderBy   string
	Ascending bool
}

func (db *DB) CreateEpisode(ctx context.Context, ep *Episode) error {
	if ep.CreatedAt.IsZero() {
		ep.CreatedAt = time.Now()
	}
	if ep.ExpiresAt.IsZero() {
		ep.ExpiresAt = time.Now().AddDate(0, 0, 7)
	}

	query := `INSERT INTO episodes
		(session_id, agent_id, user_id, project, title, type, content, topic_key, importance, emotion, privacy_tier, language, created_at, expires_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	result, err := db.ExecContext(ctx, query,
		ep.SessionID, ep.AgentID, ep.UserID, ep.Project, ep.Title, ep.Type, ep.Content,
		ep.TopicKey, ep.Importance, ep.Emotion, ep.PrivacyTier, ep.Language, ep.CreatedAt, ep.ExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to create episode: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	ep.ID = id

	if len(ep.Tags) > 0 {
		for _, tag := range ep.Tags {
				if err := db.AddEpisodeTag(ctx, ep.ID, tag); err != nil {
					return err
				}
			}
	}

	return nil
}

func (db *DB) GetEpisode(ctx context.Context, id int64) (*Episode, error) {
	ep := &Episode{}
	query := `SELECT id, session_id, agent_id, user_id, project, title, type, content, topic_key,
	         importance, emotion, privacy_tier, language, created_at, expires_at
	         FROM episodes WHERE id = ?`

	row := db.QueryRowContext(ctx, query, id)
	err := row.Scan(
		&ep.ID, &ep.SessionID, &ep.AgentID, &ep.UserID, &ep.Project, &ep.Title, &ep.Type, &ep.Content,
		&ep.TopicKey, &ep.Importance, &ep.Emotion, &ep.PrivacyTier, &ep.Language, &ep.CreatedAt, &ep.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get episode: %w", err)
	}

	tags, err := db.GetEpisodeTags(ctx, ep.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get episode tags: %w", err)
	}
	ep.Tags = tags

	return ep, nil
}

func (db *DB) UpdateEpisode(ctx context.Context, ep *Episode) error {
	query := `UPDATE episodes SET 
		title = ?, type = ?, content = ?, topic_key = ?, importance = ?, emotion = ?, privacy_tier = ?, language = ?
		WHERE id = ?`

	_, err := db.ExecContext(ctx, query,
		ep.Title, ep.Type, ep.Content, ep.TopicKey, ep.Importance, ep.Emotion, ep.PrivacyTier, ep.Language, ep.ID)
	if err != nil {
		return fmt.Errorf("failed to update episode: %w", err)
	}

	return nil
}

func (db *DB) DeleteEpisode(ctx context.Context, id int64) error {
	_, err := db.ExecContext(ctx, "DELETE FROM episodes WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete episode: %w", err)
	}
	return nil
}

func (db *DB) ListEpisodes(ctx context.Context, opts ListEpisodesOptions) ([]*Episode, error) {
	query := "SELECT id, session_id, agent_id, user_id, project, title, type, content, topic_key, importance, emotion, privacy_tier, language, created_at, expires_at FROM episodes WHERE 1=1"
	args := []interface{}{}

	if opts.AgentID != "" {
		query += " AND agent_id = ?"
		args = append(args, opts.AgentID)
	}
	if opts.UserID != "" {
		query += " AND user_id = ?"
		args = append(args, opts.UserID)
	}
	if opts.SessionID != "" {
		query += " AND session_id = ?"
		args = append(args, opts.SessionID)
	}
	if opts.Project != "" {
		query += " AND project = ?"
		args = append(args, opts.Project)
	}
	if opts.Type != "" {
		query += " AND type = ?"
		args = append(args, opts.Type)
	}
	if opts.TopicKey != "" {
		query += " AND topic_key = ?"
		args = append(args, opts.TopicKey)
	}
	if opts.MinImportance > 0 {
		query += " AND importance >= ?"
		args = append(args, opts.MinImportance)
	}

	orderDir := "DESC"
	if opts.Ascending {
		orderDir = "ASC"
	}

	switch opts.OrderBy {
	case "importance":
		query += fmt.Sprintf(" ORDER BY importance %s", orderDir)
	case "created_at":
		query += fmt.Sprintf(" ORDER BY created_at %s", orderDir)
	default:
		query += fmt.Sprintf(" ORDER BY created_at %s", orderDir)
	}

	if opts.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, opts.Limit)
	}
	if opts.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, opts.Offset)
	}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list episodes: %w", err)
	}
	defer rows.Close()

	var episodes []*Episode
	for rows.Next() {
		ep := &Episode{}
		err := rows.Scan(&ep.ID, &ep.SessionID, &ep.AgentID, &ep.UserID, &ep.Project,
			&ep.Title, &ep.Type, &ep.Content, &ep.TopicKey, &ep.Importance, &ep.Emotion,
			&ep.PrivacyTier, &ep.Language, &ep.CreatedAt, &ep.ExpiresAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan episode: %w", err)
		}
		episodes = append(episodes, ep)
	}

	return episodes, nil
}

func (db *DB) GetEpisodesBySession(ctx context.Context, sessionID string) ([]*Episode, error) {
	return db.ListEpisodes(ctx, ListEpisodesOptions{
		SessionID: sessionID,
		OrderBy:   "created_at",
		Ascending: true,
	})
}

func (db *DB) GetExpiredEpisodes(ctx context.Context) ([]*Episode, error) {
	query := `SELECT id, session_id, agent_id, user_id, project, title, type, content, topic_key, 
	         importance, emotion, privacy_tier, language, created_at, expires_at
	         FROM episodes WHERE expires_at < ?`

	rows, err := db.QueryContext(ctx, query, time.Now())
	if err != nil {
		return nil, fmt.Errorf("failed to get expired episodes: %w", err)
	}
	defer rows.Close()

	var episodes []*Episode
	for rows.Next() {
		ep := &Episode{}
		err := rows.Scan(&ep.ID, &ep.SessionID, &ep.AgentID, &ep.UserID, &ep.Project,
			&ep.Title, &ep.Type, &ep.Content, &ep.TopicKey, &ep.Importance, &ep.Emotion,
			&ep.PrivacyTier, &ep.Language, &ep.CreatedAt, &ep.ExpiresAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan episode: %w", err)
		}
		episodes = append(episodes, ep)
	}

	return episodes, nil
}

func (db *DB) PruneExpiredEpisodes(ctx context.Context) (int64, error) {
	result, err := db.ExecContext(ctx, "DELETE FROM episodes WHERE expires_at < ?", time.Now())
	if err != nil {
		return 0, fmt.Errorf("failed to prune expired episodes: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}
	return count, nil
}

func (db *DB) AddEpisodeTag(ctx context.Context, episodeID int64, tag string) error {
	_, err := db.ExecContext(ctx, "INSERT OR IGNORE INTO episode_tags (episode_id, tag) VALUES (?, ?)", episodeID, tag)
	if err != nil {
		return fmt.Errorf("failed to add episode tag: %w", err)
	}
	return nil
}

func (db *DB) RemoveEpisodeTag(ctx context.Context, episodeID int64, tag string) error {
	_, err := db.ExecContext(ctx, "DELETE FROM episode_tags WHERE episode_id = ? AND tag = ?", episodeID, tag)
	if err != nil {
		return fmt.Errorf("failed to remove episode tag: %w", err)
	}
	return nil
}

func (db *DB) GetEpisodeTags(ctx context.Context, episodeID int64) ([]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT tag FROM episode_tags WHERE episode_id = ?", episodeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get episode tags: %w", err)
	}
	defer rows.Close()

	var tags []string
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, fmt.Errorf("failed to scan tag: %w", err)
		}
		tags = append(tags, tag)
	}

	return tags, nil
}
