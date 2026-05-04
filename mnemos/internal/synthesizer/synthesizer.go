package synthesizer

import (
	"context"
	"fmt"

	"github.com/dhsustainer/gnostor/mnemos/internal/config"
	"github.com/dhsustainer/gnostor/mnemos/internal/db"
)

// Result summarises what the full pipeline did in one run.
type Result struct {
	Hot  HotToWarmResult
	Warm WarmToColdResult
}

// Synthesize runs the full memory promotion pipeline:
//  1. Hot → Warm: groups episodes by topic and consolidates them into facts.
//  2. Warm → Cold: promotes high-revision facts into permanent core memories.
func Synthesize(ctx context.Context, database *db.DB, cfg *config.Config) (Result, error) {
	var result Result

	hotResult, err := promoteHotToWarm(ctx, database, &cfg.Synthesis)
	if err != nil {
		return result, fmt.Errorf("hot→warm: %w", err)
	}
	result.Hot = hotResult

	warmResult, err := promoteWarmToCold(ctx, database, &cfg.Synthesis, cfg.Layers.Cold.ImportanceThreshold)
	if err != nil {
		return result, fmt.Errorf("warm→cold: %w", err)
	}
	result.Warm = warmResult

	return result, nil
}
