package graph

import (
	"time"

	"github.com/google/uuid"
)

// NodeType represents the type of a node in the provenance graph
type NodeType string

const (
	// NodeTypeSource represents a data source node
	NodeTypeSource NodeType = "source"
	// NodeTypeTransformation represents a data transformation node
	NodeTypeTransformation NodeType = "transformation"
	// NodeTypeOutput represents a data output node
	NodeTypeOutput NodeType = "output"
)

// OperationType represents the type of operation performed in a transformation
type OperationType string

const (
	// OperationFilter represents a filter operation
	OperationFilter OperationType = "filter"
	// OperationJoin represents a join operation
	OperationJoin OperationType = "join"
	// OperationAggregate represents an aggregate operation
	OperationAggregate OperationType = "aggregate"
	// OperationSort represents a sort operation
	OperationSort OperationType = "sort"
	// OperationProject represents a projection operation
	OperationProject OperationType = "project"
	// OperationCustom represents a custom operation
	OperationCustom OperationType = "custom"
)

// Node represents a node in the provenance graph
type Node struct {
	ID          string                 `json:"id"`
	Type        NodeType               `json:"type"`
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Operation   OperationType          `json:"operation,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// Edge represents a directed edge in the provenance graph
type Edge struct {
	ID          string                 `json:"id"`
	SourceID    string                 `json:"source_id"`
	TargetID    string                 `json:"target_id"`
	Description string                 `json:"description,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
}

// NewNode creates a new node with a unique ID
func NewNode(nodeType NodeType, name string, operation OperationType, metadata map[string]interface{}) *Node {
	now := time.Now()
	return &Node{
		ID:        uuid.New().String(),
		Type:      nodeType,
		Name:      name,
		Operation: operation,
		Metadata:  metadata,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// NewEdge creates a new edge with a unique ID
func NewEdge(sourceID, targetID string, metadata map[string]interface{}) *Edge {
	return &Edge{
		ID:        uuid.New().String(),
		SourceID:  sourceID,
		TargetID:  targetID,
		Metadata:  metadata,
		CreatedAt: time.Now(),
	}
}

// ProvenanceGraph represents a directed acyclic graph of data provenance
type ProvenanceGraph struct {
	Nodes map[string]*Node `json:"nodes"`
	Edges map[string]*Edge `json:"edges"`
}

// NewProvenanceGraph creates a new empty provenance graph
func NewProvenanceGraph() *ProvenanceGraph {
	return &ProvenanceGraph{
		Nodes: make(map[string]*Node),
		Edges: make(map[string]*Edge),
	}
}

// AddNode adds a node to the graph
func (g *ProvenanceGraph) AddNode(node *Node) {
	g.Nodes[node.ID] = node
}

// AddEdge adds an edge to the graph
func (g *ProvenanceGraph) AddEdge(edge *Edge) {
	g.Edges[edge.ID] = edge
}

// GetNode returns a node by ID
func (g *ProvenanceGraph) GetNode(id string) (*Node, bool) {
	node, exists := g.Nodes[id]
	return node, exists
}

// GetEdge returns an edge by ID
func (g *ProvenanceGraph) GetEdge(id string) (*Edge, bool) {
	edge, exists := g.Edges[id]
	return edge, exists
}

// GetNodeParents returns all parent nodes of a given node
func (g *ProvenanceGraph) GetNodeParents(nodeID string) []*Node {
	var parents []*Node
	for _, edge := range g.Edges {
		if edge.TargetID == nodeID {
			if parent, exists := g.Nodes[edge.SourceID]; exists {
				parents = append(parents, parent)
			}
		}
	}
	return parents
}

// GetNodeChildren returns all child nodes of a given node
func (g *ProvenanceGraph) GetNodeChildren(nodeID string) []*Node {
	var children []*Node
	for _, edge := range g.Edges {
		if edge.SourceID == nodeID {
			if child, exists := g.Nodes[edge.TargetID]; exists {
				children = append(children, child)
			}
		}
	}
	return children
}
