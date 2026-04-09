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
	"stability",
	"difficulty",
	"conf=",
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
		"vault_search":       "Search notes, documents, and articles in the vault by keyword. Use when looking for reference material, not structured facts.",
		"vault_read":         "Read a specific vault file by its path. Use after a search or cross-reference returns a path you want to see in full.",
		"vault_write":        "Create or update a vault file with metadata and markdown content. Use to save documents, notes, or articles for future reference.",
		"vault_list":         "List files in a vault folder, optionally filtered by metadata. Use to browse what exists in a specific directory (e.g. memory/facts, brain/hn).",
		"vault_status":       "Show vault statistics: file counts, indexed documents, folder breakdown. Use when asked about memory system health or storage usage.",
		"memory_facts":       "List structured memory facts (subject-predicate-value triples). Use to check what is known about a specific subject before answering.",
		"memory_search":      "Search structured memory facts by keyword, ranked by relevance. Use when recalling previously stored facts about a topic. Automatically marks recalled facts as still relevant.",
		"memory_store":       "Save a structured fact as a subject-predicate-value triple. Use when the user shares something worth remembering across sessions: preferences, project context, decisions, or corrections.",
		"memory_reinforce":   "Mark a memory fact as still relevant, increasing its confidence score. Use after retrieving and using a fact successfully to prevent it from fading. Requires the fact's vault path.",
		"memory_decay_facts": "Run scheduled confidence decay on all memory facts. Unreinforced facts lose confidence over time. Use only for periodic maintenance, not during normal conversation.",
		"vault_connected":    "Find documents connected to a topic via shared subjects, tags, and entity references. Use to explore everything related to a concept across the vault.",
	}

	for _, name := range expectedTools {
		t.Run(name, func(t *testing.T) {
			tool := srv.tools[name]
			assert.Equal(t, want[name], tool.Description)
		})
	}
}

func TestResourceRegistration(t *testing.T) {
	srv := newTestServer(t)

	t.Run("registers memory resources", func(t *testing.T) {
		expectedResources := []string{
			"memory://status",
			"memory://facts/summary",
		}

		assert.Len(t, srv.resources, len(expectedResources))

		for _, uri := range expectedResources {
			t.Run("registers "+uri, func(t *testing.T) {
				_, ok := srv.resources[uri]
				require.True(t, ok, "resource %q not registered", uri)

				_, ok = srv.resHandlers[uri]
				require.True(t, ok, "resource handler %q not registered", uri)
			})
		}
	})
}

func TestResourceRead(t *testing.T) {
	srv := newTestServer(t)

	t.Run("memory://status returns vault status", func(t *testing.T) {
		handler, ok := srv.resHandlers["memory://status"]
		require.True(t, ok, "status resource handler not found")

		result, err := handler()
		require.NoError(t, err)
		assert.Contains(t, result, "total_files")
	})

	t.Run("memory://facts/summary returns facts summary", func(t *testing.T) {
		handler, ok := srv.resHandlers["memory://facts/summary"]
		require.True(t, ok, "facts summary resource handler not found")

		result, err := handler()
		require.NoError(t, err)
		// Should return JSON even if empty
		assert.NotEmpty(t, result)
	})
}
