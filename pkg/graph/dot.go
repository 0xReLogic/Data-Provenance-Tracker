package graph

import (
	"sort"
	"strings"
)

// ExportDOT generates a Graphviz DOT representation of the provenance graph.
// The output uses node IDs as identifiers and includes human-friendly labels
// with name, type, and operation (if any).
func ExportDOT(g *ProvenanceGraph) string {
	if g == nil {
		return "digraph G {}\n"
	}

	var b strings.Builder
	b.WriteString("digraph G {\n")
	b.WriteString("  rankdir=LR;\n")
	b.WriteString("  node [shape=box, fontsize=10];\n")

	// Stable order for deterministic output
	nodeIDs := make([]string, 0, len(g.Nodes))
	for id := range g.Nodes {
		nodeIDs = append(nodeIDs, id)
	}
	sort.Strings(nodeIDs)

	edgeIDs := make([]string, 0, len(g.Edges))
	for id := range g.Edges {
		edgeIDs = append(edgeIDs, id)
	}
	sort.Strings(edgeIDs)

	// Nodes
	for _, id := range nodeIDs {
		n := g.Nodes[id]
		labelParts := []string{escapeDOT(n.Name)}
		labelParts = append(labelParts, "["+string(n.Type)+"]")
		if n.Operation != "" {
			labelParts = append(labelParts, "(op: "+string(n.Operation)+")")
		}
		label := strings.Join(labelParts, " ")
		b.WriteString("  \"" + escapeDOT(id) + "\" [label=\"" + label + "\"];\n")
	}

	// Edges
	for _, id := range edgeIDs {
		e := g.Edges[id]
		b.WriteString("  \"" + escapeDOT(e.SourceID) + "\" -> \"" + escapeDOT(e.TargetID) + "\";\n")
	}

	b.WriteString("}\n")
	return b.String()
}

// escapeDOT escapes quotes and backslashes for safe DOT labels/ids.
func escapeDOT(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}
