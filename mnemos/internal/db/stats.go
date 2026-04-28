package db

import (
	"context"
	"encoding/json"
	"fmt"
)

type MemoryStats struct {
	HotLayer struct {
		TotalEpisodes   int64 `json:"total_episodes"`
		ExpiredEpisodes int64 `json:"expired_episodes"`
		ByType          map[string]int64 `json:"by_type"`
	} `json:"hot_layer"`
	WarmLayer struct {
		TotalFacts int64 `json:"total_facts"`
		ByType     map[string]int64 `json:"by_type"`
	} `json:"warm_layer"`
	ColdLayer struct {
		TotalCoreMemories int64 `json:"total_core_memories"`
		HasIdentity       bool  `json:"has_identity"`
		HasProfile        bool  `json:"has_profile"`
	} `json:"cold_layer"`
	SharedLayer struct {
		TotalSharedFacts int64 `json:"total_shared_facts"`
	} `json:"shared_layer"`
}

func (db *DB) GetStats(ctx context.Context, agentID, userID string) (*MemoryStats, error) {
	stats := &MemoryStats{}
	stats.HotLayer.ByType = make(map[string]int64)
	stats.WarmLayer.ByType = make(map[string]int64)

	if agentID != "" && userID != "" {
		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM episodes WHERE agent_id = ? AND user_id = ?",
			agentID, userID).Scan(&stats.HotLayer.TotalEpisodes); err != nil {
			return nil, fmt.Errorf("failed to get hot layer stats: %w", err)
		}

		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM episodes WHERE agent_id = ? AND user_id = ? AND expires_at < datetime('now')",
			agentID, userID).Scan(&stats.HotLayer.ExpiredEpisodes); err != nil {
			return nil, fmt.Errorf("failed to get expired episodes count: %w", err)
		}

		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM facts WHERE agent_id = ? AND user_id = ?",
			agentID, userID).Scan(&stats.WarmLayer.TotalFacts); err != nil {
			return nil, fmt.Errorf("failed to get warm layer stats: %w", err)
		}

		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM core_memories WHERE agent_id = ? AND user_id = ?",
			agentID, userID).Scan(&stats.ColdLayer.TotalCoreMemories); err != nil {
			return nil, fmt.Errorf("failed to get cold layer stats: %w", err)
		}

		var identityCount int
		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM identities WHERE agent_id = ? AND user_id = ?",
			agentID, userID).Scan(&identityCount); err != nil {
			return nil, fmt.Errorf("failed to check identity: %w", err)
		}
		stats.ColdLayer.HasIdentity = identityCount > 0

		var profileCount int
		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM user_profiles WHERE user_id = ?",
			userID).Scan(&profileCount); err != nil {
			return nil, fmt.Errorf("failed to check profile: %w", err)
		}
		stats.ColdLayer.HasProfile = profileCount > 0

		rows, err := db.QueryContext(ctx,
			"SELECT type, COUNT(*) FROM episodes WHERE agent_id = ? AND user_id = ? GROUP BY type",
			agentID, userID)
		if err != nil {
			return nil, fmt.Errorf("failed to get episodes by type: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var typ string
			var count int64
			if err := rows.Scan(&typ, &count); err != nil {
				return nil, fmt.Errorf("failed to scan episode type: %w", err)
			}
			stats.HotLayer.ByType[typ] = count
		}

		rows, err = db.QueryContext(ctx,
			"SELECT type, COUNT(*) FROM facts WHERE agent_id = ? AND user_id = ? GROUP BY type",
			agentID, userID)
		if err != nil {
			return nil, fmt.Errorf("failed to get facts by type: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var typ string
			var count int64
			if err := rows.Scan(&typ, &count); err != nil {
				return nil, fmt.Errorf("failed to scan fact type: %w", err)
			}
			stats.WarmLayer.ByType[typ] = count
		}
	}

	if err := db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM shared_facts").Scan(&stats.SharedLayer.TotalSharedFacts); err != nil {
		return nil, fmt.Errorf("failed to get shared layer stats: %w", err)
	}

	return stats, nil
}

type MemoryExport struct {
	Episodes     []*Episode     `json:"episodes"`
	Facts        []*Fact        `json:"facts"`
	CoreMemories []*CoreMemory  `json:"core_memories"`
	SharedFacts  []*SharedFact  `json:"shared_facts"`
	Identity     *Identity      `json:"identity,omitempty"`
	UserProfile  *UserProfile   `json:"user_profile,omitempty"`
}

func (db *DB) Export(ctx context.Context, agentID, userID, layer string) (*MemoryExport, error) {
	export := &MemoryExport{}

	if layer == "all" || layer == "hot" {
		episodes, err := db.ListEpisodes(ctx, ListEpisodesOptions{
			AgentID: agentID,
			UserID:  userID,
			Limit:   10000,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to export episodes: %w", err)
		}
		export.Episodes = episodes
	}

	if layer == "all" || layer == "warm" {
		facts, err := db.SearchFacts(ctx, "", 10000)
		if err != nil {
			return nil, fmt.Errorf("failed to export facts: %w", err)
		}
		export.Facts = facts
	}

	if layer == "all" || layer == "cold" {
		if agentID != "" && userID != "" {
			memories, err := db.GetCoreMemories(ctx, agentID, userID, 10000)
			if err != nil {
				return nil, fmt.Errorf("failed to export core memories: %w", err)
			}
			export.CoreMemories = memories

			identity, err := db.GetIdentity(ctx, agentID, userID)
			if err != nil {
				return nil, fmt.Errorf("failed to export identity: %w", err)
			}
			export.Identity = identity

			profile, err := db.GetUserProfile(ctx, userID)
			if err != nil {
				return nil, fmt.Errorf("failed to export user profile: %w", err)
			}
			export.UserProfile = profile
		}
	}

	return export, nil
}

func (db *DB) Import(ctx context.Context, jsonData string, merge bool) (int, error) {
	var export MemoryExport
	if err := json.Unmarshal([]byte(jsonData), &export); err != nil {
		return 0, fmt.Errorf("failed to parse import data: %w", err)
	}

	count := 0

	for _, ep := range export.Episodes {
		if err := db.CreateEpisode(ctx, ep); err != nil {
			return count, fmt.Errorf("failed to import episode: %w", err)
		}
		count++
	}

	for _, fact := range export.Facts {
		opts := UpsertFactOptions{
			AgentID:  fact.AgentID,
			UserID:   fact.UserID,
			Project:  fact.Project,
			TopicKey: fact.TopicKey,
		}
		if err := db.UpsertFact(ctx, opts, fact); err != nil {
			return count, fmt.Errorf("failed to import fact: %w", err)
		}
		count++
	}

	for _, memory := range export.CoreMemories {
		if err := db.CreateCoreMemory(ctx, memory); err != nil {
			return count, fmt.Errorf("failed to import core memory: %w", err)
		}
		count++
	}

	for _, sf := range export.SharedFacts {
		if err := db.CreateSharedFact(ctx, sf); err != nil {
			return count, fmt.Errorf("failed to import shared fact: %w", err)
		}
		count++
	}

	if export.Identity != nil {
		if err := db.UpdateIdentity(ctx, export.Identity); err != nil {
			return count, fmt.Errorf("failed to import identity: %w", err)
		}
		count++
	}

	if export.UserProfile != nil {
		if err := db.UpdateUserProfile(ctx, export.UserProfile); err != nil {
			return count, fmt.Errorf("failed to import user profile: %w", err)
		}
		count++
	}

	return count, nil
}
