// Package analyzer provides advanced graph analysis: call graphs, dead code, clustering.
package analyzer

import (
	"regexp"
	"sort"
	"strings"

	"github.com/personal/context-graph/internal/graph"
	"github.com/personal/context-graph/pkg/schema"
)

// CallGraphBuilder extracts function-to-function call edges by scanning function bodies.
type CallGraphBuilder struct {
	graph     *graph.Graph
	funcNames map[string]string // name → nodeID (for same-file functions only)
}

// NewCallGraphBuilder creates a builder that enriches an existing graph with call edges.
func NewCallGraphBuilder(g *graph.Graph) *CallGraphBuilder {
	return &CallGraphBuilder{graph: g, funcNames: map[string]string{}}
}

var callPattern = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*\(`)

// ignoredCalls are common language keywords/builtins that look like function calls.
var ignoredCalls = map[string]bool{
	// Go
	"if": true, "for": true, "switch": true, "select": true, "go": true,
	"defer": true, "return": true, "range": true, "case": true,
	"make": true, "new": true, "len": true, "cap": true, "append": true,
	"copy": true, "delete": true, "close": true, "panic": true, "recover": true,
	"print": true, "println": true, "string": true, "int": true, "int64": true,
	"float64": true, "bool": true, "byte": true, "error": true, "nil": true,
	"true": true, "false": true, "var": true, "const": true, "func": true,
	// JS/TS
	"require": true, "import": true, "export": true, "typeof": true,
	"instanceof": true, "catch": true, "throw": true, "async": true,
	"await": true, "console": true, "Promise": true, "Array": true,
	"Object": true, "String": true, "Number": true, "Boolean": true,
	"Map": true, "Set": true, "JSON": true, "Math": true,
	"setTimeout": true, "setInterval": true, "clearTimeout": true,
	"Date": true, "RegExp": true, "Error": true, "undefined": true,
	// Python
	"def": true, "class": true, "lambda": true, "pass": true,
	"raise": true, "yield": true, "assert": true, "with": true,
	"type": true, "list": true, "dict": true, "set": true, "tuple": true,
	"str": true, "super": true, "self": true, "None": true,
}

type funcRange struct {
	id   string
	line int
}

// Build scans all file contents and adds call edges to the graph.
//
// Files are processed in lexicographic order so the resulting edge slice is
// deterministic across runs (important for diffable JSON output and for
// reproducible test fixtures).
func (cb *CallGraphBuilder) Build(files map[string]string) {
	fileFuncs := cb.buildFileFuncMap()

	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	for _, relPath := range paths {
		cb.analyzeFileCalls(relPath, files[relPath], fileFuncs)
	}
}

func (cb *CallGraphBuilder) buildFileFuncMap() map[string][]funcRange {
	result := map[string][]funcRange{}
	for _, n := range cb.graph.Nodes() {
		if n.Kind == schema.NodeFunction {
			result[n.File] = append(result[n.File], funcRange{
				id:   n.ID,
				line: n.Line,
			})
		}
	}
	// Sort by line number (ascending) so binary search works
	for k := range result {
		sort.Slice(result[k], func(i, j int) bool {
			return result[k][i].line < result[k][j].line
		})
	}
	return result
}

// findContainingFunc returns the nearest preceding function for a given line.
// Uses binary search on sorted func ranges.
func findContainingFunc(funcs []funcRange, lineNo int) string {
	if len(funcs) == 0 {
		return ""
	}
	// Binary search: find the last func whose line <= lineNo
	lo, hi := 0, len(funcs)-1
	result := -1
	for lo <= hi {
		mid := (lo + hi) / 2
		if funcs[mid].line <= lineNo {
			result = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	if result < 0 {
		return ""
	}
	return funcs[result].id
}

func (cb *CallGraphBuilder) analyzeFileCalls(relPath, content string, fileFuncs map[string][]funcRange) {
	lines := strings.Split(content, "\n")
	funcs := fileFuncs[relPath]
	if len(funcs) == 0 {
		return
	}

	// Build file-scoped function name lookup (only match functions in THIS file)
	localFuncs := map[string]string{}
	for _, f := range funcs {
		// Extract short name from ID: "func:path:Name" → "Name"
		parts := strings.Split(f.id, ":")
		if len(parts) >= 3 {
			name := parts[len(parts)-1]
			localFuncs[name] = f.id
			// Also handle "Receiver.Method" → "Method"
			dotParts := strings.Split(name, ".")
			if len(dotParts) == 2 {
				localFuncs[dotParts[1]] = f.id
			}
		}
	}

	// Track seen edges to deduplicate
	seen := map[[2]string]bool{}

	for lineNum, line := range lines {
		lineNo := lineNum + 1

		callerID := findContainingFunc(funcs, lineNo)
		if callerID == "" {
			continue
		}

		for _, m := range callPattern.FindAllStringSubmatch(line, -1) {
			callName := m[1]
			if ignoredCalls[callName] {
				continue
			}

			targetID, ok := localFuncs[callName]
			if !ok {
				continue
			}
			if targetID == callerID {
				continue
			}

			key := [2]string{callerID, targetID}
			if seen[key] {
				continue
			}
			seen[key] = true

			cb.graph.AddEdge(&schema.Edge{
				From: callerID,
				To:   targetID,
				Kind: schema.EdgeCalls,
			})
		}
	}
}
