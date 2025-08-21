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
	trainingDataID := t.RegisterSource("training_data.parquet", map[string]interface{}{
		"format":     "Parquet",
		"rows":       50000,
		"columns":    []string{"user_id", "age", "gender", "location", "device", "activity_type", "duration", "timestamp"},
		"created_at": time.Now().Format(time.RFC3339),
		"hash":       "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
	})

	// Data preprocessing steps
	// 1. Clean missing values
	cleanedDataID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{trainingDataID},
		map[string]interface{}{
			"operation":   "clean_missing_values",
			"strategy":    "drop",
			"description": "Remove rows with missing values",
			"rows_before": 50000,
			"rows_after":  48750,
			"code_hash":   "sha256:a1b2c3d4e5f6...",
		},
	)

	// 2. Feature engineering
	featureEngID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{cleanedDataID},
		map[string]interface{}{
			"operation":   "feature_engineering",
			"description": "Create new features from existing data",
			"new_features": []string{
				"session_count",
				"avg_session_duration",
				"days_since_last_activity",
				"activity_frequency",
			},
			"code_hash": "sha256:f6e5d4c3b2a1...",
		},
	)

	// 3. Feature scaling
	scaledFeaturesID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{featureEngID},
		map[string]interface{}{
			"operation":   "feature_scaling",
			"method":      "standard_scaler",
			"description": "Standardize features by removing mean and scaling to unit variance",
			"parameters":  map[string]interface{}{"with_mean": true, "with_std": true},
			"code_hash":   "sha256:1a2b3c4d5e6f...",
		},
	)

	// 4. Split into training and validation sets
	splitDataID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{scaledFeaturesID},
		map[string]interface{}{
			"operation":   "train_test_split",
			"description": "Split data into training and validation sets",
			"train_ratio": 0.8,
			"test_ratio":  0.2,
			"random_seed": 42,
			"code_hash":   "sha256:6f5e4d3c2b1a...",
		},
	)

	// 5. Model training
	modelTrainingID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{splitDataID},
		map[string]interface{}{
			"operation":   "model_training",
			"description": "Train a random forest classifier",
			"model_type":  "random_forest",
			"parameters": map[string]interface{}{
				"n_estimators":     100,
				"max_depth":        10,
				"min_samples_leaf": 2,
				"random_state":     42,
			},
			"metrics": map[string]interface{}{
				"accuracy":    0.87,
				"precision":   0.85,
				"recall":      0.89,
				"f1_score":    0.87,
				"auc":         0.92,
				"train_time":  "125.3s",
				"train_score": 0.95,
				"val_score":   0.87,
			},
			"code_hash": "sha256:c3b2a1f6e5d4...",
		},
	)

	// 6. Hyperparameter tuning
	hyperparamTuningID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{modelTrainingID},
		map[string]interface{}{
			"operation":   "hyperparameter_tuning",
			"description": "Grid search for optimal hyperparameters",
			"method":      "grid_search_cv",
			"parameters": map[string]interface{}{
				"param_grid": map[string]interface{}{
					"n_estimators":     []int{50, 100, 200},
					"max_depth":        []int{5, 10, 15, 20},
					"min_samples_leaf": []int{1, 2, 4},
				},
				"cv":           5,
				"scoring":      "f1",
				"n_jobs":       -1,
				"random_state": 42,
			},
			"best_params": map[string]interface{}{
				"n_estimators":     200,
				"max_depth":        15,
				"min_samples_leaf": 2,
			},
			"best_score":    0.91,
			"search_time":   "1875.2s",
			"iterations":    36,
			"code_hash":     "sha256:2a1b3c4d5e6f...",
			"experiment_id": "exp-2023-07-15-001",
		},
	)

	// 7. Final model training with best parameters
	finalModelID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{hyperparamTuningID, splitDataID},
		map[string]interface{}{
			"operation":   "final_model_training",
			"description": "Train final model with optimal hyperparameters",
			"model_type":  "random_forest",
			"parameters": map[string]interface{}{
				"n_estimators":     200,
				"max_depth":        15,
				"min_samples_leaf": 2,
				"random_state":     42,
			},
			"metrics": map[string]interface{}{
				"accuracy":    0.92,
				"precision":   0.91,
				"recall":      0.93,
				"f1_score":    0.92,
				"auc":         0.96,
				"train_time":  "287.5s",
				"train_score": 0.97,
				"val_score":   0.92,
			},
			"code_hash":     "sha256:5e4d3c2b1a6f...",
			"experiment_id": "exp-2023-07-15-001",
		},
	)

	// 8. Model evaluation on test set
	modelEvalID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{finalModelID},
		map[string]interface{}{
			"operation":   "model_evaluation",
			"description": "Evaluate final model on test set",
			"test_size":   10000,
			"metrics": map[string]interface{}{
				"accuracy":  0.91,
				"precision": 0.90,
				"recall":    0.92,
				"f1_score":  0.91,
				"auc":       0.95,
			},
			"confusion_matrix": [][]int{
				{4500, 500},
				{400, 4600},
			},
			"code_hash":     "sha256:4d3c2b1a6f5e...",
			"experiment_id": "exp-2023-07-15-001",
		},
	)

	// 9. Feature importance analysis
	featureImportanceID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{finalModelID},
		map[string]interface{}{
			"operation":   "feature_importance",
			"description": "Calculate and analyze feature importance",
			"method":      "permutation_importance",
			"top_features": []map[string]interface{}{
				{"feature": "activity_frequency", "importance": 0.32},
				{"feature": "avg_session_duration", "importance": 0.28},
				{"feature": "age", "importance": 0.15},
				{"feature": "days_since_last_activity", "importance": 0.12},
				{"feature": "session_count", "importance": 0.08},
			},
			"code_hash":     "sha256:3c2b1a6f5e4d...",
			"experiment_id": "exp-2023-07-15-001",
		},
	)

	// 10. Model serialization
	modelSerializationID := t.TrackTransformation(
		graph.OperationCustom,
		[]string{finalModelID, featureImportanceID, modelEvalID},
		map[string]interface{}{
			"operation":     "model_serialization",
			"description":   "Serialize model for deployment",
			"format":        "pickle",
			"version":       "1.0.0",
			"size_bytes":    15728640,
			"code_hash":     "sha256:2b1a6f5e4d3c...",
			"experiment_id": "exp-2023-07-15-001",
		},
	)

	// Register outputs
	modelOutputID := t.RegisterOutput(
		"user_activity_classifier_v1.pkl",
		modelSerializationID,
		map[string]interface{}{
			"description":   "Serialized random forest classifier for user activity prediction",
			"version":       "1.0.0",
			"created_at":    time.Now().Format(time.RFC3339),
			"model_hash":    "sha256:1a6f5e4d3c2b...",
			"experiment_id": "exp-2023-07-15-001",
		},
	)

	reportOutputID := t.RegisterOutput(
		"model_evaluation_report.pdf",
		modelEvalID,
		map[string]interface{}{
			"description": "Comprehensive evaluation report for the model",
			"format":      "PDF",
			"pages":       15,
			"created_at":  time.Now().Format(time.RFC3339),
			"author":      "Data Science Team",
		},
	)

	// Export the provenance graph to a file
	err := t.ExportGraph("data_science_provenance.json")
	if err != nil {
		log.Fatalf("Failed to export graph: %v", err)
	}

	// Get and print the lineage of the model output
	lineage, err := t.GetNodeLineage(modelOutputID)
	if err != nil {
		log.Fatalf("Failed to get lineage: %v", err)
	}

	fmt.Println("Data Lineage for user_activity_classifier_v1.pkl:")
	for i, node := range lineage {
		fmt.Printf("%d. [%s] %s", i+1, node.Type, node.Name)
		if node.Operation != "" {
			fmt.Printf(" (Operation: %s)", node.Operation)
		}
		fmt.Println()
	}

	// Get and print the impact of the training data
	impact, err := t.GetNodeImpact(trainingDataID)
	if err != nil {
		log.Fatalf("Failed to get impact: %v", err)
	}

	fmt.Println("\nImpact of training_data.parquet:")
	for i, node := range impact {
		fmt.Printf("%d. [%s] %s", i+1, node.Type, node.Name)
		if node.Operation != "" {
			fmt.Printf(" (Operation: %s)", node.Operation)
		}
		fmt.Println()
	}
}
