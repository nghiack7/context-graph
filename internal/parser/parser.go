// Package parser provides multi-language source code parsing using tree-sitter.
package parser

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/personal/context-graph/internal/graph"
	"github.com/personal/context-graph/pkg/schema"
)

// SupportedExtensions maps file extensions to language names.
var SupportedExtensions = map[string]string{
	".ts":  "typescript",
	".tsx": "typescript",
	".js":  "javascript",
	".jsx": "javascript",
	".go":  "go",
	".py":  "python",
	".rs":  "rust",
	// ".java" planned but not yet implemented
}

// Config controls what gets parsed.
type Config struct {
	Root         string
	Exclude      []string
	IncludeTests bool
	MaxDepth     int
	GoModule     string // auto-detected from go.mod
}

// Parser analyzes source files and builds a code graph.
type Parser struct {
	cfg      Config
	graph    *graph.Graph
	Contents map[string]string // relPath → file content (for call graph)
}

// New creates a parser with the given config.
func New(cfg Config) *Parser {
	if cfg.MaxDepth == 0 {
		cfg.MaxDepth = 50
	}
	// Auto-detect Go module path
	if cfg.GoModule == "" {
		cfg.GoModule = detectGoModule(cfg.Root)
	}
	return &Parser{
		cfg:      cfg,
		graph:    graph.New(),
		Contents: map[string]string{},
	}
}

// Parse walks the directory tree and builds the graph.
func (p *Parser) Parse() (*graph.Graph, error) {
	err := filepath.WalkDir(p.cfg.Root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable
		}

		rel, _ := filepath.Rel(p.cfg.Root, path)

		if d.IsDir() {
			if p.shouldExclude(rel) {
				return filepath.SkipDir
			}
			// Enforce MaxDepth
			if rel != "." && strings.Count(rel, string(filepath.Separator))+1 > p.cfg.MaxDepth {
				return filepath.SkipDir
			}
			return nil
		}

		ext := filepath.Ext(path)
		lang, ok := SupportedExtensions[ext]
		if !ok {
			return nil
		}

		if !p.cfg.IncludeTests && isTestFile(path, lang) {
			return nil
		}

		return p.parseFile(path, rel, lang)
	})
	if err != nil {
		return nil, err
	}

	return p.graph, nil
}

func (p *Parser) shouldExclude(rel string) bool {
	if rel == "." {
		return false
	}
	base := filepath.Base(rel)
	// Always exclude hidden dirs
	if strings.HasPrefix(base, ".") {
		return true
	}
	for _, ex := range p.cfg.Exclude {
		if base == ex || rel == ex || strings.HasPrefix(rel, ex+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func isTestFile(path, lang string) bool {
	base := filepath.Base(path)
	switch lang {
	case "go":
		return strings.HasSuffix(base, "_test.go")
	case "typescript", "javascript":
		return strings.Contains(base, ".test.") || strings.Contains(base, ".spec.") ||
			strings.Contains(path, "__tests__")
	case "python":
		return strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.py")
	case "rust":
		return strings.Contains(path, "/tests/")
	}
	return false
}

func (p *Parser) parseFile(absPath, relPath, lang string) error {
	content, err := os.ReadFile(absPath)
	if err != nil {
		return nil // skip unreadable
	}

	// Store content for call graph analysis
	p.Contents[relPath] = string(content)

	// Add file node
	fileID := "file:" + relPath
	p.graph.AddNode(&schema.Node{
		ID:       fileID,
		Name:     filepath.Base(relPath),
		Kind:     schema.NodeFile,
		File:     relPath,
		Line:     1,
		Language: lang,
		Package:  filepath.Dir(relPath),
	})

	// Add package node
	pkgPath := filepath.Dir(relPath)
	pkgID := "pkg:" + pkgPath
	if p.graph.Node(pkgID) == nil {
		p.graph.AddNode(&schema.Node{
			ID:       pkgID,
			Name:     filepath.Base(pkgPath),
			Kind:     schema.NodePackage,
			File:     pkgPath,
			Line:     0,
			Language: lang,
			Package:  pkgPath,
		})
	}

	// Parse based on language using regex-based extraction
	// (tree-sitter integration is Phase 2 — regex covers 80% of cases)
	switch lang {
	case "go":
		p.parseGo(fileID, relPath, string(content))
	case "typescript", "javascript":
		p.parseTypeScript(fileID, relPath, string(content))
	case "python":
		p.parsePython(fileID, relPath, string(content))
	case "rust":
		p.parseRust(fileID, relPath, string(content))
	}

	return nil
}

// detectGoModule reads go.mod to extract the module path.
func detectGoModule(root string) string {
	f, err := os.Open(filepath.Join(root, "go.mod"))
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module"))
		}
	}
	return ""
}
