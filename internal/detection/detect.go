package detection

import (
	"bytes"
	"context"

	"github.com/tanmancan/draw-together/internal/config"
)

type DetectionService[T interface{}] interface {
	NewService(ctx context.Context) DetectionService[T]
	SetBoardImageReader(reader *bytes.Buffer)
	GetBoardImageReader() (*bytes.Buffer, error)
	DetectImage() (T, error)
}

// NewDetectionService returns the configured provider. Defaults to Azure.
func NewDetectionService(ctx context.Context) DetectionService[string] {
	if config.AppConfig.DetectionConfig.Provider == "ollama" {
		return (&ollamaDetectionService{}).NewService(ctx)
	}

	return (&azurecvDetectionService{}).NewService(ctx)
}
