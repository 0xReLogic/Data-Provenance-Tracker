package main

import (
	"fmt"
	"log"
	"time"

	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/graph"
	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/tracker"
)

func main() {
	// Create a new tracker
	t := tracker.New()

	// Register data sources
	csvSourceID := t.RegisterSource("sales_data.csv", map[string]interface{}{
		"format":     "CSV",
		"rows":       10000,
		"columns":    []string{"date", "product_id", "customer_id", "quantity", "price"},
		"created_at": time.Now().Format(time.RFC3339),
	})

	dbSourceID := t.RegisterSource("customer_database", map[string]interface{}{
		"type":       "PostgreSQL",
		"table":      "customers",
		"columns":    []string{"customer_id", "name", "email", "segment"},
		"created_at": time.Now().Format(time.RFC3339),
	})

	// Track data transformations
	// 1. Filter sales data to only include high-value transactions
	filteredSalesID := t.TrackTransformation(
		graph.OperationFilter,
		[]string{csvSourceID},
		map[string]interface{}{
			"condition":   "price * quantity > 1000",
			"description": "Filter high-value transactions",
			"rows_before": 10000,
			"rows_after":  1250,
		},
	)

	// 2. Join sales data with customer data
	joinedDataID := t.TrackTransformation(
		graph.OperationJoin,
		[]string{filteredSalesID, dbSourceID},
		map[string]interface{}{
			"join_type":   "INNER",
			"join_key":    "customer_id",
			"description": "Join sales with customer data",
			"rows_before": []int{1250, 5000},
			"rows_after":  1250,
		},
	)

	// 3. Aggregate data by customer segment
	aggregatedDataID := t.TrackTransformation(
		graph.OperationAggregate,
		[]string{joinedDataID},
		map[string]interface{}{
			"group_by":    []string{"segment"},
			"aggregates":  []string{"SUM(price * quantity) AS total_sales"},
			"description": "Aggregate sales by customer segment",
			"rows_before": 1250,
			"rows_after":  4,
		},
	)

	// Register output
	outputID := t.RegisterOutput(
		"segment_sales_report.csv",
		aggregatedDataID,
		map[string]interface{}{
			"format":      "CSV",
			"rows":        4,
			"columns":     []string{"segment", "total_sales"},
			"description": "Report of total sales by customer segment",
			"created_at":  time.Now().Format(time.RFC3339),
		},
	)

	// Export the provenance graph to a file
	err := t.ExportGraph("provenance_graph.json")
	if err != nil {
		log.Fatalf("Failed to export graph: %v", err)
	}

	// Get and print the lineage of the output
	lineage, err := t.GetNodeLineage(outputID)
	if err != nil {
		log.Fatalf("Failed to get lineage: %v", err)
	}

	fmt.Println("Data Lineage for segment_sales_report.csv:")
	for i, node := range lineage {
		fmt.Printf("%d. [%s] %s", i+1, node.Type, node.Name)
		if node.Operation != "" {
			fmt.Printf(" (Operation: %s)", node.Operation)
		}
		fmt.Println()
	}
}
