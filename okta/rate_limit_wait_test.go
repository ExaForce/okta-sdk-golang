package okta

import (
	"testing"
	"time"
)

func TestRateLimitWait(t *testing.T) {
	received := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	low := &RateLimit{Limit: 100, Remaining: 50, Reset: 26, receivedAt: received}
	tests := []struct {
		name  string
		limit *RateLimit
		now   time.Time
		want  time.Duration
	}{
		{"no response yet", nil, received, 0},
		{"above the threshold", &RateLimit{Limit: 100, Remaining: 51, Reset: 26, receivedAt: received}, received, 0},
		{"waits until the reset", low, received, 26 * time.Second},
		{"subtracts the time since the response", low, received.Add(10 * time.Second), 16 * time.Second},
		{"reset already passed", low, received.Add(30 * time.Second), 0},
		{"never longer than the maximum", &RateLimit{Limit: 100, Remaining: 0, Reset: 90, receivedAt: received}, received, 60 * time.Second},
		{"no receive time keeps the fixed wait", &RateLimit{Limit: 100, Remaining: 0, Reset: 26}, received, 60 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rateLimitWait(tt.limit, 50, 60, tt.now); got != tt.want {
				t.Errorf("rateLimitWait() = %s, want %s", got, tt.want)
			}
		})
	}
}
