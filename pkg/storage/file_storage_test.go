package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/graph"
	"github.com/stretchr/testify/assert"
)

func TestFileStorage(t *testing.T) {
	// Create a temporary directory for testing
	tempDir := filepath.Join(os.TempDir(), "provenance_test")
	defer os.RemoveAll(tempDir)

	// Create a new file storage
	storage, err := NewFileStorage(tempDir)
	assert.NoError(t, err)
	defer storage.Close()

	// Create a test graph
	g := graph.NewProvenanceGraph()

	// Add nodes
	node1 := graph.NewNode(graph.NodeTypeSource, "source1", "", map[string]interface{}{
		"key1": "value1",
	})
	node2 := graph.NewNode(graph.NodeTypeTransformation, "transform1", graph.OperationFilter, map[string]interface{}{
		"key2": "value2",
	})
	g.AddNode(node1)
	g.AddNode(node2)

	// Add an edge
	edge := graph.NewEdge(node1.ID, node2.ID, map[string]interface{}{
		"key3": "value3",
	})
	g.AddEdge(edge)

	// Save the graph
	err = storage.SaveGraph(g)
	assert.NoError(t, err)

	// Load the graph
	loadedGraph, err := storage.LoadGraph()
	assert.NoError(t, err)
	assert.Len(t, loadedGraph.Nodes, 2)
	assert.Len(t, loadedGraph.Edges, 1)

	// Verify nodes
	loadedNode1, exists := loadedGraph.GetNode(node1.ID)
	assert.True(t, exists)
	assert.Equal(t, node1.Name, loadedNode1.Name)
	assert.Equal(t, node1.Type, loadedNode1.Type)
	assert.Equal(t, "value1", loadedNode1.Metadata["key1"])

	loadedNode2, exists := loadedGraph.GetNode(node2.ID)
	assert.True(t, exists)
	assert.Equal(t, node2.Name, loadedNode2.Name)
	assert.Equal(t, node2.Type, loadedNode2.Type)
	assert.Equal(t, graph.OperationFilter, loadedNode2.Operation)
	assert.Equal(t, "value2", loadedNode2.Metadata["key2"])

	// Verify edge
	loadedEdge, exists := loadedGraph.GetEdge(edge.ID)
	assert.True(t, exists)
	assert.Equal(t, edge.SourceID, loadedEdge.SourceID)
	assert.Equal(t, edge.TargetID, loadedEdge.TargetID)
	assert.Equal(t, "value3", loadedEdge.Metadata["key3"])

	// Test individual node operations
	node3 := graph.NewNode(graph.NodeTypeOutput, "output1", "", nil)
	err = storage.SaveNode(node3)
	assert.NoError(t, err)

	loadedNode3, err := storage.LoadNode(node3.ID)
	assert.NoError(t, err)
	assert.Equal(t, node3.Name, loadedNode3.Name)
	assert.Equal(t, node3.Type, loadedNode3.Type)

	// Test individual edge operations
	edge2 := graph.NewEdge(node2.ID, node3.ID, nil)
	err = storage.SaveEdge(edge2)
	assert.NoError(t, err)

	loadedEdge2, err := storage.LoadEdge(edge2.ID)
	assert.NoError(t, err)
	assert.Equal(t, edge2.SourceID, loadedEdge2.SourceID)
	assert.Equal(t, edge2.TargetID, loadedEdge2.TargetID)

	// Test finding nodes by type
	sourceNodes, err := storage.FindNodesByType(graph.NodeTypeSource)
	assert.NoError(t, err)
	assert.Len(t, sourceNodes, 1)
	assert.Equal(t, node1.ID, sourceNodes[0].ID)

	// Test finding nodes by operation
	filterNodes, err := storage.FindNodesByOperation(graph.OperationFilter)
	assert.NoError(t, err)
	assert.Len(t, filterNodes, 1)
	assert.Equal(t, node2.ID, filterNodes[0].ID)

	// Test finding edges by source
	sourceEdges, err := storage.FindEdgesBySource(node1.ID)
	assert.NoError(t, err)
	assert.Len(t, sourceEdges, 1)
	assert.Equal(t, edge.ID, sourceEdges[0].ID)

	// Test finding edges by target
	targetEdges, err := storage.FindEdgesByTarget(node2.ID)
	assert.NoError(t, err)
	assert.Len(t, targetEdges, 1)
	assert.Equal(t, edge.ID, targetEdges[0].ID)
}
