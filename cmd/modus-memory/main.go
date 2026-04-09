// modus-memory is a standalone MCP memory server.
//
// A single Go binary that provides personal memory over the MCP protocol.
// BM25 full-text search, FSRS spaced-repetition decay, cross-referencing,
// librarian query expansion — all in ~6MB, zero dependencies. Completely free.
//
// Usage:
//
//	modus-memory                    — start MCP server on stdio
//	modus-memory --vault ~/notes    — use custom vault directory
//	modus-memory version            — print version
//	modus-memory health             — check vault health
//	modus-memory doctor              — diagnose vault problems (post-import validation)
//	modus-memory import khoj <file> — import from Khoj export (ZIP or JSON)
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/GetModus/modus-memory/internal/index"
	mcpsrv "github.com/GetModus/modus-memory/internal/mcp"
	"github.com/GetModus/modus-memory/internal/vault"
)

const version = "0.3.0"

func main() {
	// Parse flags: extract --vault and collect remaining args as the command.
	vaultDir := ""
	args := os.Args[1:]
	var command []string

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--vault", "-v":
			if i+1 < len(args) {
				vaultDir = args[i+1]
				i++
			}
		default:
			command = append(command, args[i])
		}
	}

	// Dispatch command (or start MCP server if none given).
	if len(command) > 0 {
		switch command[0] {
		case "version", "--version":
			fmt.Printf("modus-memory %s\n", version)
			os.Exit(0)
		case "help", "--help", "-h":
			printUsage()
			os.Exit(0)
		case "health":
			vd := resolveVaultDir(vaultDir)
			runHealth(vd)
			os.Exit(0)
		case "doctor":
			vd := resolveVaultDir(vaultDir)
			runDoctor(vd)
			os.Exit(0)
		case "import":
			vd := resolveVaultDir(vaultDir)
			runImport(vd, command[1:])
			os.Exit(0)
		case "status":
			vd := resolveVaultDir(vaultDir)
			runStatus(vd)
			os.Exit(0)
		case "list":
			vd := resolveVaultDir(vaultDir)
			subject := ""
			if len(command) > 1 {
				subject = command[1]
			}
			runList(vd, subject)
			os.Exit(0)
		case "search":
			if len(command) < 2 {
				fmt.Fprintln(os.Stderr, "Usage: modus-memory search <query>")
				os.Exit(1)
			}
			vd := resolveVaultDir(vaultDir)
			query := strings.Join(command[1:], " ")
			runSearch(vd, query)
			os.Exit(0)
		default:
			if strings.HasPrefix(command[0], "-") {
				fmt.Fprintf(os.Stderr, "unknown flag: %s\n", command[0])
			} else {
				fmt.Fprintf(os.Stderr, "unknown command: %s\n", command[0])
			}
			fmt.Fprintln(os.Stderr, "Run 'modus-memory --help' for usage.")
			os.Exit(1)
		}
	}

	vaultDir = resolveVaultDir(vaultDir)

	// Ensure vault directory exists
	if err := os.MkdirAll(vaultDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Cannot create vault directory %s: %v\n", vaultDir, err)
		os.Exit(1)
	}

	// Ensure core subdirectories exist
	for _, sub := range []string{"memory/facts", "brain", "atlas"} {
		os.MkdirAll(filepath.Join(vaultDir, sub), 0755)
	}

	// Redirect log output to stderr (stdout is MCP protocol)
	log.SetOutput(os.Stderr)
	log.SetPrefix("[modus-memory] ")

	// Build search index
	idx, err := index.Build(vaultDir, "")
	if err != nil {
		log.Printf("Warning: index build failed: %v (starting with empty index)", err)
	}

	// Create vault
	v := vault.New(vaultDir, idx)

	// Create MCP server with all 11 memory tools
	srv := mcpsrv.NewServer("modus-memory", version)
	mcpsrv.RegisterMemoryTools(srv, v)

	log.Printf("modus-memory %s — vault: %s, %d docs indexed", version, vaultDir, idx.DocCount())

	// Run MCP stdio loop
	srv.Run()
}

// resolveVaultDir determines the vault directory from flag, env, or default.
func resolveVaultDir(flagDir string) string {
	if flagDir != "" {
		return flagDir
	}
	if envDir := os.Getenv("MODUS_VAULT_DIR"); envDir != "" {
		return envDir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "modus", "vault")
}

// printUsage writes CLI usage information to stdout.
func printUsage() {
	fmt.Printf(`modus-memory %s — personal memory over MCP

Usage:
  modus-memory [flags]              Start MCP server on stdio
  modus-memory <command> [args]     Run a CLI command

Commands:
  status          Show vault statistics (JSON)
  list [subject]  List memory facts, optionally filtered by subject
  search <query>  Full-text search over memory facts
  health          Show vault health summary
  doctor          Diagnose vault problems
  import <fmt>    Import from external format (khoj)
  version         Print version

Flags:
  --vault, -v <dir>   Vault directory (default: ~/modus/vault or $MODUS_VAULT_DIR)
  --help, -h          Show this help
`, version)
}

// runStatus prints vault statistics as JSON.
func runStatus(vaultDir string) {
	idx, err := index.Build(vaultDir, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "index build failed: %v\n", err)
		os.Exit(1)
	}
	v := vault.New(vaultDir, idx)
	json, err := v.StatusJSON()
	if err != nil {
		fmt.Fprintf(os.Stderr, "status failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(json)
}

// runList prints memory facts, optionally filtered by subject.
func runList(vaultDir string, subject string) {
	idx, err := index.Build(vaultDir, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "index build failed: %v\n", err)
		os.Exit(1)
	}
	v := vault.New(vaultDir, idx)
	docs, err := v.ListFacts(subject, 50)
	if err != nil {
		fmt.Fprintf(os.Stderr, "list failed: %v\n", err)
		os.Exit(1)
	}
	if subject != "" {
		fmt.Printf("%d facts for subject %q:\n", len(docs), subject)
	} else {
		fmt.Printf("%d facts:\n", len(docs))
	}
	for _, doc := range docs {
		subj := doc.Get("subject")
		pred := doc.Get("predicate")
		conf := doc.Get("confidence")
		body := strings.TrimSpace(doc.Body)
		if len(body) > 80 {
			body = body[:77] + "..."
		}
		fmt.Printf("  [%s] %s — %s: %s\n", conf, subj, pred, body)
	}
}

// runSearch performs full-text search over memory facts.
func runSearch(vaultDir string, query string) {
	idx, err := index.Build(vaultDir, "")
	if err != nil {
		fmt.Fprintf(os.Stderr, "index build failed: %v\n", err)
		os.Exit(1)
	}
	v := vault.New(vaultDir, idx)
	results, err := v.SearchFacts(query, 20)
	if err != nil {
		fmt.Fprintf(os.Stderr, "search failed: %v\n", err)
		os.Exit(1)
	}
	if len(results) == 0 {
		fmt.Printf("No results for %q\n", query)
		return
	}
	fmt.Printf("%d results for %q:\n", len(results), query)
	for _, r := range results {
		fmt.Println(r)
	}
}

// runImport dispatches to the appropriate import converter.
func runImport(vaultDir string, args []string) {
	if len(args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: modus-memory import <format> <file>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Formats:")
		fmt.Fprintln(os.Stderr, "  khoj    — Khoj AI export (ZIP or JSON)")
		os.Exit(1)
	}

	format := args[0]
	file := args[1]

	switch format {
	case "khoj":
		runImportKhoj(file, vaultDir)
	default:
		fmt.Fprintf(os.Stderr, "Unknown import format: %s\n", format)
		os.Exit(1)
	}
}

// runHealth prints vault statistics.
func runHealth(vaultDir string) {
	idx, err := index.Build(vaultDir, "")
	if err != nil {
		fmt.Printf("Vault: %s\n", vaultDir)
		fmt.Printf("Status: ERROR — %v\n", err)
		return
	}

	totalFacts, activeFacts := idx.FactCount()
	subjects, tags, entities := idx.CrossRefStats()

	fmt.Printf("modus-memory %s\n", version)
	fmt.Printf("Vault: %s\n", vaultDir)
	fmt.Printf("Documents: %d\n", idx.DocCount())
	fmt.Printf("Facts: %d total, %d active\n", totalFacts, activeFacts)
	fmt.Printf("Cross-refs: %d subjects, %d tags, %d entities\n", subjects, tags, entities)
}
