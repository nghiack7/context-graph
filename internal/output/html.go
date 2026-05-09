package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"

	"github.com/personal/context-graph/pkg/schema"
)

// WriteHTML writes an interactive graph visualization using D3.js force layout.
func WriteHTML(w io.Writer, g *schema.Graph) error {
	graphJSON, err := json.Marshal(g)
	if err != nil {
		return err
	}

	// Escape sequences that would otherwise terminate the inline <script> block
	// (or be interpreted as a comment) if a node name happens to contain them.
	escaped := bytes.ReplaceAll(graphJSON, []byte("</"), []byte(`<\/`))
	escaped = bytes.ReplaceAll(escaped, []byte("<!--"), []byte(`<\!--`))

	fmt.Fprintf(w, htmlTemplate, string(escaped))
	return nil
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>context-graph</title>
<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body { background: #0d1117; color: #c9d1d9; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", monospace; overflow: hidden; }
#app { width: 100vw; height: 100vh; position: relative; }
svg { width: 100%%; height: 100%%; }
.node circle { cursor: pointer; stroke-width: 2; }
.node text { font-size: 11px; fill: #c9d1d9; pointer-events: none; }
.link { stroke-opacity: 0.3; }
.link:hover { stroke-opacity: 0.8; }
#search { position: absolute; top: 16px; left: 16px; padding: 8px 14px; background: #161b22; border: 1px solid #30363d; color: #c9d1d9; border-radius: 6px; font-size: 14px; width: 300px; outline: none; }
#search:focus { border-color: #58a6ff; }
#info { position: absolute; top: 16px; right: 16px; padding: 12px 16px; background: #161b22; border: 1px solid #30363d; border-radius: 8px; font-size: 12px; max-width: 350px; display: none; }
#info h3 { color: #58a6ff; margin-bottom: 6px; }
#info .meta { color: #8b949e; }
#stats { position: absolute; bottom: 16px; left: 16px; font-size: 12px; color: #8b949e; }
.legend { position: absolute; bottom: 16px; right: 16px; font-size: 11px; }
.legend span { margin-left: 12px; }
.legend .dot { display: inline-block; width: 10px; height: 10px; border-radius: 50%%; margin-right: 4px; vertical-align: middle; }
</style>
</head>
<body>
<div id="app">
  <input id="search" placeholder="Search nodes..." autocomplete="off" />
  <div id="info"></div>
  <div id="stats"></div>
  <div class="legend">
    <span><span class="dot" style="background:#58a6ff"></span>function</span>
    <span><span class="dot" style="background:#f97583"></span>type</span>
    <span><span class="dot" style="background:#d2a8ff"></span>file</span>
    <span><span class="dot" style="background:#56d364"></span>variable</span>
    <span><span class="dot" style="background:#e3b341"></span>package</span>
  </div>
  <svg></svg>
</div>
<script src="https://d3js.org/d3.v7.min.js"></script>
<script>
const data = %s;

const colorMap = { function: '#58a6ff', type: '#f97583', file: '#d2a8ff', variable: '#56d364', package: '#e3b341', export: '#79c0ff' };
const sizeMap = { package: 8, file: 6, function: 5, type: 5, variable: 4, export: 4 };

const width = window.innerWidth;
const height = window.innerHeight;

const svg = d3.select('svg');
const g = svg.append('g');

// Zoom
svg.call(d3.zoom().scaleExtent([0.1, 8]).on('zoom', (e) => g.attr('transform', e.transform)));

// Build node/edge maps
const nodeMap = {};
data.nodes.forEach(n => { nodeMap[n.id] = n; });

const links = data.edges.filter(e => nodeMap[e.from] && nodeMap[e.to]).map(e => ({
  source: e.from, target: e.to, kind: e.kind
}));

const simulation = d3.forceSimulation(data.nodes)
  .force('link', d3.forceLink(links).id(d => d.id).distance(80))
  .force('charge', d3.forceManyBody().strength(-120))
  .force('center', d3.forceCenter(width / 2, height / 2))
  .force('collision', d3.forceCollide(20));

const link = g.append('g').selectAll('line').data(links).join('line')
  .attr('class', 'link')
  .attr('stroke', '#30363d')
  .attr('stroke-width', 1);

const node = g.append('g').selectAll('g').data(data.nodes).join('g')
  .attr('class', 'node')
  .call(d3.drag().on('start', dragStart).on('drag', dragged).on('end', dragEnd));

node.append('circle')
  .attr('r', d => sizeMap[d.kind] || 4)
  .attr('fill', d => colorMap[d.kind] || '#8b949e')
  .attr('stroke', d => d3.color(colorMap[d.kind] || '#8b949e').darker(0.5));

node.append('text')
  .text(d => d.name)
  .attr('dx', 12).attr('dy', 4)
  .style('display', d => (d.kind === 'file' || d.kind === 'package') ? 'none' : 'block');

simulation.on('tick', () => {
  link.attr('x1', d => d.source.x).attr('y1', d => d.source.y)
      .attr('x2', d => d.target.x).attr('y2', d => d.target.y);
  node.attr('transform', d => 'translate(' + d.x + ',' + d.y + ')');
});

// Click to show info
node.on('click', (event, d) => {
  const info = document.getElementById('info');
  const inEdges = data.edges.filter(e => e.to === d.id);
  const outEdges = data.edges.filter(e => e.from === d.id);
  info.innerHTML = '<h3>' + d.name + '</h3>' +
    '<div class="meta">' + d.kind + ' | ' + d.file + ':' + d.line + '</div>' +
    '<div style="margin-top:8px"><b>' + inEdges.length + '</b> inbound | <b>' + outEdges.length + '</b> outbound</div>' +
    (inEdges.length > 0 ? '<div style="margin-top:4px;color:#8b949e">From: ' + inEdges.slice(0,10).map(e => e.from.split(':').pop()).join(', ') + '</div>' : '') +
    (outEdges.length > 0 ? '<div style="margin-top:4px;color:#8b949e">To: ' + outEdges.slice(0,10).map(e => e.to.split(':').pop()).join(', ') + '</div>' : '');
  info.style.display = 'block';
});

// Search
document.getElementById('search').addEventListener('input', function() {
  const q = this.value.toLowerCase();
  node.style('opacity', d => !q || d.name.toLowerCase().includes(q) || d.file.toLowerCase().includes(q) ? 1 : 0.1);
  link.style('opacity', !q ? 0.3 : 0.05);
});

// Stats
document.getElementById('stats').textContent = data.stats.total_nodes + ' nodes | ' + data.stats.total_edges + ' edges | ' + data.stats.dead_nodes + ' dead';

function dragStart(event, d) { if (!event.active) simulation.alphaTarget(0.3).restart(); d.fx = d.x; d.fy = d.y; }
function dragged(event, d) { d.fx = event.x; d.fy = event.y; }
function dragEnd(event, d) { if (!event.active) simulation.alphaTarget(0); d.fx = null; d.fy = null; }
</script>
</body>
</html>`
