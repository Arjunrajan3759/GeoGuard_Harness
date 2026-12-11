// Package llmarm implements opt-in Chat Completions evaluation and offline replay.
// It is never initialized by the default scripted evaluator or geometry kernel.
package llmarm

import (
	"context"
	"github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"
	"io"
	"math"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Limits caps turns per trial and conservative shared reservations across a run.
type Limits struct {
	MaxTurns     int
	MaxTokens    int64
	MaxCostUSD   float64
	OutputTokens int
}

// Config holds provider settings; the secret has no exported field or JSON form.
type Config struct {
	BaseURL, Model        string
	InputRate, OutputRate float64
	Limits                Limits
	key                   string
}

func (c Config) String() string { return "LLM configuration (credentials redacted)" }

// GoString avoids exposing credentials through diagnostic %#v formatting.
func (c Config) GoString() string { return c.String() }

// FromEnv reads explicit provider URL/model/key and USD-per-million token rates.
func FromEnv(ctx context.Context) (Config, error) {
	if err := ctx.Err(); err != nil {
		return Config{}, err
	}
	c := Config{BaseURL: os.Getenv("GEOGUARD_LLM_BASE_URL"), Model: os.Getenv("GEOGUARD_LLM_MODEL"), key: os.Getenv("GEOGUARD_LLM_API_KEY"), Limits: Limits{MaxTurns: 8, MaxTokens: 100000, MaxCostUSD: 1, OutputTokens: 512}}
	var err error
	c.InputRate, err = strconv.ParseFloat(os.Getenv("GEOGUARD_LLM_INPUT_USD_PER_MILLION"), 64)
	if err != nil {
		return Config{}, configurationError()
	}
	c.OutputRate, err = strconv.ParseFloat(os.Getenv("GEOGUARD_LLM_OUTPUT_USD_PER_MILLION"), 64)
	if err != nil {
		return Config{}, configurationError()
	}
	if err := c.validate(); err != nil {
		return Config{}, err
	}
	return c, nil
}
func configurationError() error {
	return &gerr.Error{Code: gerr.LLMConfigurationError, Message: "missing/invalid LLM configuration; try GEOGUARD_LLM_BASE_URL, GEOGUARD_LLM_MODEL, GEOGUARD_LLM_API_KEY and positive GEOGUARD_LLM_INPUT_USD_PER_MILLION / GEOGUARD_LLM_OUTPUT_USD_PER_MILLION"}
}
func (c Config) validate() error {
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(c.key) < 8 || strings.ContainsAny(c.key, "\r\n") || strings.TrimSpace(c.Model) == "" || len(c.Model) > 200 {
		return configurationError()
	}
	for _, v := range []float64{c.InputRate, c.OutputRate, c.Limits.MaxCostUSD} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return configurationError()
		}
	}
	if c.Limits.MaxTurns < 1 || c.Limits.MaxTurns > 64 || c.Limits.MaxTokens < 1 || c.Limits.OutputTokens < 1 || c.Limits.OutputTokens > 16384 {
		return configurationError()
	}
	return nil
}

// SafeModel returns the configured name with any literal credential removed.
func (c Config) SafeModel() string { return strings.ReplaceAll(c.Model, c.key, "[REDACTED]") }

// Recorder creates a transcript without exporting the configured credential.
func (c Config) Recorder(ctx context.Context, writer io.Writer, meta Metadata) (*Recorder, error) {
	return NewRecorder(ctx, writer, meta, c.key)
}
