package storage

import (
	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/graph"
)

// Storage defines the interface for storing and retrieving provenance data
type Storage interface {
	// SaveGraph saves the entire provenance graph
	SaveGraph(graph *graph.ProvenanceGraph) error

	// LoadGraph loads the entire provenance graph
	LoadGraph() (*graph.ProvenanceGraph, error)

	// SaveNode saves a single node
	SaveNode(node *graph.Node) error

	// LoadNode loads a single node by ID
	LoadNode(id string) (*graph.Node, error)

	// SaveEdge saves a single edge
	SaveEdge(edge *graph.Edge) error

	// LoadEdge loads a single edge by ID
	LoadEdge(id string) (*graph.Edge, error)

	// FindNodesByType finds nodes by their type
	FindNodesByType(nodeType graph.NodeType) ([]*graph.Node, error)

	// FindNodesByOperation finds nodes by their operation type
	FindNodesByOperation(operation graph.OperationType) ([]*graph.Node, error)

	// FindEdgesBySource finds edges by their source node ID
	FindEdgesBySource(sourceID string) ([]*graph.Edge, error)

	// FindEdgesByTarget finds edges by their target node ID
	FindEdgesByTarget(targetID string) ([]*graph.Edge, error)

	// Close closes the storage connection
	Close() error
}
