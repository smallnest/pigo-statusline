package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"strings"
	"time"
)

const recentTranscriptEntries = 20

// sessionMetrics holds values derived from the session transcript.
type sessionMetrics struct {
	hasMessageCount bool
	messageCount    int

	hasLastResponse bool
	lastResponseSec float64

	costUSD float64
	hasCost bool
}

type transcriptUsage struct {
	InputTokens              int64 `json:"input_tokens"`
	OutputTokens             int64 `json:"output_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
	CacheCreation            *struct {
		Ephemeral1hInputTokens int64 `json:"ephemeral_1h_input_tokens"`
		Ephemeral5mInputTokens int64 `json:"ephemeral_5m_input_tokens"`
	} `json:"cache_creation"`
}

type transcriptMessage struct {
	ID      string           `json:"id"`
	Role    string           `json:"role"`
	Type    string           `json:"type"`
	Model   string           `json:"model"`
	Content json.RawMessage  `json:"content"`
	Usage   *transcriptUsage `json:"usage"`
}

type transcriptEntry struct {
	Type        string             `json:"type"`
	Timestamp   string             `json:"timestamp"`
	IsSidechain bool               `json:"isSidechain"`
	IsMeta      bool               `json:"isMeta"`
	CostUSD     *float64           `json:"costUSD"`
	RequestID   string             `json:"requestId"`
	UUID        string             `json:"uuid"`
	Model       string             `json:"model"`
	ModelID     string             `json:"model_id"`
	Message     *transcriptMessage `json:"message"`
}

type recentEntry struct {
	at    time.Time
	hasAt bool
	kind  string // "prompt", "reply", or "other"
}

var localCommandOutputPrefix = regexp.MustCompile(`^<(local-command|bash)-(stdout|stderr)>`)

// readSessionMetrics scans a Claude Code-style JSONL transcript once and
// derives prompt count, last response time and (for Claude models without
// recorded costUSD) session cost.
func readSessionMetrics(path string) sessionMetrics {
	var m sessionMetrics
	p := strings.TrimSpace(path)
	if p == "" {
		return m
	}
	f, err := os.Open(p)
	if err != nil {
		return m
	}
	defer f.Close()

	prompts := 0
	var recent []recentEntry
	seen := map[string]bool{}
	var transcriptCost float64
	hasCost := false

	r := bufio.NewReader(f)
	for {
		line, readErr := r.ReadString('\n')
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			var e transcriptEntry
			if err := json.Unmarshal([]byte(trimmed), &e); err == nil && !e.IsSidechain {
				msgType := e.messageType()
				isPrompt := e.isUserPrompt(msgType)

				at, hasAt := parseTranscriptTimestamp(e.Timestamp)
				kind := "other"
				if isPrompt {
					prompts++
					kind = "prompt"
				} else if msgType == "assistant" {
					kind = "reply"
				}
				recent = append(recent, recentEntry{at: at, hasAt: hasAt, kind: kind})
				if len(recent) > recentTranscriptEntries {
					recent = recent[len(recent)-recentTranscriptEntries:]
				}

				if e.Message != nil && e.Message.Usage != nil {
					key := ""
					if e.Message.ID != "" && e.RequestID != "" {
						key = e.Message.ID + ":" + e.RequestID
					}
					duplicate := false
					if key != "" {
						duplicate = seen[key]
						seen[key] = true
					}
					if !duplicate {
						if e.CostUSD != nil {
							transcriptCost += *e.CostUSD
							hasCost = true
						} else if cost, ok := transcriptEntryCost(&e); ok {
							transcriptCost += cost
							hasCost = true
						}
					}
				}
			}
		}
		if readErr != nil {
			break
		}
	}

	m.hasMessageCount = true
	m.messageCount = prompts
	if sec, ok := lastResponseSeconds(recent); ok {
		m.hasLastResponse = true
		m.lastResponseSec = sec
	}
	if hasCost {
		m.hasCost = true
		m.costUSD = transcriptCost
	}
	return m
}

func (e *transcriptEntry) messageType() string {
	if e.Type != "" {
		return e.Type
	}
	if e.Message != nil {
		if e.Message.Role != "" {
			return e.Message.Role
		}
		if e.Message.Type != "" {
			return e.Message.Type
		}
	}
	return ""
}

func (e *transcriptEntry) isUserPrompt(msgType string) bool {
	if msgType != "user" || e.IsMeta {
		return false
	}
	if e.Message == nil {
		return true
	}
	raw := strings.TrimSpace(string(e.Message.Content))
	if raw == "" || raw == "null" {
		return true
	}
	if strings.HasPrefix(raw, `"`) {
		var content string
		if err := json.Unmarshal([]byte(raw), &content); err == nil {
			return !localCommandOutputPrefix.MatchString(content)
		}
		return true
	}
	if strings.HasPrefix(raw, "[") {
		var blocks []struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal([]byte(raw), &blocks); err == nil {
			return len(blocks) == 0 || blocks[0].Type != "tool_result"
		}
	}
	return true
}

func parseTranscriptTimestamp(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, true
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

// lastResponseSeconds measures the last reply against the prompt it answered,
// keeping only plausible latencies (0.1s..300s).
func lastResponseSeconds(recent []recentEntry) (float64, bool) {
	var lastPrompt time.Time
	hasPrompt := false
	best := 0.0
	found := false
	for _, e := range recent {
		switch e.kind {
		case "prompt":
			lastPrompt = e.at
			hasPrompt = e.hasAt
		case "reply":
			if !e.hasAt || !hasPrompt {
				continue
			}
			sec := e.at.Sub(lastPrompt).Seconds()
			if sec > 0.1 && sec < 300 {
				best = sec
				found = true
			}
		}
	}
	return best, found
}

type modelPricing struct {
	input, output              float64
	cacheWrite5m, cacheWrite1h float64
	cacheRead                  float64
}

var pricingTable = map[string]modelPricing{
	"claude-haiku-4-5":  {1.0, 5.0, 1.25, 2.0, 0.1},
	"claude-opus-4":     {15.0, 75.0, 18.75, 30.0, 1.5},
	"claude-opus-4-1":   {15.0, 75.0, 18.75, 30.0, 1.5},
	"claude-opus-4-5":   {5.0, 25.0, 6.25, 10.0, 0.5},
	"claude-opus-4-6":   {5.0, 25.0, 6.25, 10.0, 0.5},
	"claude-sonnet-4":   {3.0, 15.0, 3.75, 6.0, 0.3},
	"claude-sonnet-4-5": {3.0, 15.0, 3.75, 6.0, 0.3},
	"claude-sonnet-4-6": {3.0, 15.0, 3.75, 6.0, 0.3},
	"claude-4-opus":     {15.0, 75.0, 18.75, 30.0, 1.5},
	"claude-4-sonnet":   {3.0, 15.0, 3.75, 6.0, 0.3},
}

var (
	modelDateSuffix = regexp.MustCompile(`-\d{8}$`)
	modelVersionTag = regexp.MustCompile(`-v\d+:\d+$`)
)

func lookupPricing(modelID string) (modelPricing, bool) {
	id := strings.ToLower(strings.TrimSpace(modelID))
	if id == "" {
		return modelPricing{}, false
	}
	for _, prefix := range []string{"anthropic.", "bedrock/", "vertex_ai/", "azure_ai/"} {
		id = strings.TrimPrefix(id, prefix)
	}
	if idx := strings.LastIndex(id, "/"); idx >= 0 {
		id = id[idx+1:]
	}
	for _, prefix := range []string{"anthropic.", "anthropic/"} {
		id = strings.TrimPrefix(id, prefix)
	}
	id = modelVersionTag.ReplaceAllString(id, "")
	id = modelDateSuffix.ReplaceAllString(id, "")
	if !strings.HasPrefix(id, "claude-") {
		return modelPricing{}, false
	}
	if p, ok := pricingTable[id]; ok {
		return p, true
	}
	family := ""
	switch {
	case strings.Contains(id, "opus-4-6"), strings.Contains(id, "opus-4.6"):
		family = "claude-opus-4-6"
	case strings.Contains(id, "opus-4-5"), strings.Contains(id, "opus-4.5"):
		family = "claude-opus-4-5"
	case strings.Contains(id, "opus-4-1"):
		family = "claude-opus-4-1"
	case strings.Contains(id, "opus"):
		family = "claude-opus-4"
	case strings.Contains(id, "sonnet-4-6"), strings.Contains(id, "sonnet-4.6"):
		family = "claude-sonnet-4-6"
	case strings.Contains(id, "sonnet-4-5"), strings.Contains(id, "sonnet-4.5"):
		family = "claude-sonnet-4-5"
	case strings.Contains(id, "sonnet"):
		family = "claude-sonnet-4"
	case strings.Contains(id, "haiku"):
		family = "claude-haiku-4-5"
	}
	if family != "" {
		if p, ok := pricingTable[family]; ok {
			return p, true
		}
	}
	return modelPricing{}, false
}

func transcriptEntryCost(e *transcriptEntry) (float64, bool) {
	u := e.Message.Usage
	if u == nil {
		return 0, false
	}
	model := e.Model
	if model == "" && e.Message != nil {
		model = e.Message.Model
	}
	if model == "" {
		model = e.ModelID
	}
	pricing, ok := lookupPricing(model)
	if !ok {
		return 0, false
	}

	oneHour := int64(0)
	explicit5m := int64(0)
	if u.CacheCreation != nil {
		oneHour = u.CacheCreation.Ephemeral1hInputTokens
		explicit5m = u.CacheCreation.Ephemeral5mInputTokens
	}
	uncategorized5m := u.CacheCreationInputTokens - oneHour - explicit5m
	if uncategorized5m < 0 {
		uncategorized5m = 0
	}
	write5m := explicit5m + uncategorized5m
	write1h := oneHour
	w1hRate := pricing.cacheWrite1h
	if w1hRate == 0 {
		w1hRate = pricing.cacheWrite5m
	}

	cost := float64(u.InputTokens)/1e6*pricing.input +
		float64(u.OutputTokens)/1e6*pricing.output +
		float64(u.CacheReadInputTokens)/1e6*pricing.cacheRead +
		float64(write5m)/1e6*pricing.cacheWrite5m +
		float64(write1h)/1e6*w1hRate
	return cost, true
}

func formatDurationSeconds(sec float64) string {
	switch {
	case sec < 59.5:
		return formatFloat(sec, 0) + "s"
	case sec < 3570:
		return formatFloat(sec/60, 0) + "m"
	case sec < 86220:
		return formatFloat(sec/3600, 1) + "h"
	default:
		return formatFloat(sec/86400, 1) + "d"
	}
}

func formatResponseSeconds(sec float64) string {
	rounded := math.Round(sec*10) / 10
	if rounded < 60 {
		return formatFloat(rounded, 1) + "s"
	}
	mins := math.Round(sec/6) / 10
	if mins < 60 {
		return formatFloat(mins, 1) + "m"
	}
	return formatFloat(sec/3600, 1) + "h"
}

func formatFloat(v float64, decimals int) string {
	return fmt.Sprintf("%.*f", decimals, v)
}
