package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/graph"
)

// FileStorage implements the Storage interface using the local filesystem
type FileStorage struct {
	basePath string
	mutex    sync.RWMutex
}

// NewFileStorage creates a new FileStorage instance
func NewFileStorage(basePath string) (*FileStorage, error) {
	// Create the base directory if it doesn't exist
	err := os.MkdirAll(basePath, 0755)
	if err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	// Create subdirectories for nodes and edges
	err = os.MkdirAll(filepath.Join(basePath, "nodes"), 0755)
	if err != nil {
		return nil, fmt.Errorf("failed to create nodes directory: %w", err)
	}

	err = os.MkdirAll(filepath.Join(basePath, "edges"), 0755)
	if err != nil {
		return nil, fmt.Errorf("failed to create edges directory: %w", err)
	}

	return &FileStorage{
		basePath: basePath,
	}, nil
}

// SaveGraph saves the entire provenance graph
func (s *FileStorage) SaveGraph(g *graph.ProvenanceGraph) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Save the graph metadata
	graphPath := filepath.Join(s.basePath, "graph.json")
	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal graph: %w", err)
	}

	err = os.WriteFile(graphPath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write graph to file: %w", err)
	}

	// Save each node individually
	for _, node := range g.Nodes {
		err = s.saveNodeToFile(node)
		if err != nil {
			return err
		}
	}

	// Save each edge individually
	for _, edge := range g.Edges {
		err = s.saveEdgeToFile(edge)
		if err != nil {
			return err
		}
	}

	return nil
}

// LoadGraph loads the entire provenance graph
func (s *FileStorage) LoadGraph() (*graph.ProvenanceGraph, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	graphPath := filepath.Join(s.basePath, "graph.json")
	data, err := os.ReadFile(graphPath)
	if err != nil {
		if os.IsNotExist(err) {
			// If the file doesn't exist, return an empty graph
			return graph.NewProvenanceGraph(), nil
		}
		return nil, fmt.Errorf("failed to read graph from file: %w", err)
	}

	var g graph.ProvenanceGraph
	err = json.Unmarshal(data, &g)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal graph: %w", err)
	}

	return &g, nil
}

// SaveNode saves a single node
func (s *FileStorage) SaveNode(node *graph.Node) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.saveNodeToFile(node)
}

// saveNodeToFile saves a node to a file (without locking)
func (s *FileStorage) saveNodeToFile(node *graph.Node) error {
	nodePath := filepath.Join(s.basePath, "nodes", node.ID+".json")
	data, err := json.MarshalIndent(node, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal node: %w", err)
	}

	err = os.WriteFile(nodePath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write node to file: %w", err)
	}

	return nil
}

// LoadNode loads a single node by ID
func (s *FileStorage) LoadNode(id string) (*graph.Node, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	nodePath := filepath.Join(s.basePath, "nodes", id+".json")
	data, err := os.ReadFile(nodePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read node from file: %w", err)
	}

	var node graph.Node
	err = json.Unmarshal(data, &node)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal node: %w", err)
	}

	return &node, nil
}

// SaveEdge saves a single edge
func (s *FileStorage) SaveEdge(edge *graph.Edge) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.saveEdgeToFile(edge)
}

// saveEdgeToFile saves an edge to a file (without locking)
func (s *FileStorage) saveEdgeToFile(edge *graph.Edge) error {
	edgePath := filepath.Join(s.basePath, "edges", edge.ID+".json")
	data, err := json.MarshalIndent(edge, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal edge: %w", err)
	}

	err = os.WriteFile(edgePath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write edge to file: %w", err)
	}

	return nil
}

// LoadEdge loads a single edge by ID
func (s *FileStorage) LoadEdge(id string) (*graph.Edge, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	edgePath := filepath.Join(s.basePath, "edges", id+".json")
	data, err := os.ReadFile(edgePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read edge from file: %w", err)
	}

	var edge graph.Edge
	err = json.Unmarshal(data, &edge)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal edge: %w", err)
	}

	return &edge, nil
}

// FindNodesByType finds nodes by their type
func (s *FileStorage) FindNodesByType(nodeType graph.NodeType) ([]*graph.Node, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var nodes []*graph.Node
	g, err := s.LoadGraph()
	if err != nil {
		return nil, err
	}

	for _, node := range g.Nodes {
		if node.Type == nodeType {
			nodes = append(nodes, node)
		}
	}

	return nodes, nil
}

// FindNodesByOperation finds nodes by their operation type
func (s *FileStorage) FindNodesByOperation(operation graph.OperationType) ([]*graph.Node, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var nodes []*graph.Node
	g, err := s.LoadGraph()
	if err != nil {
		return nil, err
	}

	for _, node := range g.Nodes {
		if node.Operation == operation {
			nodes = append(nodes, node)
		}
	}

	return nodes, nil
}

// FindEdgesBySource finds edges by their source node ID
func (s *FileStorage) FindEdgesBySource(sourceID string) ([]*graph.Edge, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var edges []*graph.Edge
	g, err := s.LoadGraph()
	if err != nil {
		return nil, err
	}

	for _, edge := range g.Edges {
		if edge.SourceID == sourceID {
			edges = append(edges, edge)
		}
	}

	return edges, nil
}

// FindEdgesByTarget finds edges by their target node ID
func (s *FileStorage) FindEdgesByTarget(targetID string) ([]*graph.Edge, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	var edges []*graph.Edge
	g, err := s.LoadGraph()
	if err != nil {
		return nil, err
	}

	for _, edge := range g.Edges {
		if edge.TargetID == targetID {
			edges = append(edges, edge)
		}
	}

	return edges, nil
}

// Close closes the storage connection
func (s *FileStorage) Close() error {
	// Nothing to close for file storage
	return nil
}
