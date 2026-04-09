package mcp

import (
	"strings"
	"testing"

	"github.com/GetModus/modus-memory/internal/vault"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// expectedTools is the canonical set of 11 MCP tools exposed by RegisterMemoryTools.
var expectedTools = []string{
	"vault_search",
	"vault_read",
	"vault_write",
	"vault_list",
	"vault_status",
	"memory_facts",
	"memory_search",
	"memory_store",
	"memory_reinforce",
	"memory_decay_facts",
	"vault_connected",
}

// jargonWords are terms that confuse LLM tool selection.
// Descriptions must avoid these.
var jargonWords = []string{
	"episodic",
	"librarian",
	"FSRS",
	"cartridge",
	"bm25",
	"FTS5",
	"wiki-link",
	"knowledge graph",
	"belief",
	"atlas",
	"ship clock",
	"blueprint",
	"evolution proposal",
}

func newTestServer(t *testing.T) *Server {
	t.Helper()
	v := vault.New(t.TempDir(), nil)
	srv := NewServer("test", "0.0.0")
	RegisterMemoryTools(srv, v)
	return srv
}

func TestToolRegistration(t *testing.T) {
	srv := newTestServer(t)

	t.Run("registers exactly 11 tools", func(t *testing.T) {
		assert.Len(t, srv.tools, 11)
	})

	for _, name := range expectedTools {
		t.Run("registers "+name, func(t *testing.T) {
			_, ok := srv.tools[name]
			require.True(t, ok, "tool %q not registered", name)

			_, ok = srv.handlers[name]
			require.True(t, ok, "handler %q not registered", name)
		})
	}
}

func TestToolDescriptionsNoJargon(t *testing.T) {
	srv := newTestServer(t)

	for _, name := range expectedTools {
		tool := srv.tools[name]
		desc := strings.ToLower(tool.Description)

		for _, jargon := range jargonWords {
			t.Run(name+"/no_"+strings.ReplaceAll(jargon, " ", "_"), func(t *testing.T) {
				assert.NotContains(t, desc, strings.ToLower(jargon),
					"tool %q description contains jargon %q: %s", name, jargon, tool.Description)
			})
		}
	}
}

func TestToolDescriptions(t *testing.T) {
	srv := newTestServer(t)

	want := map[string]string{
		"vault_search":      "Search all notes and documents stored in the vault by keyword.",
		"vault_read":        "Read a specific file from the vault by its path.",
		"vault_write":       "Create or update a file in the vault with metadata and markdown content.",
		"vault_list":        "List files in a vault folder. Optionally filter by a metadata field.",
		"vault_status":      "Show vault statistics: total files, indexed documents, cross-references.",
		"memory_facts":      "List stored memory facts. Optionally filter by subject.",
		"memory_search":     "Search memory facts by keyword. Automatically strengthens recalled facts.",
		"memory_store":      "Save a new fact to memory. Use for information worth remembering across sessions.",
		"memory_reinforce":  "Mark a memory fact as still relevant. Increases confidence, slows fading.",
		"memory_decay_facts": "Apply time-based confidence decay to all memory facts.",
		"vault_connected":   "Find documents related to a topic by subject, tag, or name.",
	}

	for _, name := range expectedTools {
		t.Run(name, func(t *testing.T) {
			tool := srv.tools[name]
			assert.Equal(t, want[name], tool.Description)
		})
	}
}
