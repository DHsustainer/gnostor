package embeddings

import (
	"context"
)

type NoOpEmbedder struct {
    dimensions int
}

func NewNoOpEmbedder() *NoOpEmbedder {
    return &NoOpEmbedder{
        dimensions: 384,
    }
}

func (e *NoOpEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
    return make([]float32, e.dimensions), nil
}

func (e *NoOpEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
    embeddings := make([][]float32, len(texts))
    for i := range texts {
        embeddings[i] = make([]float32, e.dimensions)
    }
    return embeddings, nil
}

func (e *NoOpEmbedder) Dimensions() int {
    return e.dimensions
}

func (e *NoOpEmbedder) IsReady() bool {
    return true
}

func (e *NoOpEmbedder) Name() string {
    return "noop"
}
