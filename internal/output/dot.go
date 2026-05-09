package output

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/personal/context-graph/pkg/schema"
)

// WriteDOT writes the graph in Graphviz DOT format.
//
// Render with:  dot -Tsvg graph.dot -o graph.svg
//
// Files and packages are clustered by directory. Edges are styled by kind:
//   - imports     dashed grey
//   - calls       solid blue
//   - exports     dotted green
//   - implements  bold purple
//   - uses_type   solid orange
func WriteDOT(w io.Writer, g *schema.Graph) error {
	fmt.Fprintln(w, "digraph context_graph {")
	fmt.Fprintln(w, `  rankdir=LR;`)
	fmt.Fprintln(w, `  graph [bgcolor="#0d1117", fontname="Helvetica", fontcolor="#c9d1d9"];`)
	fmt.Fprintln(w, `  node  [shape=box, style="rounded,filled", fontname="Helvetica", fontsize=10, color="#30363d", fontcolor="#c9d1d9"];`)
	fmt.Fprintln(w, `  edge  [color="#484f58", fontname="Helvetica", fontsize=8];`)
	fmt.Fprintln(w)

	// Group nodes by package so the layout has visible structure.
	byPkg := map[string][]*schema.Node{}
	for _, n := range g.Nodes {
		pkg := n.Package
		if pkg == "" {
			pkg = "(root)"
		}
		byPkg[pkg] = append(byPkg[pkg], n)
	}

	pkgs := make([]string, 0, len(byPkg))
	for p := range byPkg {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)

	for i, pkg := range pkgs {
		nodes := byPkg[pkg]
		sort.Slice(nodes, func(a, b int) bool { return nodes[a].ID < nodes[b].ID })

		fmt.Fprintf(w, "  subgraph cluster_%d {\n", i)
		fmt.Fprintf(w, "    label=%q;\n", pkg)
		fmt.Fprintln(w, `    style="rounded,dashed"; color="#30363d"; fontcolor="#8b949e";`)
		for _, n := range nodes {
			fmt.Fprintf(w, "    %q [label=%q, fillcolor=%q];\n",
				n.ID, dotNodeLabel(n), dotKindColor(n.Kind))
		}
		fmt.Fprintln(w, "  }")
	}
	fmt.Fprintln(w)

	// Stable edge order so output diffs cleanly.
	edges := make([]*schema.Edge, len(g.Edges))
	copy(edges, g.Edges)
	sort.SliceStable(edges, func(i, j int) bool {
		if edges[i].From != edges[j].From {
			return edges[i].From < edges[j].From
		}
		if edges[i].To != edges[j].To {
			return edges[i].To < edges[j].To
		}
		return edges[i].Kind < edges[j].Kind
	})

	for _, e := range edges {
		style, color := dotEdgeStyle(e.Kind)
		fmt.Fprintf(w, "  %q -> %q [style=%s, color=%q, label=%q];\n",
			e.From, e.To, style, color, e.Kind)
	}

	fmt.Fprintln(w, "}")
	return nil
}

func dotNodeLabel(n *schema.Node) string {
	// Show kind + name. File/package nodes get just the name.
	if n.Kind == schema.NodeFile || n.Kind == schema.NodePackage {
		return strings.ReplaceAll(n.Name, `"`, `\"`)
	}
	return strings.ReplaceAll(string(n.Kind)+" "+n.Name, `"`, `\"`)
}

func dotKindColor(k schema.NodeKind) string {
	switch k {
	case schema.NodeFunction:
		return "#1f6feb"
	case schema.NodeType:
		return "#f97583"
	case schema.NodeFile:
		return "#6e40c9"
	case schema.NodeVariable:
		return "#238636"
	case schema.NodePackage:
		return "#9e6a03"
	case schema.NodeExport:
		return "#1158c7"
	default:
		return "#484f58"
	}
}

func dotEdgeStyle(k schema.EdgeKind) (style, color string) {
	switch k {
	case schema.EdgeImports:
		return "dashed", "#8b949e"
	case schema.EdgeCalls:
		return "solid", "#58a6ff"
	case schema.EdgeExports:
		return "dotted", "#56d364"
	case schema.EdgeImplements:
		return "bold", "#d2a8ff"
	case schema.EdgeUsesType:
		return "solid", "#f0883e"
	default:
		return "solid", "#484f58"
	}
}
