package tracker

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/graph"
)

// Tracker is the main interface for tracking data provenance
type Tracker struct {
	graph *graph.ProvenanceGraph
}

// New creates a new Tracker instance
func New() *Tracker {
	return &Tracker{
		graph: graph.NewProvenanceGraph(),
	}
}

// NewWithGraph creates a new Tracker instance with an existing graph
func NewWithGraph(g *graph.ProvenanceGraph) *Tracker {
	return &Tracker{
		graph: g,
	}
}

// RegisterSource registers a new data source in the provenance graph
func (t *Tracker) RegisterSource(name string, metadata map[string]interface{}) string {
	node := graph.NewNode(graph.NodeTypeSource, name, "", metadata)
	t.graph.AddNode(node)
	return node.ID
}

// TrackTransformation records a data transformation operation in the provenance graph
func (t *Tracker) TrackTransformation(operation graph.OperationType, parentIDs []string, metadata map[string]interface{}) string {
	// Create a transformation node
	node := graph.NewNode(graph.NodeTypeTransformation, string(operation), operation, metadata)
	t.graph.AddNode(node)

	// Create edges from parent nodes to this transformation
	for _, parentID := range parentIDs {
		if _, exists := t.graph.GetNode(parentID); exists {
			edge := graph.NewEdge(parentID, node.ID, nil)
			t.graph.AddEdge(edge)
		}
	}

	return node.ID
}

// RegisterOutput registers a data output in the provenance graph
func (t *Tracker) RegisterOutput(name string, parentID string, metadata map[string]interface{}) string {
	// Create an output node
	node := graph.NewNode(graph.NodeTypeOutput, name, "", metadata)
	t.graph.AddNode(node)

	// Create an edge from the parent node to this output
	if _, exists := t.graph.GetNode(parentID); exists {
		edge := graph.NewEdge(parentID, node.ID, nil)
		t.graph.AddEdge(edge)
	}

	return node.ID
}

// GetNodeLineage returns the complete lineage (ancestors) of a node
func (t *Tracker) GetNodeLineage(nodeID string) ([]*graph.Node, error) {
	node, exists := t.graph.GetNode(nodeID)
	if !exists {
		return nil, fmt.Errorf("node with ID %s not found", nodeID)
	}

	// Use a map to avoid duplicate nodes in the lineage
	lineageMap := make(map[string]*graph.Node)
	lineageMap[node.ID] = node

	// Recursively find all ancestors
	t.findAncestors(node.ID, lineageMap)

	// Convert map to slice
	lineage := make([]*graph.Node, 0, len(lineageMap))
	for _, n := range lineageMap {
		lineage = append(lineage, n)
	}

	return lineage, nil
}

// findAncestors recursively finds all ancestors of a node
func (t *Tracker) findAncestors(nodeID string, lineageMap map[string]*graph.Node) {
	parents := t.graph.GetNodeParents(nodeID)
	for _, parent := range parents {
		if _, exists := lineageMap[parent.ID]; !exists {
			lineageMap[parent.ID] = parent
			t.findAncestors(parent.ID, lineageMap)
		}
	}
}

// GetNodeImpact returns all nodes that are affected by a given node
func (t *Tracker) GetNodeImpact(nodeID string) ([]*graph.Node, error) {
	node, exists := t.graph.GetNode(nodeID)
	if !exists {
		return nil, fmt.Errorf("node with ID %s not found", nodeID)
	}

	// Use a map to avoid duplicate nodes in the impact
	impactMap := make(map[string]*graph.Node)
	impactMap[node.ID] = node

	// Recursively find all descendants
	t.findDescendants(node.ID, impactMap)

	// Convert map to slice
	impact := make([]*graph.Node, 0, len(impactMap))
	for _, n := range impactMap {
		impact = append(impact, n)
	}

	return impact, nil
}

// findDescendants recursively finds all descendants of a node
func (t *Tracker) findDescendants(nodeID string, impactMap map[string]*graph.Node) {
	children := t.graph.GetNodeChildren(nodeID)
	for _, child := range children {
		if _, exists := impactMap[child.ID]; !exists {
			impactMap[child.ID] = child
			t.findDescendants(child.ID, impactMap)
		}
	}
}

// ExportGraph exports the provenance graph to a JSON file
func (t *Tracker) ExportGraph(filePath string) error {
	data, err := json.MarshalIndent(t.graph, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal graph: %w", err)
	}

	err = os.WriteFile(filePath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write graph to file: %w", err)
	}

	return nil
}

// ImportGraph imports a provenance graph from a JSON file
func (t *Tracker) ImportGraph(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read graph from file: %w", err)
	}

	var g graph.ProvenanceGraph
	err = json.Unmarshal(data, &g)
	if err != nil {
		return fmt.Errorf("failed to unmarshal graph: %w", err)
	}

	t.graph = &g
	return nil
}

// GetGraph returns the current provenance graph
func (t *Tracker) GetGraph() *graph.ProvenanceGraph {
	return t.graph
}

// AddMetadataToNode adds or updates metadata for a node
func (t *Tracker) AddMetadataToNode(nodeID string, metadata map[string]interface{}) error {
	node, exists := t.graph.GetNode(nodeID)
	if !exists {
		return fmt.Errorf("node with ID %s not found", nodeID)
	}

	if node.Metadata == nil {
		node.Metadata = make(map[string]interface{})
	}

	// Add or update metadata
	for k, v := range metadata {
		node.Metadata[k] = v
	}

	node.UpdatedAt = time.Now()
	return nil
}

// AddMetadataToEdge adds or updates metadata for an edge
func (t *Tracker) AddMetadataToEdge(edgeID string, metadata map[string]interface{}) error {
	edge, exists := t.graph.GetEdge(edgeID)
	if !exists {
		return fmt.Errorf("edge with ID %s not found", edgeID)
	}

	if edge.Metadata == nil {
		edge.Metadata = make(map[string]interface{})
	}

	// Add or update metadata
	for k, v := range metadata {
		edge.Metadata[k] = v
	}

	return nil
}
