package main

import (
	"encoding/json"
	"strings"
)

// Input mirrors the JSON Claude Code pipes to statusLine commands via stdin.
type Input struct {
	Model         *ModelInfo     `json:"model"`
	Workspace     *WorkspaceInfo `json:"workspace"`
	ContextWindow *ContextWindow `json:"context_window"`
	Cost          *CostInfo      `json:"cost"`
	Thinking      *ThinkingInfo  `json:"thinking"`
	Effort        *EffortInfo    `json:"effort"`
	Exceeds200k   *bool          `json:"exceeds_200k_tokens"`
	TerminalWidth int            `json:"terminal_width"`
	AgentName     string         `json:"agent_name"`
	OutputStyle   string         `json:"output_style"`
	SessionID     string         `json:"session_id"`
	Transcript    string         `json:"transcript_path"`
}

type ModelInfo struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

type WorkspaceInfo struct {
	CurrentDir string `json:"current_dir"`
	ProjectDir string `json:"project_dir"`
}

type ContextWindow struct {
	TotalInputTokens  int64           `json:"total_input_tokens"`
	TotalOutputTokens int64           `json:"total_output_tokens"`
	ContextWindowSize int64           `json:"context_window_size"`
	UsedPercentage    *float64        `json:"used_percentage"`
	RemainingPct      *float64        `json:"remaining_percentage"`
	CurrentUsage      json.RawMessage `json:"current_usage"`
}

type CostInfo struct {
	TotalCostUSD       float64 `json:"total_cost_usd"`
	TotalDurationMs    *int64  `json:"total_duration_ms"`
	TotalAPIDurationMs *int64  `json:"total_api_duration_ms"`
	TotalLinesAdded    int     `json:"total_lines_added"`
	TotalLinesRemoved  int     `json:"total_lines_removed"`
}

type ThinkingInfo struct {
	Enabled *bool `json:"enabled"`
}

type EffortInfo struct {
	Level string `json:"level"`
}

// usedPct returns the context usage percentage in [0, 100].
func (c *ContextWindow) usedPct() (float64, bool) {
	if c == nil {
		return 0, false
	}
	if c.UsedPercentage != nil {
		return clampPct(*c.UsedPercentage), true
	}
	if c.RemainingPct != nil {
		return clampPct(100 - *c.RemainingPct), true
	}
	if c.ContextWindowSize > 0 {
		return clampPct(float64(c.TotalInputTokens+c.TotalOutputTokens) / float64(c.ContextWindowSize) * 100), true
	}
	return 0, false
}

func clampPct(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// currentTokens returns tokens in the active context (current_usage when
// present, otherwise total input + output).
func (c *ContextWindow) currentTokens() int64 {
	if c == nil {
		return 0
	}
	raw := strings.TrimSpace(string(c.CurrentUsage))
	if raw != "" && raw != "null" {
		var cu struct {
			InputTokens         int64 `json:"input_tokens"`
			CacheCreationTokens int64 `json:"cache_creation_input_tokens"`
			CacheReadTokens     int64 `json:"cache_read_input_tokens"`
			OutputTokens        int64 `json:"output_tokens"`
		}
		if err := json.Unmarshal([]byte(raw), &cu); err == nil {
			if sum := cu.InputTokens + cu.CacheCreationTokens + cu.CacheReadTokens + cu.OutputTokens; sum > 0 {
				return sum
			}
		}
	}
	return c.TotalInputTokens + c.TotalOutputTokens
}

func (in *Input) dir() string {
	if in == nil {
		return ""
	}
	if in.Workspace != nil {
		if in.Workspace.CurrentDir != "" {
			return in.Workspace.CurrentDir
		}
		if in.Workspace.ProjectDir != "" {
			return in.Workspace.ProjectDir
		}
	}
	return ""
}

func (in *Input) modelName() string {
	if in == nil || in.Model == nil {
		return ""
	}
	if in.Model.DisplayName != "" {
		return in.Model.DisplayName
	}
	return in.Model.ID
}
