package detection

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/tanmancan/draw-together/internal/basiclogger"
	"github.com/tanmancan/draw-together/internal/config"
	"github.com/tanmancan/draw-together/internal/helpers"
)

const ollamaPrompt = "This is a hand drawn sketch from a drawing game. " +
	"Describe what is drawn in one short phrase. " +
	"Reply with the phrase only."

// Loading a model on first use can take a while.
const ollamaTimeout = 2 * time.Minute

var loggerOllama = basiclogger.BasicLogger{Namespace: "internal.detection.ollama"}

type ollamaGenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	// []byte is base64 encoded by encoding/json, which is what Ollama expects.
	Images [][]byte `json:"images"`
	Stream bool     `json:"stream"`
}

type ollamaGenerateResponse struct {
	Response string `json:"response"`
}

type ollamaDetectionService struct {
	ctx    context.Context
	client *http.Client
	reader *bytes.Buffer
}

func (s *ollamaDetectionService) NewService(ctx context.Context) DetectionService[string] {
	return &ollamaDetectionService{
		ctx:    ctx,
		client: &http.Client{Timeout: ollamaTimeout},
		reader: nil,
	}
}

func (s *ollamaDetectionService) SetBoardImageReader(reader *bytes.Buffer) {
	s.reader = reader
}

func (s *ollamaDetectionService) GetBoardImageReader() (*bytes.Buffer, error) {
	if s.reader == nil {
		return nil, errors.New("image reader is not set")
	}

	return s.reader, nil
}

func (s *ollamaDetectionService) DetectImage() (string, error) {
	reqID := helpers.GetReqIdFromContext(s.ctx)

	ir, err := s.GetBoardImageReader()
	if err != nil {
		loggerOllama.LogError(reqID, "error fetching image", "error", err)
		return "", err
	}

	body, err := json.Marshal(ollamaGenerateRequest{
		Model:  config.AppConfig.DetectionConfig.OllamaModel,
		Prompt: ollamaPrompt,
		Images: [][]byte{ir.Bytes()},
		Stream: false,
	})
	if err != nil {
		return "", err
	}

	url := strings.TrimRight(config.AppConfig.DetectionConfig.OllamaEndpoint, "/") + "/api/generate"
	req, err := http.NewRequestWithContext(s.ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := s.client.Do(req)
	if err != nil {
		loggerOllama.LogError(reqID, "error analyzing image", "error", err)
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
		err = fmt.Errorf("ollama returned %s: %s", res.Status, msg)
		loggerOllama.LogError(reqID, "error analyzing image", "error", err)
		return "", err
	}

	var out ollamaGenerateResponse
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		loggerOllama.LogError(reqID, "error decoding response", "error", err)
		return "", err
	}

	caption := strings.TrimSpace(out.Response)
	if caption == "" {
		return "", errors.New("ollama returned an empty response")
	}

	return caption, nil
}
