package vault

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/GetModus/modus-memory/internal/markdown"
)

// helper: create a temp vault with a facts directory and return the vault + cleanup.
func testVault(t *testing.T) (*Vault, func()) {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "memory", "facts"), 0755)
	v := New(dir, nil)
	return v, func() {} // t.TempDir auto-cleans
}

// helper: write a fact file directly so we can control frontmatter.
func writeFact(t *testing.T, v *Vault, slug string, fm map[string]interface{}, body string) string {
	t.Helper()
	relPath := "memory/facts/" + slug + ".md"
	if err := v.Write(relPath, fm, body); err != nil {
		t.Fatalf("writeFact(%s): %v", slug, err)
	}
	return relPath
}

// --- Characterization tests: demonstrate the bugs before fixing ---

// TestStoreFact_WritesRFC3339 verifies StoreFact writes a parseable RFC3339 timestamp,
// not the literal string "now".
func TestStoreFact_WritesRFC3339(t *testing.T) {
	v, _ := testVault(t)

	before := time.Now().Add(-time.Second)
	relPath, err := v.StoreFact("golang", "is_a", "programming language", 0.9, "high")
	if err != nil {
		t.Fatalf("StoreFact: %v", err)
	}

	doc, err := v.Read(relPath)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	created := doc.Get("created")

	// The bug: StoreFact writes literal "now". After the fix this must be RFC3339.
	if created == "now" {
		t.Fatal("StoreFact wrote literal \"now\" — expected RFC3339 timestamp")
	}

	ts, err := time.Parse(time.RFC3339, created)
	if err != nil {
		t.Fatalf("created field is not RFC3339: %q — %v", created, err)
	}
	after := time.Now().Add(time.Second)
	if ts.Before(before) || ts.After(after) {
		t.Fatalf("timestamp %v outside expected window [%v, %v]", ts, before, after)
	}
}

// TestDecayFacts_SkipsLiteralNow shows that DecayFacts silently skips facts
// whose created field is the literal string "now".
func TestDecayFacts_SkipsLiteralNow(t *testing.T) {
	v, _ := testVault(t)

	// Write a fact with created="now" (the legacy bug)
	writeFact(t, v, "legacy-fact", map[string]interface{}{
		"subject":     "test",
		"predicate":   "has",
		"confidence":  0.9,
		"importance":  "medium",
		"memory_type": "semantic",
		"created":     "now",
	}, "some value")

	updated, err := v.DecayFacts()
	if err != nil {
		t.Fatalf("DecayFacts: %v", err)
	}

	// After migration fix: DecayFacts should migrate "now" → RFC3339 and count it.
	// Before fix this was 0 (silently skipped). The migration should fix the timestamp
	// even if the fact is too recent to decay.
	doc, err := markdown.Parse(v.Path("memory", "facts", "legacy-fact.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	created := doc.Get("created")
	if created == "now" {
		t.Fatal("DecayFacts should migrate created=\"now\" to RFC3339 timestamp")
	}

	// The fact was just created, so it should be too recent to decay — updated stays 0
	// but the migration still happens.
	_ = updated
}

// TestDecayFacts_ProcessesRFC3339 verifies that decay works on facts with
// a valid RFC3339 created timestamp that is old enough to trigger decay.
func TestDecayFacts_ProcessesRFC3339(t *testing.T) {
	v, _ := testVault(t)

	// 90 days old with low importance (stability ~14d) — guarantees R drops well below initial
	old := time.Now().Add(-90 * 24 * time.Hour).Format(time.RFC3339)
	writeFact(t, v, "old-fact", map[string]interface{}{
		"subject":     "stale",
		"predicate":   "is",
		"confidence":  0.9,
		"importance":  "low",
		"memory_type": "semantic",
		"created":     old,
	}, "old value")

	updated, err := v.DecayFacts()
	if err != nil {
		t.Fatalf("DecayFacts: %v", err)
	}

	if updated != 1 {
		t.Fatalf("expected 1 fact updated, got %d", updated)
	}

	doc, err := markdown.Parse(v.Path("memory", "facts", "old-fact.md"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	newConf := doc.GetFloat("confidence")
	if newConf >= 0.9 {
		t.Fatalf("confidence should have decayed below 0.9, got %f", newConf)
	}
}

// TestParseTime_RejectsNow verifies parseTime does not accept "now".
func TestParseTime_RejectsNow(t *testing.T) {
	_, err := parseTime("now")
	if err == nil {
		t.Fatal("parseTime(\"now\") should return error")
	}
}

// TestParseTime_AcceptsFormats verifies all supported formats.
func TestParseTime_AcceptsFormats(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"RFC3339", "2025-01-15T10:30:00Z"},
		{"RFC3339 offset", "2025-01-15T10:30:00-06:00"},
		{"datetime no tz", "2025-01-15T10:30:00"},
		{"datetime space", "2025-01-15 10:30:00"},
		{"date only", "2025-01-15"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts, err := parseTime(tt.input)
			if err != nil {
				t.Fatalf("parseTime(%q): %v", tt.input, err)
			}
			if ts.IsZero() {
				t.Fatalf("parseTime(%q) returned zero time", tt.input)
			}
		})
	}
}
