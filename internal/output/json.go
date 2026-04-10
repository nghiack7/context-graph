// Package output provides graph serialization in multiple formats.
package output

import (
	"encoding/json"
	"io"

	"github.com/personal/context-graph/pkg/schema"
)

// WriteJSON writes the graph as pretty-printed JSON.
func WriteJSON(w io.Writer, g *schema.Graph) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(g)
}
