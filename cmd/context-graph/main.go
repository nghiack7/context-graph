package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/personal/context-graph/internal/analyzer"
	"github.com/personal/context-graph/internal/config"
	"github.com/personal/context-graph/internal/graph"
	"github.com/personal/context-graph/internal/output"
	"github.com/personal/context-graph/internal/parser"
	"github.com/personal/context-graph/internal/watcher"
	"github.com/personal/context-graph/pkg/schema"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:    "context-graph",
		Usage:   "Build a navigable code knowledge graph for AI assistants",
		Version: "0.1.0",
		Commands: []*cli.Command{
			analyzeCmd(),
			indexCmd(),
			deadCmd(),
			pathCmd(),
			serveCmd(),
			watchCmd(),
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func analyzeCmd() *cli.Command {
	return &cli.Command{
		Name:      "analyze",
		Usage:     "Parse codebase and build graph",
		ArgsUsage: "[directory]",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "output", Aliases: []string{"o"}, Value: ".context-graph", Usage: "Output directory"},
			&cli.StringFlag{Name: "format", Aliases: []string{"f"}, Value: "json", Usage: "Output format: json, claude-md, html, dot"},
			&cli.BoolFlag{Name: "include-tests", Usage: "Include test files"},
		},
		Action: func(c *cli.Context) error {
			root := "."
			if c.NArg() > 0 {
				root = c.Args().First()
			}
			root, _ = filepath.Abs(root)

			cfg := config.Load(root)
			cfg.IncludeTests = c.Bool("include-tests")

			return fullAnalyze(root, cfg, c.String("output"), c.String("format"))
		},
	}
}

func indexCmd() *cli.Command {
	return &cli.Command{
		Name:  "index",
		Usage: "Generate compact navigation index for CLAUDE.md",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "input", Aliases: []string{"i"}, Value: ".context-graph/graph.json", Usage: "Graph JSON file"},
			&cli.StringFlag{Name: "format", Aliases: []string{"f"}, Value: "claude-md", Usage: "Output format"},
		},
		Action: func(c *cli.Context) error {
			data, err := os.ReadFile(c.String("input"))
			if err != nil {
				return fmt.Errorf("read graph: %w (run 'context-graph analyze' first)", err)
			}
			var sg schema.Graph
			if err := jsonUnmarshal(data, &sg); err != nil {
				return err
			}

			switch c.String("format") {
			case "claude-md", "markdown", "md":
				return output.WriteClaudeMD(os.Stdout, &sg)
			case "json":
				return output.WriteJSON(os.Stdout, &sg)
			case "dot":
				return output.WriteDOT(os.Stdout, &sg)
			default:
				return fmt.Errorf("unknown format: %s", c.String("format"))
			}
		},
	}
}

func deadCmd() *cli.Command {
	return &cli.Command{
		Name:  "dead",
		Usage: "Find dead/isolated nodes with zero inbound references",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "input", Aliases: []string{"i"}, Value: ".context-graph/graph.json"},
		},
		Action: func(c *cli.Context) error {
			data, err := os.ReadFile(c.String("input"))
			if err != nil {
				return fmt.Errorf("read graph: %w (run 'context-graph analyze' first)", err)
			}
			var sg schema.Graph
			if err := jsonUnmarshal(data, &sg); err != nil {
				return err
			}

			inCount := map[string]int{}
			for _, e := range sg.Edges {
				inCount[e.To]++
			}

			dead := 0
			for _, n := range sg.Nodes {
				if n.Kind == schema.NodeFile || n.Kind == schema.NodePackage {
					continue
				}
				if inCount[n.ID] == 0 {
					fmt.Printf("DEAD: %s (%s) at %s:%d\n", n.Name, n.Kind, n.File, n.Line)
					dead++
				}
			}

			if dead == 0 {
				fmt.Println("No dead nodes found.")
			} else {
				fmt.Printf("\n%d dead nodes total.\n", dead)
			}
			return nil
		},
	}
}

func pathCmd() *cli.Command {
	return &cli.Command{
		Name:      "path",
		Usage:     "Find shortest dependency path between two nodes",
		ArgsUsage: "<from> <to>",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "input", Aliases: []string{"i"}, Value: ".context-graph/graph.json"},
		},
		Action: func(c *cli.Context) error {
			if c.NArg() < 2 {
				return fmt.Errorf("usage: context-graph path <from> <to>")
			}

			data, err := os.ReadFile(c.String("input"))
			if err != nil {
				return fmt.Errorf("read graph: %w", err)
			}
			var sg schema.Graph
			if err := jsonUnmarshal(data, &sg); err != nil {
				return err
			}

			from := c.Args().Get(0)
			to := c.Args().Get(1)

			// Fuzzy match node IDs
			fromID := fuzzyMatch(sg.Nodes, from)
			toID := fuzzyMatch(sg.Nodes, to)
			if fromID == "" {
				return fmt.Errorf("no node matching %q", from)
			}
			if toID == "" {
				return fmt.Errorf("no node matching %q", to)
			}

			// Rebuild in-memory graph for BFS
			ig := rebuildGraph(&sg)
			path := ig.ShortestPath(fromID, toID)
			if path == nil {
				fmt.Printf("No path from %s to %s\n", fromID, toID)
				return nil
			}

			fmt.Printf("Path (%d hops):\n", len(path)-1)
			for i, id := range path {
				arrow := "  "
				if i > 0 {
					arrow = "→ "
				}
				fmt.Printf("  %s%s\n", arrow, id)
			}
			return nil
		},
	}
}

func serveCmd() *cli.Command {
	return &cli.Command{
		Name:  "serve",
		Usage: "Start interactive graph visualization in browser",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "input", Aliases: []string{"i"}, Value: ".context-graph/graph.json"},
			&cli.IntFlag{Name: "port", Aliases: []string{"p"}, Value: 3333},
		},
		Action: func(c *cli.Context) error {
			data, err := os.ReadFile(c.String("input"))
			if err != nil {
				return fmt.Errorf("read graph: %w (run 'context-graph analyze' first)", err)
			}
			var sg schema.Graph
			if err := jsonUnmarshal(data, &sg); err != nil {
				return err
			}

			port := c.Int("port")
			http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				output.WriteHTML(w, &sg)
			})

			addr := fmt.Sprintf(":%d", port)
			listener, err := net.Listen("tcp", addr)
			if err != nil {
				return fmt.Errorf("listen %s: %w", addr, err)
			}
			fmt.Printf("Graph visualization: http://localhost:%d\n", port)
			return http.Serve(listener, nil)
		},
	}
}

// --- helpers ---

func buildGraph(root string, cfg config.Config) (*graph.Graph, error) {
	p := parser.New(parser.Config{
		Root:         root,
		Exclude:      cfg.Exclude,
		IncludeTests: cfg.IncludeTests,
		MaxDepth:     cfg.MaxDepth,
	})
	g, err := p.Parse()
	if err != nil {
		return nil, err
	}

	// Enrich with call graph edges
	cb := analyzer.NewCallGraphBuilder(g)
	cb.Build(p.Contents)

	return g, nil
}

func fullAnalyze(root string, cfg config.Config, outDir, format string) error {
	g, err := buildGraph(root, cfg)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	sg := g.ToSchema(root)
	return writeOutput(sg, outDir, format)
}

func watchCmd() *cli.Command {
	return &cli.Command{
		Name:  "watch",
		Usage: "Watch for file changes and auto-regenerate graph",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "output", Aliases: []string{"o"}, Value: ".context-graph"},
			&cli.StringFlag{Name: "format", Aliases: []string{"f"}, Value: "json"},
			&cli.DurationFlag{Name: "debounce", Aliases: []string{"d"}, Value: 2 * time.Second, Usage: "Debounce interval"},
			&cli.BoolFlag{Name: "include-tests"},
		},
		ArgsUsage: "[directory]",
		Action: func(c *cli.Context) error {
			root := "."
			if c.NArg() > 0 {
				root = c.Args().First()
			}
			root, _ = filepath.Abs(root)

			cfg := config.Load(root)
			cfg.IncludeTests = c.Bool("include-tests")
			outDir := c.String("output")
			format := c.String("format")

			// Initial build
			if err := fullAnalyze(root, cfg, outDir, format); err != nil {
				return err
			}

			return watcher.Watch(root, cfg.Exclude, c.Duration("debounce"), func() error {
				return fullAnalyze(root, cfg, outDir, format)
			})
		},
	}
}

func writeOutput(sg *schema.Graph, outDir, format string) error {
	// Always write JSON
	jsonPath := filepath.Join(outDir, "graph.json")
	jf, err := os.Create(jsonPath)
	if err != nil {
		return err
	}
	defer jf.Close()
	if err := output.WriteJSON(jf, sg); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Wrote %s (%d nodes, %d edges)\n", jsonPath, sg.Stats.TotalNodes, sg.Stats.TotalEdges)

	switch format {
	case "claude-md", "markdown", "md":
		mdPath := filepath.Join(outDir, "NAV.md")
		mf, err := os.Create(mdPath)
		if err != nil {
			return err
		}
		defer mf.Close()
		output.WriteClaudeMD(mf, sg)
		fmt.Fprintf(os.Stderr, "Wrote %s\n", mdPath)

	case "html":
		htmlPath := filepath.Join(outDir, "graph.html")
		hf, err := os.Create(htmlPath)
		if err != nil {
			return err
		}
		defer hf.Close()
		output.WriteHTML(hf, sg)
		fmt.Fprintf(os.Stderr, "Wrote %s\n", htmlPath)

	case "dot":
		dotPath := filepath.Join(outDir, "graph.dot")
		df, err := os.Create(dotPath)
		if err != nil {
			return err
		}
		defer df.Close()
		if err := output.WriteDOT(df, sg); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "Wrote %s\n", dotPath)
	}

	return nil
}

func fuzzyMatch(nodes []*schema.Node, query string) string {
	q := strings.ToLower(query)
	// Exact ID match
	for _, n := range nodes {
		if n.ID == query {
			return n.ID
		}
	}
	// Name match
	for _, n := range nodes {
		if strings.ToLower(n.Name) == q {
			return n.ID
		}
	}
	// Substring match
	for _, n := range nodes {
		if strings.Contains(strings.ToLower(n.ID), q) || strings.Contains(strings.ToLower(n.Name), q) {
			return n.ID
		}
	}
	return ""
}

func rebuildGraph(sg *schema.Graph) *graphForBFS {
	outbound := map[string][]*schema.Edge{}
	for _, e := range sg.Edges {
		outbound[e.From] = append(outbound[e.From], e)
	}
	return &graphForBFS{outbound: outbound}
}

type graphForBFS struct {
	outbound map[string][]*schema.Edge
}

func (g *graphForBFS) ShortestPath(srcID, dstID string) []string {
	if srcID == dstID {
		return []string{srcID}
	}
	visited := map[string]bool{srcID: true}
	parent := map[string]string{}
	queue := []string{srcID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, e := range g.outbound[cur] {
			if visited[e.To] {
				continue
			}
			parent[e.To] = cur
			if e.To == dstID {
				var path []string
				for c := dstID; c != srcID; c = parent[c] {
					path = append([]string{c}, path...)
				}
				return append([]string{srcID}, path...)
			}
			visited[e.To] = true
			queue = append(queue, e.To)
		}
	}
	return nil
}

func jsonUnmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}
