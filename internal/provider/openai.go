package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"

	"github.com/nol166/clai/internal/config"
)

const (
	defaultOpenAIBase     = "https://api.openai.com/v1"
	defaultOllamaBase     = "http://localhost:11434/v1"
	defaultOpenRouterBase = "https://openrouter.ai/api/v1"
)

type openAIProvider struct {
	apiKey       string
	apiKeyHeader string
	model        string
	baseURL      string
	openRouter   bool
	// responses is true when baseURL is a full OpenAI Responses API
	// endpoint (…/responses) rather than a chat/completions base.
	responses bool
}

func newOpenAI(cfg *config.Config) *openAIProvider {
	base := cfg.BaseURL
	openRouter := cfg.Provider == "openrouter"
	if base == "" {
		switch cfg.Provider {
		case "ollama":
			base = defaultOllamaBase
		case "openrouter":
			base = defaultOpenRouterBase
		default:
			base = defaultOpenAIBase
		}
	}
	base = strings.TrimRight(base, "/")
	return &openAIProvider{
		apiKey:       cfg.APIKey,
		apiKeyHeader: cfg.APIKeyHeader,
		model:        cfg.Model,
		baseURL:      base,
		openRouter:   openRouter,
		responses:    strings.HasSuffix(base, "/responses"),
	}
}

func (p *openAIProvider) Stream(ctx context.Context, system, query string, w io.Writer) error {
	endpoint := p.baseURL + "/chat/completions"
	var body []byte
	if p.responses {
		endpoint = p.baseURL
		// store: false keeps requests stateless, like chat/completions,
		// instead of retaining them server-side by default.
		body, _ = json.Marshal(map[string]any{
			"model":        p.model,
			"stream":       true,
			"store":        false,
			"instructions": system,
			"input":        query,
		})
	} else {
		body, _ = json.Marshal(map[string]any{
			"model":  p.model,
			"stream": true,
			"messages": []map[string]string{
				{"role": "system", "content": system},
				{"role": "user", "content": query},
			},
		})
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	p.setAuth(req)
	if p.openRouter {
		req.Header.Set("X-Title", "clai")
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%s %d: %s", p.baseURL, resp.StatusCode, b)
	}

	type chunk struct {
		Choices []struct {
			Delta struct {
				Content string `json:"content"`
			} `json:"delta"`
		} `json:"choices"`
	}

	scanner := bufio.NewScanner(resp.Body)
	// default 64K line cap is too small for large SSE chunks
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		data := line[6:]
		if data == "[DONE]" {
			break
		}
		if p.responses {
			if err := writeResponsesEvent(w, data); err != nil {
				return err
			}
			continue
		}
		var c chunk
		if err := json.Unmarshal([]byte(data), &c); err != nil {
			continue
		}
		if len(c.Choices) > 0 {
			fmt.Fprint(w, c.Choices[0].Delta.Content)
		}
	}
	return scanner.Err()
}

// writeResponsesEvent writes text deltas from one Responses API SSE data
// payload and returns an error for failure events.
func writeResponsesEvent(w io.Writer, data string) error {
	var ev struct {
		Type     string `json:"type"`
		Delta    string `json:"delta"`
		Message  string `json:"message"`
		Response struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		} `json:"response"`
	}
	if err := json.Unmarshal([]byte(data), &ev); err != nil {
		return nil
	}
	switch ev.Type {
	case "response.output_text.delta":
		fmt.Fprint(w, ev.Delta)
	case "error":
		return fmt.Errorf("responses stream error: %s", ev.Message)
	case "response.failed":
		return fmt.Errorf("responses request failed: %s", ev.Response.Error.Message)
	}
	return nil
}

// setAuth sends the key as Authorization: Bearer by default, or under a
// custom header name for gateways that use a different auth scheme.
func (p *openAIProvider) setAuth(req *http.Request) {
	if p.apiKey == "" {
		return
	}
	if p.apiKeyHeader != "" {
		req.Header.Set(p.apiKeyHeader, p.apiKey)
		return
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
}

func (p *openAIProvider) ListModels(ctx context.Context) ([]string, error) {
	base := p.baseURL
	if p.responses {
		base = strings.TrimSuffix(base, "/responses")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", nil)
	if err != nil {
		return nil, err
	}
	p.setAuth(req)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("%d: %s", resp.StatusCode, b)
	}

	var result struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	models := make([]string, 0, len(result.Data))
	for _, m := range result.Data {
		models = append(models, m.ID)
	}
	sort.Strings(models)
	return models, nil
}
