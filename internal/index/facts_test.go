package index

import (
	"testing"
	"time"
)

// TestStalenessWarning_RFC3339 verifies StalenessWarning handles RFC3339 timestamps.
// Before the fix, it only parsed "2006-01-02" format and returned "" for RFC3339.
func TestStalenessWarning_RFC3339(t *testing.T) {
	tests := []struct {
		name     string
		created  string
		wantWarn bool
	}{
		{
			name:     "date format 100d old",
			created:  time.Now().Add(-100 * 24 * time.Hour).Format("2006-01-02"),
			wantWarn: true,
		},
		{
			name:     "RFC3339 100d old",
			created:  time.Now().Add(-100 * 24 * time.Hour).Format(time.RFC3339),
			wantWarn: true,
		},
		{
			name:     "RFC3339 recent",
			created:  time.Now().Format(time.RFC3339),
			wantWarn: false,
		},
		{
			name:     "literal now returns empty",
			created:  "now",
			wantWarn: false,
		},
		{
			name:     "RFC3339 45d old",
			created:  time.Now().Add(-45 * 24 * time.Hour).Format(time.RFC3339),
			wantWarn: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &MemFact{CreatedAt: tt.created}
			warn := f.StalenessWarning()
			if tt.wantWarn && warn == "" {
				t.Errorf("expected warning for created=%q, got empty", tt.created)
			}
			if !tt.wantWarn && warn != "" {
				t.Errorf("expected no warning for created=%q, got %q", tt.created, warn)
			}
		})
	}
}

// TestRecencyBoost_RFC3339 verifies recencyBoost handles RFC3339 timestamps.
func TestRecencyBoost_RFC3339(t *testing.T) {
	tests := []struct {
		name    string
		created string
		want    float64
	}{
		{"hot RFC3339", time.Now().Add(-1 * time.Hour).Format(time.RFC3339), 1.5},
		{"warm RFC3339", time.Now().Add(-3 * 24 * time.Hour).Format(time.RFC3339), 1.2},
		{"recent RFC3339", time.Now().Add(-15 * 24 * time.Hour).Format(time.RFC3339), 1.0},
		{"cold RFC3339", time.Now().Add(-60 * 24 * time.Hour).Format(time.RFC3339), 0.8},
		{"literal now", "now", 1.0}, // unparseable → default 1.0
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := recencyBoost(tt.created)
			if got != tt.want {
				t.Errorf("recencyBoost(%q) = %v, want %v", tt.created, got, tt.want)
			}
		})
	}
}

// TestTier_RFC3339 verifies Tier handles RFC3339 timestamps.
func TestTier_RFC3339(t *testing.T) {
	tests := []struct {
		name    string
		created string
		want    string
	}{
		{"hot", time.Now().Add(-1 * time.Hour).Format(time.RFC3339), "hot"},
		{"warm", time.Now().Add(-3 * 24 * time.Hour).Format(time.RFC3339), "warm"},
		{"literal now", "now", "cold"}, // unparseable → cold
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &MemFact{CreatedAt: tt.created}
			got := f.Tier()
			if got != tt.want {
				t.Errorf("Tier() = %q, want %q", got, tt.want)
			}
		})
	}
}
