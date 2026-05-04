package synthesizer

import (
	"math"
	"time"

	"github.com/dhsustainer/gnostor/mnemos/internal/db"
)

// episodeScore returns a 0–10 float representing how important an episode is
// for promotion to warm layer.
// Formula: importance × recencyFactor × clampedContentLength
func episodeScore(ep *db.Episode) float64 {
	recency := recencyFactor(ep.CreatedAt)
	length := math.Min(float64(len(ep.Content))/500.0, 2.0) // cap at 2×
	return float64(ep.Importance) * recency * (0.5 + length*0.5)
}

// factScore returns a 0–10 float for a warm fact to judge promotion to cold.
// High revision count + high importance → higher score.
func factScore(f *db.Fact) float64 {
	revision := math.Log1p(float64(f.Revision)) // log(1+n) to avoid explosive growth
	return float64(f.Importance) * revision
}

// recencyFactor returns 1.0 for episodes created today, decaying to 0.1 over 7 days.
func recencyFactor(t time.Time) float64 {
	age := time.Since(t).Hours() / 24.0 // days
	return math.Max(0.1, 1.0-age*0.13)
}
