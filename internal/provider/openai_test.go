package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nol166/clai/internal/config"
)

func TestOpenAIStream(t *testing.T) {
	var gotAuth, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hel\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\n")
		fmt.Fprint(w, ": comment line ignored\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "openai", APIKey: "sk-test", Model: "m", BaseURL: srv.URL})
	var buf bytes.Buffer
	if err := p.Stream(context.Background(), "sys", "query", &buf); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "hello" {
		t.Errorf("streamed %q, want hello", buf.String())
	}
	if gotAuth != "Bearer sk-test" {
		t.Errorf("auth header = %q", gotAuth)
	}
	if gotPath != "/chat/completions" {
		t.Errorf("path = %q", gotPath)
	}
}

func TestOpenAIStreamNoAuthHeaderWithoutKey(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "ollama", Model: "m", BaseURL: srv.URL})
	var buf bytes.Buffer
	if err := p.Stream(context.Background(), "sys", "query", &buf); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "" {
		t.Errorf("ollama sent auth header %q, want none", gotAuth)
	}
}

func TestOpenAIStreamCustomAuthHeader(t *testing.T) {
	var gotCustom, gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCustom = r.Header.Get("api-key")
		gotAuth = r.Header.Get("Authorization")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "openai", APIKey: "gk-test", APIKeyHeader: "api-key", Model: "m", BaseURL: srv.URL})
	if err := p.Stream(context.Background(), "sys", "query", &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if gotCustom != "gk-test" {
		t.Errorf("api-key header = %q, want gk-test", gotCustom)
	}
	if gotAuth != "" {
		t.Errorf("Authorization header = %q, want none", gotAuth)
	}
}

func TestOpenAIStreamHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"bad key"}`, http.StatusUnauthorized)
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "openai", Model: "m", BaseURL: srv.URL})
	err := p.Stream(context.Background(), "sys", "query", &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Errorf("err = %v, want 401", err)
	}
}

func TestOpenAIStreamResponsesAPI(t *testing.T) {
	var gotPath, gotAuth string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: response.created\ndata: {\"type\":\"response.created\"}\n\n")
		fmt.Fprint(w, "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"hel\"}\n\n")
		fmt.Fprint(w, "event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"delta\":\"lo\"}\n\n")
		fmt.Fprint(w, "event: response.completed\ndata: {\"type\":\"response.completed\"}\n\n")
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "openai", APIKey: "sk-test", Model: "test-model", BaseURL: srv.URL + "/responses"})
	var buf bytes.Buffer
	if err := p.Stream(context.Background(), "sys", "query", &buf); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "hello" {
		t.Errorf("streamed %q, want hello", buf.String())
	}
	if gotPath != "/responses" {
		t.Errorf("path = %q, want /responses", gotPath)
	}
	if gotAuth != "Bearer sk-test" {
		t.Errorf("auth header = %q", gotAuth)
	}
	if gotBody["store"] != false {
		t.Errorf("request body store = %v, want false", gotBody["store"])
	}
	if gotBody["instructions"] != "sys" || gotBody["input"] != "query" || gotBody["model"] != "test-model" {
		t.Errorf("request body = %v", gotBody)
	}
}

func TestOpenAIStreamResponsesAPIFailureEvent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "event: error\ndata: {\"type\":\"error\",\"message\":\"model overloaded\"}\n\n")
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "openai", Model: "m", BaseURL: srv.URL + "/responses"})
	err := p.Stream(context.Background(), "sys", "query", &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "model overloaded") {
		t.Errorf("err = %v, want model overloaded", err)
	}
}

func TestOpenAIListModelsResponsesBase(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		fmt.Fprint(w, `{"data":[{"id":"b"},{"id":"a"}]}`)
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "openai", Model: "m", BaseURL: srv.URL + "/responses"})
	models, err := p.ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/models" {
		t.Errorf("path = %q, want /models", gotPath)
	}
	if len(models) != 2 || models[0] != "a" {
		t.Errorf("models = %v", models)
	}
}

func TestOpenAIStreamLongChunk(t *testing.T) {
	// single SSE line larger than bufio.Scanner's 64K default cap
	long := strings.Repeat("x", 100*1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":\"%s\"}}]}\n\n", long)
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "openai", Model: "m", BaseURL: srv.URL})
	var buf bytes.Buffer
	if err := p.Stream(context.Background(), "sys", "query", &buf); err != nil {
		t.Fatalf("long chunk failed: %v", err)
	}
	if buf.Len() != len(long) {
		t.Errorf("streamed %d bytes, want %d", buf.Len(), len(long))
	}
}

func TestOpenAIListModels(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/models" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"data":[{"id":"zeta"},{"id":"alpha"}]}`)
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "openai", Model: "m", BaseURL: srv.URL})
	models, err := p.ListModels(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(models) != 2 || models[0] != "alpha" || models[1] != "zeta" {
		t.Errorf("models = %v, want sorted [alpha zeta]", models)
	}
}

func TestNewProviderDispatch(t *testing.T) {
	for _, name := range []string{"openai", "litellm", "ollama", "openrouter", "anthropic"} {
		if _, err := New(&config.Config{Provider: name}); err != nil {
			t.Errorf("New(%s) failed: %v", name, err)
		}
	}
	if _, err := New(&config.Config{Provider: "bogus"}); err == nil {
		t.Error("New(bogus) should fail")
	}
}

func TestOllamaDefaultBaseURL(t *testing.T) {
	p := newOpenAI(&config.Config{Provider: "ollama"})
	if p.baseURL != defaultOllamaBase {
		t.Errorf("baseURL = %q, want %q", p.baseURL, defaultOllamaBase)
	}
	p = newOpenAI(&config.Config{Provider: "openai"})
	if p.baseURL != defaultOpenAIBase {
		t.Errorf("baseURL = %q, want %q", p.baseURL, defaultOpenAIBase)
	}
	p = newOpenAI(&config.Config{Provider: "openrouter"})
	if p.baseURL != defaultOpenRouterBase {
		t.Errorf("baseURL = %q, want %q", p.baseURL, defaultOpenRouterBase)
	}
	if !p.openRouter {
		t.Error("openrouter flag not set")
	}
	if p = newOpenAI(&config.Config{Provider: "openai", BaseURL: "https://example.com/v1"}); p.openRouter {
		t.Error("openrouter flag set for openai with custom base URL")
	}
}

func TestOpenRouterSendsXTitle(t *testing.T) {
	var gotTitle string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTitle = r.Header.Get("X-Title")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	p := newOpenAI(&config.Config{Provider: "openrouter", Model: "m", BaseURL: srv.URL})
	if err := p.Stream(context.Background(), "sys", "query", &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if gotTitle != "clai" {
		t.Errorf("X-Title = %q, want clai", gotTitle)
	}
}
