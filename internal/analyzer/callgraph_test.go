package analyzer

import (
	"testing"

	"github.com/personal/context-graph/internal/graph"
	"github.com/personal/context-graph/pkg/schema"
)

func TestFindContainingFunc(t *testing.T) {
	funcs := []funcRange{
		{id: "func:f.go:A", line: 5},
		{id: "func:f.go:B", line: 20},
		{id: "func:f.go:C", line: 50},
	}

	cases := []struct {
		line int
		want string
	}{
		{1, ""},      // before any function
		{4, ""},      // before A
		{5, "func:f.go:A"},
		{10, "func:f.go:A"},
		{20, "func:f.go:B"},
		{49, "func:f.go:B"},
		{50, "func:f.go:C"},
		{1000, "func:f.go:C"},
	}
	for _, c := range cases {
		if got := findContainingFunc(funcs, c.line); got != c.want {
			t.Errorf("findContainingFunc(line=%d) = %q, want %q", c.line, got, c.want)
		}
	}

	if got := findContainingFunc(nil, 10); got != "" {
		t.Errorf("empty funcs should return empty, got %q", got)
	}
}

func TestCallGraphBuilderEmitsCallEdges(t *testing.T) {
	g := graph.New()
	g.AddNode(&schema.Node{ID: "func:foo.go:Caller", Name: "Caller", Kind: schema.NodeFunction, File: "foo.go", Line: 1})
	g.AddNode(&schema.Node{ID: "func:foo.go:Helper", Name: "Helper", Kind: schema.NodeFunction, File: "foo.go", Line: 5})
	g.AddNode(&schema.Node{ID: "func:foo.go:Other", Name: "Other", Kind: schema.NodeFunction, File: "foo.go", Line: 9})

	content := `func Caller() {
    if x := 1; x > 0 {
        Helper()
    }
}
func Helper() {
    Other()
}
func Other() {}`

	cb := NewCallGraphBuilder(g)
	cb.Build(map[string]string{"foo.go": content})

	calls := map[[2]string]bool{}
	for _, e := range g.Edges() {
		if e.Kind == schema.EdgeCalls {
			calls[[2]string{e.From, e.To}] = true
		}
	}

	wantCalls := [][2]string{
		{"func:foo.go:Caller", "func:foo.go:Helper"},
		{"func:foo.go:Helper", "func:foo.go:Other"},
	}
	for _, w := range wantCalls {
		if !calls[w] {
			t.Errorf("missing call edge %s -> %s; got %v", w[0], w[1], calls)
		}
	}
}

func TestCallGraphIgnoresKeywords(t *testing.T) {
	g := graph.New()
	g.AddNode(&schema.Node{ID: "func:f.go:Run", Name: "Run", Kind: schema.NodeFunction, File: "f.go", Line: 1})

	content := `func Run() {
    if true {
        for i := 0; i < 10; i++ {
            len(s)
            make(map[string]int)
        }
    }
}`

	cb := NewCallGraphBuilder(g)
	cb.Build(map[string]string{"f.go": content})

	for _, e := range g.Edges() {
		if e.Kind == schema.EdgeCalls {
			t.Errorf("keyword-only call should not produce edge: %v", e)
		}
	}
}

func TestCallGraphSkipsSelfRecursion(t *testing.T) {
	g := graph.New()
	g.AddNode(&schema.Node{ID: "func:f.go:Recurse", Name: "Recurse", Kind: schema.NodeFunction, File: "f.go", Line: 1})

	content := `func Recurse(n int) int {
    if n == 0 { return 0 }
    return Recurse(n - 1)
}`

	cb := NewCallGraphBuilder(g)
	cb.Build(map[string]string{"f.go": content})

	for _, e := range g.Edges() {
		if e.Kind == schema.EdgeCalls && e.From == e.To {
			t.Errorf("self-recursion should not emit a self-call edge: %v", e)
		}
	}
}
