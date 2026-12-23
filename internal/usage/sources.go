package usage

import (
	"encoding/json"
	"time"
)

const (
	fiveHours = 5 * 60
	week      = 7 * 24 * 60
)

var claude = source{
	harness: "claude",
	args: []string{"-p", "--input-format", "stream-json", "--output-format", "stream-json", "--verbose",
		"--strict-mcp-config", "--no-session-persistence", "--settings", `{"disableAllHooks":true}`},
	questions: []string{
		`{"type":"control_request","request_id":"start","request":{"subtype":"initialize"}}`,
		`{"type":"control_request","request_id":"usage","request":{"subtype":"get_usage"}}`,
	},
	answer: claudeAnswer,
}

func claudeAnswer(line []byte) ([]Window, bool) {
	type limit struct {
		Utilization float64   `json:"utilization"`
		ResetsAt    time.Time `json:"resets_at"`
	}
	var m struct {
		Type     string `json:"type"`
		Response struct {
			RequestID string `json:"request_id"`
			Response  struct {
				Limits struct {
					FiveHour *limit `json:"five_hour"`
					Week     *limit `json:"seven_day"`
					Opus     *limit `json:"seven_day_opus"`
					Sonnet   *limit `json:"seven_day_sonnet"`
				} `json:"rate_limits"`
			} `json:"response"`
		} `json:"response"`
	}
	if json.Unmarshal(line, &m) != nil || m.Type != "control_response" || m.Response.RequestID != "usage" {
		return nil, false
	}
	l := m.Response.Response.Limits
	var windows []Window
	for _, w := range []struct {
		limit   *limit
		minutes int
		model   string
	}{{l.FiveHour, fiveHours, ""}, {l.Week, week, ""}, {l.Opus, week, "Opus"}, {l.Sonnet, week, "Sonnet"}} {
		if w.limit != nil {
			windows = append(windows, Window{w.minutes, w.model, w.limit.Utilization, w.limit.ResetsAt})
		}
	}
	return windows, true
}

var codex = source{
	harness: "codex",
	args:    []string{"app-server"},
	questions: []string{
		`{"id":"start","method":"initialize","params":{"clientInfo":{"name":"urca","title":"Urca","version":"1"}}}`,
		`{"method":"initialized"}`,
		`{"id":"usage","method":"account/rateLimits/read"}`,
	},
	answer: codexAnswer,
}

func codexAnswer(line []byte) ([]Window, bool) {
	type limit struct {
		UsedPercent float64
		Minutes     int `json:"windowDurationMins"`
		ResetsAt    int64
	}
	var m struct {
		ID     string
		Result struct {
			RateLimits struct{ Primary, Secondary *limit }
		}
	}
	if json.Unmarshal(line, &m) != nil || m.ID != "usage" {
		return nil, false
	}
	var windows []Window
	for _, l := range []*limit{m.Result.RateLimits.Primary, m.Result.RateLimits.Secondary} {
		if l == nil {
			continue
		}
		w := Window{Minutes: l.Minutes, UsedPercent: l.UsedPercent}
		if l.ResetsAt > 0 {
			w.ResetsAt = time.Unix(l.ResetsAt, 0).UTC()
		}
		windows = append(windows, w)
	}
	return windows, true
}
