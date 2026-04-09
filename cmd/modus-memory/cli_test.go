package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// testBinary is the path to the compiled binary, built once in TestMain.
var testBinary string

func TestMain(m *testing.M) {
	// Build the binary once for all CLI tests.
	tmp, err := os.MkdirTemp("", "modus-memory-test-*")
	if err != nil {
		panic(err)
	}
	testBinary = filepath.Join(tmp, "modus-memory")
	cmd := exec.Command("go", "build", "-o", testBinary, ".")
	cmd.Dir = "."
	if out, err := cmd.CombinedOutput(); err != nil {
		panic("build failed: " + string(out))
	}

	code := m.Run()

	os.RemoveAll(tmp)
	os.Exit(code)
}

// run executes the test binary with args, pointing --vault at an empty temp dir.
func run(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	tmp := t.TempDir()
	// Prepend --vault to isolate from real vault
	fullArgs := append([]string{"--vault", tmp}, args...)
	cmd := exec.Command(testBinary, fullArgs...)
	cmd.Env = append(os.Environ(), "MODUS_VAULT_DIR="+tmp)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	return stdout.String(), stderr.String(), exitCode
}

// --- Characterization tests: existing behavior ---

func TestVersion(t *testing.T) {
	stdout, _, code := run(t, "version")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.HasPrefix(stdout, "modus-memory ") {
		t.Errorf("expected version output, got: %q", stdout)
	}
}

func TestVersionFlag(t *testing.T) {
	stdout, _, code := run(t, "--version")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.HasPrefix(stdout, "modus-memory ") {
		t.Errorf("expected version output, got: %q", stdout)
	}
}

func TestHealth(t *testing.T) {
	stdout, _, code := run(t, "health")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout, "modus-memory") {
		t.Errorf("expected health output, got: %q", stdout)
	}
	if !strings.Contains(stdout, "Documents:") {
		t.Errorf("expected Documents line, got: %q", stdout)
	}
}

func TestDoctor(t *testing.T) {
	stdout, _, code := run(t, "doctor")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout, "modus-memory doctor") {
		t.Errorf("expected doctor output, got: %q", stdout)
	}
}

// --- Tests for new CLI features ---

func TestHelpFlag(t *testing.T) {
	stdout, _, code := run(t, "--help")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout, "Usage:") {
		t.Errorf("expected usage text, got: %q", stdout)
	}
	if !strings.Contains(stdout, "Commands:") {
		t.Errorf("expected commands section, got: %q", stdout)
	}
	// Should mention key commands
	for _, cmd := range []string{"status", "list", "search", "health", "doctor", "version"} {
		if !strings.Contains(stdout, cmd) {
			t.Errorf("help should mention %q command", cmd)
		}
	}
}

func TestHelpShortFlag(t *testing.T) {
	stdout, _, code := run(t, "-h")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout, "Usage:") {
		t.Errorf("expected usage text, got: %q", stdout)
	}
}

func TestStatus(t *testing.T) {
	stdout, _, code := run(t, "status")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	if !strings.Contains(stdout, "total_files") || !strings.Contains(stdout, "index_docs") {
		t.Errorf("expected JSON status output, got: %q", stdout)
	}
}

func TestList(t *testing.T) {
	stdout, _, code := run(t, "list")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
	// Empty vault produces header but no facts
	if !strings.Contains(stdout, "facts") {
		t.Errorf("expected facts header or count, got: %q", stdout)
	}
}

func TestListWithSubject(t *testing.T) {
	_, _, code := run(t, "list", "nonexistent-subject")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
}

func TestSearch(t *testing.T) {
	_, _, code := run(t, "search", "golang")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d", code)
	}
}

func TestSearchNoQuery(t *testing.T) {
	_, stderr, code := run(t, "search")
	if code == 0 {
		t.Fatal("expected non-zero exit for search without query")
	}
	if !strings.Contains(stderr, "Usage:") || !strings.Contains(stderr, "search") {
		t.Errorf("expected usage hint on stderr, got: %q", stderr)
	}
}

func TestUnknownCommand(t *testing.T) {
	_, stderr, code := run(t, "bogus")
	if code == 0 {
		t.Fatal("expected non-zero exit for unknown command")
	}
	if !strings.Contains(stderr, "unknown command") {
		t.Errorf("expected 'unknown command' error, got: %q", stderr)
	}
}

func TestUnknownFlag(t *testing.T) {
	_, stderr, code := run(t, "--bogus")
	if code == 0 {
		t.Fatal("expected non-zero exit for unknown flag")
	}
	if !strings.Contains(stderr, "unknown") {
		t.Errorf("expected 'unknown' error, got: %q", stderr)
	}
}
