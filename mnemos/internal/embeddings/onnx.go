package embeddings

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

type ONNXEmbedder struct {
    modelPath  string
    dimensions int
    ready      bool
}

func NewONNXEmbedder(modelPath string) (*ONNXEmbedder, error) {
    if modelPath[:2] == "~/" {
        home, err := os.UserHomeDir()
        if err != nil {
            return nil, fmt.Errorf("failed to get home directory: %w", err)
        }
        modelPath = filepath.Join(home, modelPath[2:])
    }

    if _, err := os.Stat(modelPath); err != nil {
        return &ONNXEmbedder{
            modelPath:  modelPath,
            dimensions: 384,
            ready:      false,
        }, nil
    }

    return &ONNXEmbedder{
        modelPath:  modelPath,
        dimensions: 384,
        ready:      true,
    }, nil
}

func (e *ONNXEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	embeddings, err := e.EmbedBatch(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(embeddings) == 0 {
		return nil, fmt.Errorf("no embedding returned")
	}
	return embeddings[0], nil
}

func (e *ONNXEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if !e.ready {
		return nil, fmt.Errorf("ONNX model not loaded")
	}

	// Placeholder implementation - will use actual ONNX runtime in production
	embeddings := make([][]float32, len(texts))
	for i := range texts {
		embeddings[i] = make([]float32, e.dimensions)
	}
	return embeddings, nil
}

func (e *ONNXEmbedder) Dimensions() int {
	return e.dimensions
}

func (e *ONNXEmbedder) IsReady() bool {
	return e.ready
}

func (e *ONNXEmbedder) Name() string {
	return "onnx"
}

