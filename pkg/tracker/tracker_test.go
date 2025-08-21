package tracker

import (
	"os"
	"testing"

	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/graph"
	"github.com/stretchr/testify/assert"
)

func TestTrackerBasicOperations(t *testing.T) {
	// Create a new tracker
	tracker := New()

	// Register a source
	sourceMetadata := map[string]interface{}{
		"format": "CSV",
		"rows":   1000,
	}
	sourceID := tracker.RegisterSource("test_source", sourceMetadata)
	assert.NotEmpty(t, sourceID)

	// Track a transformation
	transformMetadata := map[string]interface{}{
		"condition": "value > 10",
	}
	transformID := tracker.TrackTransformation(graph.OperationFilter, []string{sourceID}, transformMetadata)
	assert.NotEmpty(t, transformID)

	// Register an output
	outputMetadata := map[string]interface{}{
		"format": "JSON",
		"rows":   500,
	}
	outputID := tracker.RegisterOutput("test_output", transformID, outputMetadata)
	assert.NotEmpty(t, outputID)

	// Get the graph
	g := tracker.GetGraph()
	assert.Len(t, g.Nodes, 3)
	assert.Len(t, g.Edges, 2)

	// Verify node types
	sourceNode, exists := g.GetNode(sourceID)
	assert.True(t, exists)
	assert.Equal(t, graph.NodeTypeSource, sourceNode.Type)

	transformNode, exists := g.GetNode(transformID)
	assert.True(t, exists)
	assert.Equal(t, graph.NodeTypeTransformation, transformNode.Type)
	assert.Equal(t, graph.OperationFilter, transformNode.Operation)

	outputNode, exists := g.GetNode(outputID)
	assert.True(t, exists)
	assert.Equal(t, graph.NodeTypeOutput, outputNode.Type)
}

func TestTrackerLineage(t *testing.T) {
	// Create a new tracker
	tracker := New()

	// Create a simple lineage: source -> transform1 -> transform2 -> output
	sourceID := tracker.RegisterSource("source", nil)
	transform1ID := tracker.TrackTransformation(graph.OperationFilter, []string{sourceID}, nil)
	transform2ID := tracker.TrackTransformation(graph.OperationAggregate, []string{transform1ID}, nil)
	outputID := tracker.RegisterOutput("output", transform2ID, nil)

	// Get lineage of the output
	lineage, err := tracker.GetNodeLineage(outputID)
	assert.NoError(t, err)
	assert.Len(t, lineage, 4)

	// Verify lineage contains all nodes
	nodeIDs := make(map[string]bool)
	for _, node := range lineage {
		nodeIDs[node.ID] = true
	}
	assert.True(t, nodeIDs[sourceID])
	assert.True(t, nodeIDs[transform1ID])
	assert.True(t, nodeIDs[transform2ID])
	assert.True(t, nodeIDs[outputID])

	// Test lineage of a non-existent node
	_, err = tracker.GetNodeLineage("nonexistent")
	assert.Error(t, err)
}

func TestTrackerImpact(t *testing.T) {
	// Create a new tracker
	tracker := New()

	// Create a simple impact graph: source -> transform1 -> [transform2, transform3] -> [output1, output2]
	sourceID := tracker.RegisterSource("source", nil)
	transform1ID := tracker.TrackTransformation(graph.OperationFilter, []string{sourceID}, nil)
	transform2ID := tracker.TrackTransformation(graph.OperationAggregate, []string{transform1ID}, nil)
	transform3ID := tracker.TrackTransformation(graph.OperationJoin, []string{transform1ID}, nil)
	output1ID := tracker.RegisterOutput("output1", transform2ID, nil)
	output2ID := tracker.RegisterOutput("output2", transform3ID, nil)

	// Get impact of the source
	impact, err := tracker.GetNodeImpact(sourceID)
	assert.NoError(t, err)
	assert.Len(t, impact, 6)

	// Verify impact contains all nodes
	nodeIDs := make(map[string]bool)
	for _, node := range impact {
		nodeIDs[node.ID] = true
	}
	assert.True(t, nodeIDs[sourceID])
	assert.True(t, nodeIDs[transform1ID])
	assert.True(t, nodeIDs[transform2ID])
	assert.True(t, nodeIDs[transform3ID])
	assert.True(t, nodeIDs[output1ID])
	assert.True(t, nodeIDs[output2ID])

	// Test impact of a non-existent node
	_, err = tracker.GetNodeImpact("nonexistent")
	assert.Error(t, err)
}

func TestTrackerExportImport(t *testing.T) {
	// Create a temporary file for testing
	tempFile := "test_graph.json"
	defer os.Remove(tempFile)

	// Create a tracker with some data
	tracker1 := New()
	sourceID := tracker1.RegisterSource("source", nil)
	transformID := tracker1.TrackTransformation(graph.OperationFilter, []string{sourceID}, nil)
	outputID := tracker1.RegisterOutput("output", transformID, nil)

	// Export the graph
	err := tracker1.ExportGraph(tempFile)
	assert.NoError(t, err)

	// Create a new tracker and import the graph
	tracker2 := New()
	err = tracker2.ImportGraph(tempFile)
	assert.NoError(t, err)

	// Verify the imported graph
	g := tracker2.GetGraph()
	assert.Len(t, g.Nodes, 3)
	assert.Len(t, g.Edges, 2)

	// Verify node types
	sourceNode, exists := g.GetNode(sourceID)
	assert.True(t, exists)
	assert.Equal(t, graph.NodeTypeSource, sourceNode.Type)

	transformNode, exists := g.GetNode(transformID)
	assert.True(t, exists)
	assert.Equal(t, graph.NodeTypeTransformation, transformNode.Type)

	outputNode, exists := g.GetNode(outputID)
	assert.True(t, exists)
	assert.Equal(t, graph.NodeTypeOutput, outputNode.Type)
}

func TestTrackerMetadata(t *testing.T) {
	// Create a new tracker
	tracker := New()

	// Register a source
	sourceID := tracker.RegisterSource("source", map[string]interface{}{
		"key1": "value1",
	})

	// Add metadata to the source
	err := tracker.AddMetadataToNode(sourceID, map[string]interface{}{
		"key2": "value2",
		"key3": 42,
	})
	assert.NoError(t, err)

	// Verify metadata
	g := tracker.GetGraph()
	sourceNode, exists := g.GetNode(sourceID)
	assert.True(t, exists)
	assert.Equal(t, "value1", sourceNode.Metadata["key1"])
	assert.Equal(t, "value2", sourceNode.Metadata["key2"])
	assert.Equal(t, 42, sourceNode.Metadata["key3"])

	// Test adding metadata to a non-existent node
	err = tracker.AddMetadataToNode("nonexistent", nil)
	assert.Error(t, err)
}
