package embedding

import "context"

type Embedder interface {
	Model() string
	Provider() string
	Embed(
		ctx context.Context,
		texts []string,
	) ([][]float64, error)
}
