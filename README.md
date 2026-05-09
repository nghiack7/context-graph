# context-graph

Build a navigable code knowledge graph from any codebase. Designed for AI coding assistants (Claude, Copilot, Cursor, etc.) to reduce context lookup from O(n) grep scans to O(1) graph traversal.

## Problem

AI coding assistants waste tokens grepping and reading files to understand code structure. A medium project needs 5-10 grep calls (~2k tokens each) just to find the right function. Multiply by every question.

## Solution

```
context-graph analyze .    # Parse codebase → build graph
context-graph index        # Generate compact navigation index for CLAUDE.md
context-graph dead         # Find isolated/dead nodes
context-graph path A B     # Shortest dependency path between two nodes
context-graph serve        # Interactive graph visualization (browser)
```

**One-time analysis, persistent graph.** AI reads the index (~500 lines) → navigates directly to file:line. No more guessing.

## Install

### npm (recommended for JS/TS projects)

```bash
npm install -g context-graph
```

### Go

```bash
go install github.com/personal/context-graph/cmd/context-graph@latest
```

### From source

```bash
git clone https://github.com/personal/context-graph.git
cd context-graph
make build
```

## Supported Languages

| Language   | Parser | Status  |
|------------|--------|---------|
| TypeScript | regex  | MVP     |
| JavaScript | regex  | MVP     |
| Go         | regex  | MVP     |
| Python     | regex  | MVP     |
| Rust       | regex  | MVP     |
| Java       | regex  | Planned |

> The MVP parsers are intentionally regex-based. They cover ~80% of common
> declarations with zero CGO dependency. A tree-sitter backend is planned for
> Phase 3.

## How It Works

```
Source Code → tree-sitter AST → Extract nodes (functions, types, exports)
                                        ↓
                              Extract edges (imports, calls, type refs)
                                        ↓
                              Build directed graph
                                        ↓
                    ┌───────────┬──────────┬──────────┐
                    ↓           ↓          ↓          ↓
              JSON graph   MD index   HTML viz   Dead nodes
              (machine)    (CLAUDE.md) (browser)  (cleanup)
```

### Node Types

- `function` — named function/method declarations
- `type` — struct, interface, type alias, class
- `export` — module exports
- `file` — file-level module node
- `package` — directory/package grouping

### Edge Types

- `imports` — file A imports from file B
- `calls` — function A calls function B
- `implements` — type A implements interface B
- `uses_type` — function/type references another type
- `exports` — file exports a symbol

## Usage with Claude Code

### 1. Generate the index

```bash
context-graph analyze . --output .context-graph/
context-graph index --format claude-md > .context-graph/NAV.md
```

### 2. Reference in CLAUDE.md

```markdown
## Navigation

Code graph index: `.context-graph/NAV.md`
Full graph: `.context-graph/graph.json`

When looking for a function or type, read NAV.md first instead of grepping.
```

### 3. Find dead code

```bash
context-graph dead
# Output:
# DEAD: internal/legacy/oldHelper (function) — no incoming edges
# DEAD: pkg/types/DeprecatedConfig (type) — no incoming edges
# ISOLATED: internal/orphan/ (package) — no connections to main graph
```

## Graph Visualization

```bash
context-graph serve --port 3333
# Opens interactive graph in browser
# - Zoom, pan, search nodes
# - Click node → see connections
# - Color by: package, node type, connectivity
# - Filter dead nodes
```

## Output Formats

| Format   | Flag                  | Use case                            |
|----------|-----------------------|-------------------------------------|
| JSON     | `--format json`       | Machine consumption, custom tooling |
| Markdown | `--format claude-md`  | CLAUDE.md navigation index          |
| DOT      | `--format dot`        | Graphviz rendering                  |
| HTML     | `context-graph serve` | Interactive browser visualization   |

### Rendering DOT to SVG

```bash
context-graph analyze --format dot .
dot -Tsvg .context-graph/graph.dot -o graph.svg
# or for a tighter layout on large graphs:
sfdp -Tsvg -Goverlap=prism .context-graph/graph.dot -o graph.svg
```

## Configuration

`.context-graph.yml`:

```yaml
# Directories to exclude
exclude:
  - node_modules
  - vendor
  - .git
  - dist
  - build

# Languages to parse (empty = auto-detect)
languages: []

# Max depth for call graph analysis
max_depth: 10

# Include test files in graph
include_tests: false
```

## Architecture

```
cmd/context-graph/     CLI entrypoint
internal/
  parser/              tree-sitter language parsers
  graph/               Graph data structure + algorithms
  analyzer/            Dead node detection, path finding, clustering
  output/              Formatters (JSON, Markdown, DOT, HTML)
  config/              Config loading
pkg/
  schema/              Public types (Node, Edge, Graph)
npm/                   npm wrapper (downloads Go binary)
```

## Contributing

1. Fork the repo
2. Create feature branch
3. `make test && make lint`
4. PR with description of what and why

## License

MIT
