package graph

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewNode(t *testing.T) {
	metadata := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
	}

	node := NewNode(NodeTypeSource, "test_source", "", metadata)

	assert.NotEmpty(t, node.ID)
	assert.Equal(t, NodeTypeSource, node.Type)
	assert.Equal(t, "test_source", node.Name)
	assert.Equal(t, OperationType(""), node.Operation)
	assert.Equal(t, metadata, node.Metadata)
	assert.WithinDuration(t, time.Now(), node.CreatedAt, 2*time.Second)
	assert.WithinDuration(t, time.Now(), node.UpdatedAt, 2*time.Second)
}

func TestNewEdge(t *testing.T) {
	sourceID := "source123"
	targetID := "target456"
	metadata := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
	}

	edge := NewEdge(sourceID, targetID, metadata)

	assert.NotEmpty(t, edge.ID)
	assert.Equal(t, sourceID, edge.SourceID)
	assert.Equal(t, targetID, edge.TargetID)
	assert.Equal(t, metadata, edge.Metadata)
	assert.WithinDuration(t, time.Now(), edge.CreatedAt, 2*time.Second)
}

func TestProvenanceGraph(t *testing.T) {
	g := NewProvenanceGraph()

	// Test empty graph
	assert.Empty(t, g.Nodes)
	assert.Empty(t, g.Edges)

	// Add nodes
	node1 := NewNode(NodeTypeSource, "source1", "", nil)
	node2 := NewNode(NodeTypeTransformation, "transform1", OperationFilter, nil)
	node3 := NewNode(NodeTypeOutput, "output1", "", nil)

	g.AddNode(node1)
	g.AddNode(node2)
	g.AddNode(node3)

	// Test node retrieval
	retrievedNode1, exists := g.GetNode(node1.ID)
	assert.True(t, exists)
	assert.Equal(t, node1, retrievedNode1)

	// Add edges
	edge1 := NewEdge(node1.ID, node2.ID, nil)
	edge2 := NewEdge(node2.ID, node3.ID, nil)

	g.AddEdge(edge1)
	g.AddEdge(edge2)

	// Test edge retrieval
	retrievedEdge1, exists := g.GetEdge(edge1.ID)
	assert.True(t, exists)
	assert.Equal(t, edge1, retrievedEdge1)

	// Test parent/child relationships
	parents := g.GetNodeParents(node2.ID)
	assert.Len(t, parents, 1)
	assert.Equal(t, node1, parents[0])

	children := g.GetNodeChildren(node2.ID)
	assert.Len(t, children, 1)
	assert.Equal(t, node3, children[0])

	// Test non-existent node
	_, exists = g.GetNode("nonexistent")
	assert.False(t, exists)

	// Test non-existent edge
	_, exists = g.GetEdge("nonexistent")
	assert.False(t, exists)
}
