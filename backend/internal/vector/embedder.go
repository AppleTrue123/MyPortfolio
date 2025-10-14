package vector

import (
	"crypto/sha256"
)

const DefaultDim = 128

// EmbedderStub generates deterministic pseudo-embeddings for text.
// This is a placeholder until a real embedding service is wired.
type EmbedderStub struct{}

func NewEmbedderStub() *EmbedderStub { return &EmbedderStub{} }

func (e *EmbedderStub) Embed(text string) []float32 {
	h := sha256.Sum256([]byte(text))
	vec := make([]float32, DefaultDim)
	for i := 0; i < DefaultDim; i++ {
		b := h[i%len(h)]
		vec[i] = (float32(int(b)) - 128.0) / 128.0
	}
	return vec
}

