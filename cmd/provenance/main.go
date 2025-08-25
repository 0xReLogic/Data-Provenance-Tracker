package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"context"
	"log"
	"os"
	"strings"

	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/graph"
	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/storage"
	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/tracker"
)

func main() {
	// Define command-line flags
	var (
		command       string
		sourceFile    string
		sourceName    string
		operation     string
		parentIDs     string
		outputFile    string
		outputName    string
		metadataFile  string
		graphFile     string
		nodeID        string
		storagePath   string
		metadataKey   string
		metadataValue string
		storageBackend string
		dsn            string
	)

	// Register commands
	flag.StringVar(&command, "command", "", "Command to execute: register-source, track-transformation, register-output, export-graph, export-dot, import-graph, get-lineage, get-impact")
	flag.StringVar(&sourceFile, "source-file", "", "Path to source file (for register-source)")
	flag.StringVar(&sourceName, "source-name", "", "Name of the source (for register-source)")
	flag.StringVar(&operation, "operation", "", "Operation type (for track-transformation)")
	flag.StringVar(&parentIDs, "parent-ids", "", "Comma-separated list of parent node IDs (for track-transformation and register-output)")
	flag.StringVar(&outputFile, "output-file", "", "Path to output file (for register-output and export-graph)")
	flag.StringVar(&outputName, "output-name", "", "Name of the output (for register-output)")
	flag.StringVar(&metadataFile, "metadata", "", "Path to JSON file containing metadata")
	flag.StringVar(&graphFile, "graph-file", "", "Path to graph file (for import-graph)")
	flag.StringVar(&nodeID, "node-id", "", "ID of the node (for get-lineage and get-impact)")
	flag.StringVar(&storagePath, "storage-path", ".provenance", "Path to storage directory")
	flag.StringVar(&metadataKey, "metadata-key", "", "Metadata key (for adding individual metadata)")
	flag.StringVar(&metadataValue, "metadata-value", "", "Metadata value (for adding individual metadata)")
	flag.StringVar(&storageBackend, "storage-backend", "file", "Storage backend: file or postgres")
	flag.StringVar(&dsn, "dsn", "", "Postgres DSN (fallback to PROVENANCE_PG_DSN env var)")

	flag.Parse()

	// Validate command
	if command == "" {
		fmt.Println("Error: command is required")
		printUsage()
		os.Exit(1)
	}

	// Create storage
	var s storage.Storage
	var err error
	switch strings.ToLower(storageBackend) {
	case "file":
		s, err = storage.NewFileStorage(storagePath)
		if err != nil { log.Fatalf("Failed to create file storage: %v", err) }
	case "postgres":
		if dsn == "" {
			dsn = os.Getenv("PROVENANCE_PG_DSN")
		}
		if dsn == "" {
			log.Fatalf("Postgres DSN not provided. Use -dsn or set PROVENANCE_PG_DSN")
		}
		ps, perr := storage.NewPostgresStorage(context.Background(), dsn)
		if perr != nil { log.Fatalf("Failed to create postgres storage: %v", perr) }
		s = ps
	default:
		log.Fatalf("Unknown storage backend: %s", storageBackend)
	}
	defer s.Close()

	// Create tracker
	t := tracker.New()

	// Load existing graph if available
	g, err := s.LoadGraph()
	if err == nil && len(g.Nodes) > 0 {
		t = tracker.NewWithGraph(g)
	}

	// Parse metadata from file if provided
	metadata := make(map[string]interface{})
	if metadataFile != "" {
		metadataBytes, err := os.ReadFile(metadataFile)
		if err != nil {
			log.Fatalf("Failed to read metadata file: %v", err)
		}

		err = json.Unmarshal(metadataBytes, &metadata)
		if err != nil {
			log.Fatalf("Failed to parse metadata JSON: %v", err)
		}
	}

	// Add individual metadata key-value pair if provided
	if metadataKey != "" && metadataValue != "" {
		metadata[metadataKey] = metadataValue
	}

	// Execute command
	switch command {
	case "register-source":
		if sourceName == "" {
			fmt.Println("Error: source-name is required for register-source command")
			printUsage()
			os.Exit(1)
		}

		// Add file path to metadata if provided
		if sourceFile != "" {
			metadata["file_path"] = sourceFile
		}

		nodeID := t.RegisterSource(sourceName, metadata)
		fmt.Printf("Registered source with ID: %s\n", nodeID)

	case "track-transformation":
		if operation == "" {
			fmt.Println("Error: operation is required for track-transformation command")
			printUsage()
			os.Exit(1)
		}

		if parentIDs == "" {
			fmt.Println("Error: parent-ids is required for track-transformation command")
			printUsage()
			os.Exit(1)
		}

		// Parse parent IDs
		parents := strings.Split(parentIDs, ",")

		// Convert operation string to OperationType
		opType := graph.OperationType(operation)

		nodeID := t.TrackTransformation(opType, parents, metadata)
		fmt.Printf("Tracked transformation with ID: %s\n", nodeID)

	case "register-output":
		if outputName == "" {
			fmt.Println("Error: output-name is required for register-output command")
			printUsage()
			os.Exit(1)
		}

		if parentIDs == "" {
			fmt.Println("Error: parent-ids is required for register-output command")
			printUsage()
			os.Exit(1)
		}

		// Add file path to metadata if provided
		if outputFile != "" {
			metadata["file_path"] = outputFile
		}

		// Parse parent ID (only one parent allowed for outputs)
		parents := strings.Split(parentIDs, ",")
		if len(parents) != 1 {
			fmt.Println("Error: register-output requires exactly one parent ID")
			printUsage()
			os.Exit(1)
		}

		nodeID := t.RegisterOutput(outputName, parents[0], metadata)
		fmt.Printf("Registered output with ID: %s\n", nodeID)

	case "export-graph":
		if outputFile == "" {
			fmt.Println("Error: output-file is required for export-graph command")
			printUsage()
			os.Exit(1)
		}

		err := t.ExportGraph(outputFile)
		if err != nil {
			log.Fatalf("Failed to export graph: %v", err)
		}
		fmt.Printf("Exported graph to %s\n", outputFile)

	case "export-dot":
		if outputFile == "" {
			fmt.Println("Error: output-file is required for export-dot command")
			printUsage()
			os.Exit(1)
		}
		dot := graph.ExportDOT(t.GetGraph())
		if err := os.WriteFile(outputFile, []byte(dot), 0644); err != nil {
			log.Fatalf("Failed to write DOT file: %v", err)
		}
		fmt.Printf("Exported DOT to %s\n", outputFile)

	case "import-graph":
		if graphFile == "" {
			fmt.Println("Error: graph-file is required for import-graph command")
			printUsage()
			os.Exit(1)
		}

		err := t.ImportGraph(graphFile)
		if err != nil {
			log.Fatalf("Failed to import graph: %v", err)
		}
		fmt.Printf("Imported graph from %s\n", graphFile)

	case "get-lineage":
		if nodeID == "" {
			fmt.Println("Error: node-id is required for get-lineage command")
			printUsage()
			os.Exit(1)
		}

		lineage, err := t.GetNodeLineage(nodeID)
		if err != nil {
			log.Fatalf("Failed to get lineage: %v", err)
		}

		fmt.Printf("Lineage for node %s:\n", nodeID)
		for i, node := range lineage {
			fmt.Printf("%d. [%s] %s", i+1, node.Type, node.Name)
			if node.Operation != "" {
				fmt.Printf(" (Operation: %s)", node.Operation)
			}
			fmt.Println()
		}

	case "get-impact":
		if nodeID == "" {
			fmt.Println("Error: node-id is required for get-impact command")
			printUsage()
			os.Exit(1)
		}

		impact, err := t.GetNodeImpact(nodeID)
		if err != nil {
			log.Fatalf("Failed to get impact: %v", err)
		}

		fmt.Printf("Impact for node %s:\n", nodeID)
		for i, node := range impact {
			fmt.Printf("%d. [%s] %s", i+1, node.Type, node.Name)
			if node.Operation != "" {
				fmt.Printf(" (Operation: %s)", node.Operation)
			}
			fmt.Println()
		}

	default:
		fmt.Printf("Error: unknown command %s\n", command)
		printUsage()
		os.Exit(1)
	}

	// Save the updated graph
	err = s.SaveGraph(t.GetGraph())
	if err != nil {
		log.Fatalf("Failed to save graph: %v", err)
	}
}

func printUsage() {
    fmt.Println("Usage:")
    fmt.Println("  provenance -command=register-source -source-name=<name> [-source-file=<file>] [-metadata=<json-file>]")
    fmt.Println("  provenance -command=track-transformation -operation=<operation> -parent-ids=<id1,id2,...> [-metadata=<json-file>]")
    fmt.Println("  provenance -command=register-output -output-name=<name> -parent-ids=<id> [-output-file=<file>] [-metadata=<json-file>]")
    fmt.Println("  provenance -command=export-graph -output-file=<file>")
    fmt.Println("  provenance -command=export-dot -output-file=<file>")
    fmt.Println("  provenance -command=import-graph -graph-file=<file>")
    fmt.Println("  provenance -command=get-lineage -node-id=<id>")
    fmt.Println("  provenance -command=get-impact -node-id=<id>")
    fmt.Println("\nFlags:")
    fmt.Println("  -storage-backend=file|postgres (default: file)")
    fmt.Println("  -storage-path=<dir> (for file backend, default: .provenance)")
    fmt.Println("  -dsn=<postgres-dsn> (for postgres backend; can use PROVENANCE_PG_DSN env var)")
    flag.PrintDefaults()
}
