package output

import (
	"bytes"
	"strings"
	"testing"

	"github.com/personal/context-graph/pkg/schema"
)

func sampleGraph() *schema.Graph {
	return &schema.Graph{
		Version: "0.1.0",
		Root:    "/repo",
		Nodes: []*schema.Node{
			{ID: "file:a.go", Name: "a.go", Kind: schema.NodeFile, File: "a.go", Line: 1, Language: "go", Package: "."},
			{ID: "func:a.go:Hello", Name: "Hello", Kind: schema.NodeFunction, File: "a.go", Line: 3, Language: "go", Package: "."},
			{ID: "type:a.go:Greeter", Name: "Greeter", Kind: schema.NodeType, File: "a.go", Line: 7, Language: "go", Package: "."},
		},
		Edges: []*schema.Edge{
			{From: "file:a.go", To: "func:a.go:Hello", Kind: schema.EdgeExports},
			{From: "func:a.go:Hello", To: "type:a.go:Greeter", Kind: schema.EdgeUsesType},
		},
		Language: []string{"go"},
		Stats: schema.Stats{
			TotalNodes: 3, TotalEdges: 2, TotalFiles: 1,
			NodesByKind: map[string]int{"file": 1, "function": 1, "type": 1},
			EdgesByKind: map[string]int{"exports": 1, "uses_type": 1},
			NodesByLang: map[string]int{"go": 3},
		},
	}
}

func TestWriteDOTContainsCoreParts(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteDOT(&buf, sampleGraph()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()

	for _, want := range []string{
		"digraph context_graph {",
		`"file:a.go" -> "func:a.go:Hello"`,
		`"func:a.go:Hello" -> "type:a.go:Greeter"`,
		"label=\"exports\"",
		"label=\"uses_type\"",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("DOT output missing %q\n--- got ---\n%s", want, out)
		}
	}

	// Must end with closing brace
	if !strings.HasSuffix(strings.TrimRight(out, "\n"), "}") {
		t.Errorf("DOT output should end with '}'")
	}
}

func TestWriteDOTIsDeterministic(t *testing.T) {
	var a, b bytes.Buffer
	if err := WriteDOT(&a, sampleGraph()); err != nil {
		t.Fatal(err)
	}
	if err := WriteDOT(&b, sampleGraph()); err != nil {
		t.Fatal(err)
	}
	if a.String() != b.String() {
		t.Errorf("DOT output not deterministic across runs")
	}
}

func TestWriteHTMLEscapesScriptBreakout(t *testing.T) {
	g := sampleGraph()
	// Hostile node name that would close the inline <script> block.
	g.Nodes = append(g.Nodes, &schema.Node{
		ID:   "func:evil",
		Name: "</script><script>alert(1)</script>",
		Kind: schema.NodeFunction,
		File: "evil.go",
	})

	var buf bytes.Buffer
	if err := WriteHTML(&buf, g); err != nil {
		t.Fatal(err)
	}

	// Isolate the inline JSON literal: it lives between `const data = ` and
	// the trailing `;` on the same line. Anything inside that span must not
	// contain a raw </script> sequence.
	body := buf.String()
	dataIdx := strings.Index(body, "const data = ")
	if dataIdx < 0 {
		t.Fatal("HTML missing inline `const data = ` literal")
	}
	rest := body[dataIdx+len("const data = "):]
	semiIdx := strings.Index(rest, ";\n")
	if semiIdx < 0 {
		t.Fatal("HTML missing terminator after inline data literal")
	}
	jsonLiteral := rest[:semiIdx]

	if strings.Contains(jsonLiteral, "</script>") {
		t.Errorf("inline JSON contains raw </script>; would break out of <script> block:\n%s", jsonLiteral)
	}
}

func TestWriteClaudeMDStructure(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteClaudeMD(&buf, sampleGraph()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()

	for _, want := range []string{
		"# Code Navigation Graph",
		"`Hello`",
		"`Greeter`",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Markdown output missing %q", want)
		}
	}
}
