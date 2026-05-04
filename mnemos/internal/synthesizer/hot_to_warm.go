package synthesizer

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/dhsustainer/gnostor/mnemos/internal/config"
	"github.com/dhsustainer/gnostor/mnemos/internal/db"
)

// HotToWarmResult holds the outcome of one batch promotion run.
type HotToWarmResult struct {
	EpisodesScanned int
	FactsCreated    int
	FactsUpdated    int
}

// promoteHotToWarm reads recent episodes, groups them by (agentID, userID, topicKey),
// and consolidates groups that exceed the threshold into warm facts.
func promoteHotToWarm(ctx context.Context, database *db.DB, cfg *config.SynthesisConfig) (HotToWarmResult, error) {
	episodes, err := database.ListEpisodes(ctx, db.ListEpisodesOptions{
		Limit: cfg.BatchSize * 10,
	})
	if err != nil {
		return HotToWarmResult{}, fmt.Errorf("failed to list episodes: %w", err)
	}

	type groupKey struct {
		agentID  string
		userID   string
		topicKey string
	}

	grouped := make(map[groupKey][]*db.Episode)
	for _, ep := range episodes {
		if ep.TopicKey == "" {
			continue
		}
		k := groupKey{ep.AgentID, ep.UserID, ep.TopicKey}
		grouped[k] = append(grouped[k], ep)
	}

	result := HotToWarmResult{EpisodesScanned: len(episodes)}

	for key, group := range grouped {
		if len(group) < cfg.HotToWarmThreshold {
			continue
		}

		// Sort by score descending; pick highest-scored episode as representative.
		sort.Slice(group, func(i, j int) bool {
			return episodeScore(group[i]) > episodeScore(group[j])
		})
		representative := group[0]

		// Merge content from top episodes into a combined summary.
		var parts []string
		maxParts := 3
		if len(group) < maxParts {
			maxParts = len(group)
		}
		for i := 0; i < maxParts; i++ {
			parts = append(parts, group[i].Content)
		}
		merged := strings.Join(parts, "\n---\n")

		fact := &db.Fact{
			AgentID:     key.agentID,
			UserID:      key.userID,
			Project:     representative.Project,
			Title:       representative.Title,
			Type:        db.FactType(representative.Type),
			Content:     merged,
			TopicKey:    key.topicKey,
			Importance:  representative.Importance,
			Confidence:  0.75,
			PrivacyTier: representative.PrivacyTier,
		}

		opts := db.UpsertFactOptions{
			AgentID:  key.agentID,
			UserID:   key.userID,
			Project:  representative.Project,
			TopicKey: key.topicKey,
		}

		isNew := fact.ID == 0
		if err := database.UpsertFact(ctx, opts, fact); err != nil {
			return result, fmt.Errorf("failed to upsert fact for topic %q: %w", key.topicKey, err)
		}
		if isNew {
			result.FactsCreated++
		} else {
			result.FactsUpdated++
		}
	}

	return result, nil
}
