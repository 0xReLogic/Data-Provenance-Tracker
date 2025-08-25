package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/0xReLogic/Data-Provenance-Tracker/pkg/graph"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStorage implements the Storage interface using PostgreSQL.
type PostgresStorage struct {
	pool *pgxpool.Pool
}

// NewPostgresStorage connects to PostgreSQL using the provided DSN and
// ensures the required schema exists.
func NewPostgresStorage(ctx context.Context, dsn string) (*PostgresStorage, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to create pgx pool: %w", err)
	}
	// Verify connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	ps := &PostgresStorage{pool: pool}
	if err := ps.ensureSchema(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return ps, nil
}

func (s *PostgresStorage) ensureSchema(ctx context.Context) error {
	// Create tables if not exists
	ddl := `
CREATE TABLE IF NOT EXISTS provenance_nodes (
	id TEXT PRIMARY KEY,
	type TEXT NOT NULL,
	name TEXT NOT NULL,
	description TEXT,
	operation TEXT,
	metadata JSONB,
	created_at TIMESTAMPTZ NOT NULL,
	updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS provenance_edges (
	id TEXT PRIMARY KEY,
	source_id TEXT NOT NULL REFERENCES provenance_nodes(id) ON DELETE CASCADE,
	target_id TEXT NOT NULL REFERENCES provenance_nodes(id) ON DELETE CASCADE,
	description TEXT,
	metadata JSONB,
	created_at TIMESTAMPTZ NOT NULL
);
`
	_, err := s.pool.Exec(ctx, ddl)
	return err
}

// SaveGraph upserts all nodes and edges into PostgreSQL.
func (s *PostgresStorage) SaveGraph(g *graph.ProvenanceGraph) error {
	ctx := context.Background()
	batch := &pgx.Batch{}
	for _, n := range g.Nodes {
		meta, _ := json.Marshal(n.Metadata)
		batch.Queue(`
INSERT INTO provenance_nodes (id, type, name, description, operation, metadata, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (id) DO UPDATE SET
	type=EXCLUDED.type,
	name=EXCLUDED.name,
	description=EXCLUDED.description,
	operation=EXCLUDED.operation,
	metadata=EXCLUDED.metadata,
	created_at=EXCLUDED.created_at,
	updated_at=EXCLUDED.updated_at
`, n.ID, string(n.Type), n.Name, n.Description, string(n.Operation), meta, n.CreatedAt, n.UpdatedAt)
	}
	for _, e := range g.Edges {
		meta, _ := json.Marshal(e.Metadata)
		batch.Queue(`
INSERT INTO provenance_edges (id, source_id, target_id, description, metadata, created_at)
VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (id) DO UPDATE SET
	source_id=EXCLUDED.source_id,
	target_id=EXCLUDED.target_id,
	description=EXCLUDED.description,
	metadata=EXCLUDED.metadata,
	created_at=EXCLUDED.created_at
`, e.ID, e.SourceID, e.TargetID, e.Description, meta, e.CreatedAt)
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	for i := 0; i < batch.Len(); i++ {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}
	return nil
}

// LoadGraph loads all nodes and edges from PostgreSQL and rebuilds the graph.
func (s *PostgresStorage) LoadGraph() (*graph.ProvenanceGraph, error) {
	ctx := context.Background()
	g := graph.NewProvenanceGraph()

	// Nodes
	rows, err := s.pool.Query(ctx, `SELECT id, type, name, description, operation, metadata, created_at, updated_at FROM provenance_nodes`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, typ, name, desc, op string
		var metaBytes []byte
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &typ, &name, &desc, &op, &metaBytes, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		var meta map[string]interface{}
		if len(metaBytes) > 0 {
			_ = json.Unmarshal(metaBytes, &meta)
		}
		n := &graph.Node{
			ID:          id,
			Type:        graph.NodeType(typ),
			Name:        name,
			Description: desc,
			Operation:   graph.OperationType(op),
			Metadata:    meta,
			CreatedAt:   createdAt,
			UpdatedAt:   updatedAt,
		}
		g.AddNode(n)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	// Edges
	rows2, err := s.pool.Query(ctx, `SELECT id, source_id, target_id, description, metadata, created_at FROM provenance_edges`)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()
	for rows2.Next() {
		var id, sourceID, targetID, desc string
		var metaBytes []byte
		var createdAt time.Time
		if err := rows2.Scan(&id, &sourceID, &targetID, &desc, &metaBytes, &createdAt); err != nil {
			return nil, err
		}
		var meta map[string]interface{}
		if len(metaBytes) > 0 {
			_ = json.Unmarshal(metaBytes, &meta)
		}
		e := &graph.Edge{
			ID:          id,
			SourceID:    sourceID,
			TargetID:    targetID,
			Description: desc,
			Metadata:    meta,
			CreatedAt:   createdAt,
		}
		g.AddEdge(e)
	}
	if rows2.Err() != nil {
		return nil, rows2.Err()
	}

	return g, nil
}

func (s *PostgresStorage) SaveNode(n *graph.Node) error {
	ctx := context.Background()
	meta, _ := json.Marshal(n.Metadata)
	_, err := s.pool.Exec(ctx, `
INSERT INTO provenance_nodes (id, type, name, description, operation, metadata, created_at, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
ON CONFLICT (id) DO UPDATE SET
	type=EXCLUDED.type,
	name=EXCLUDED.name,
	description=EXCLUDED.description,
	operation=EXCLUDED.operation,
	metadata=EXCLUDED.metadata,
	created_at=EXCLUDED.created_at,
	updated_at=EXCLUDED.updated_at
`, n.ID, string(n.Type), n.Name, n.Description, string(n.Operation), meta, n.CreatedAt, n.UpdatedAt)
	return err
}

func (s *PostgresStorage) LoadNode(id string) (*graph.Node, error) {
	ctx := context.Background()
	row := s.pool.QueryRow(ctx, `
SELECT id, type, name, description, operation, metadata, created_at, updated_at
FROM provenance_nodes WHERE id=$1`, id)
	var n graph.Node
	var metaBytes []byte
	var typ, op string
	if err := row.Scan(&n.ID, &typ, &n.Name, &n.Description, &op, &metaBytes, &n.CreatedAt, &n.UpdatedAt); err != nil {
		return nil, err
	}
	if len(metaBytes) > 0 {
		_ = json.Unmarshal(metaBytes, &n.Metadata)
	}
	n.Type = graph.NodeType(typ)
	n.Operation = graph.OperationType(op)
	return &n, nil
}

func (s *PostgresStorage) SaveEdge(e *graph.Edge) error {
	ctx := context.Background()
	meta, _ := json.Marshal(e.Metadata)
	_, err := s.pool.Exec(ctx, `
INSERT INTO provenance_edges (id, source_id, target_id, description, metadata, created_at)
VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (id) DO UPDATE SET
	source_id=EXCLUDED.source_id,
	target_id=EXCLUDED.target_id,
	description=EXCLUDED.description,
	metadata=EXCLUDED.metadata,
	created_at=EXCLUDED.created_at
`, e.ID, e.SourceID, e.TargetID, e.Description, meta, e.CreatedAt)
	return err
}

func (s *PostgresStorage) LoadEdge(id string) (*graph.Edge, error) {
	ctx := context.Background()
	row := s.pool.QueryRow(ctx, `
SELECT id, source_id, target_id, description, metadata, created_at
FROM provenance_edges WHERE id=$1`, id)
	var e graph.Edge
	var metaBytes []byte
	if err := row.Scan(&e.ID, &e.SourceID, &e.TargetID, &e.Description, &metaBytes, &e.CreatedAt); err != nil {
		return nil, err
	}
	if len(metaBytes) > 0 {
		_ = json.Unmarshal(metaBytes, &e.Metadata)
	}
	return &e, nil
}

func (s *PostgresStorage) FindNodesByType(nodeType graph.NodeType) ([]*graph.Node, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT id, type, name, description, operation, metadata, created_at, updated_at FROM provenance_nodes WHERE type=$1`, string(nodeType))
	if err != nil { return nil, err }
	defer rows.Close()
	var result []*graph.Node
	for rows.Next() {
		var id, typ, name, desc, op string
		var metaBytes []byte
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &typ, &name, &desc, &op, &metaBytes, &createdAt, &updatedAt); err != nil { return nil, err }
		var meta map[string]interface{}
		if len(metaBytes) > 0 { _ = json.Unmarshal(metaBytes, &meta) }
		result = append(result, &graph.Node{ID: id, Type: graph.NodeType(typ), Name: name, Description: desc, Operation: graph.OperationType(op), Metadata: meta, CreatedAt: createdAt, UpdatedAt: updatedAt})
	}
	return result, rows.Err()
}

func (s *PostgresStorage) FindNodesByOperation(operation graph.OperationType) ([]*graph.Node, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT id, type, name, description, operation, metadata, created_at, updated_at FROM provenance_nodes WHERE operation=$1`, string(operation))
	if err != nil { return nil, err }
	defer rows.Close()
	var result []*graph.Node
	for rows.Next() {
		var id, typ, name, desc, op string
		var metaBytes []byte
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&id, &typ, &name, &desc, &op, &metaBytes, &createdAt, &updatedAt); err != nil { return nil, err }
		var meta map[string]interface{}
		if len(metaBytes) > 0 { _ = json.Unmarshal(metaBytes, &meta) }
		result = append(result, &graph.Node{ID: id, Type: graph.NodeType(typ), Name: name, Description: desc, Operation: graph.OperationType(op), Metadata: meta, CreatedAt: createdAt, UpdatedAt: updatedAt})
	}
	return result, rows.Err()
}

func (s *PostgresStorage) FindEdgesBySource(sourceID string) ([]*graph.Edge, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT id, source_id, target_id, description, metadata, created_at FROM provenance_edges WHERE source_id=$1`, sourceID)
	if err != nil { return nil, err }
	defer rows.Close()
	var result []*graph.Edge
	for rows.Next() {
		var id, src, tgt, desc string
		var metaBytes []byte
		var createdAt time.Time
		if err := rows.Scan(&id, &src, &tgt, &desc, &metaBytes, &createdAt); err != nil { return nil, err }
		var meta map[string]interface{}
		if len(metaBytes) > 0 { _ = json.Unmarshal(metaBytes, &meta) }
		result = append(result, &graph.Edge{ID: id, SourceID: src, TargetID: tgt, Description: desc, Metadata: meta, CreatedAt: createdAt})
	}
	return result, rows.Err()
}

func (s *PostgresStorage) FindEdgesByTarget(targetID string) ([]*graph.Edge, error) {
	ctx := context.Background()
	rows, err := s.pool.Query(ctx, `SELECT id, source_id, target_id, description, metadata, created_at FROM provenance_edges WHERE target_id=$1`, targetID)
	if err != nil { return nil, err }
	defer rows.Close()
	var result []*graph.Edge
	for rows.Next() {
		var id, src, tgt, desc string
		var metaBytes []byte
		var createdAt time.Time
		if err := rows.Scan(&id, &src, &tgt, &desc, &metaBytes, &createdAt); err != nil { return nil, err }
		var meta map[string]interface{}
		if len(metaBytes) > 0 { _ = json.Unmarshal(metaBytes, &meta) }
		result = append(result, &graph.Edge{ID: id, SourceID: src, TargetID: tgt, Description: desc, Metadata: meta, CreatedAt: createdAt})
	}
	return result, rows.Err()
}

func (s *PostgresStorage) Close() error {
	if s.pool == nil { return errors.New("postgres pool is nil") }
	s.pool.Close()
	return nil
}
