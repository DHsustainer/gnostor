package synthesizer

import (
	"context"
	"fmt"

	"github.com/dhsustainer/gnostor/mnemos/internal/config"
	"github.com/dhsustainer/gnostor/mnemos/internal/db"
)

// WarmToColdResult holds the outcome of one warm→cold promotion run.
type WarmToColdResult struct {
	FactsScanned      int
	CoreMemoriesAdded int
}

// promoteWarmToCold reads warm facts and promotes high-revision, high-importance
// facts into cold core memories.
func promoteWarmToCold(ctx context.Context, database *db.DB, cfg *config.SynthesisConfig, coldThreshold int) (WarmToColdResult, error) {
	facts, err := database.ListAllFacts(ctx, cfg.BatchSize*10)
	if err != nil {
		return WarmToColdResult{}, fmt.Errorf("failed to get facts: %w", err)
	}

	result := WarmToColdResult{FactsScanned: len(facts)}

	for _, fact := range facts {
		if fact.Revision < cfg.WarmToColdRevisions {
			continue
		}
		score := factScore(fact)
		if score < float64(coldThreshold) {
			continue
		}

		cm := &db.CoreMemory{
			AgentID:    fact.AgentID,
			UserID:     fact.UserID,
			Title:      fact.Title,
			Content:    fact.Content,
			TopicKey:   fact.TopicKey,
			Importance: fact.Importance,
			Source:     "synthesizer",
		}

		if err := database.CreateCoreMemory(ctx, cm); err != nil {
			return result, fmt.Errorf("failed to create core memory for fact %d: %w", fact.ID, err)
		}
		result.CoreMemoriesAdded++
	}

	return result, nil
}
