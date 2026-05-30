// internal/db/db.go
// Handles all PostgreSQL (RDS) interactions.
// The operator saves mirrored ConfigMap data here for auditing/history.

package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// Client wraps a PostgreSQL connection
type Client struct {
	db *sql.DB
}

// ConfigMapRecord is what we persist to RDS for each mirrored ConfigMap
type ConfigMapRecord struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	SourceNamespace  string    `json:"source_namespace"`
	TargetNamespace  string    `json:"target_namespace"`
	Data             string    `json:"data"` // JSON-encoded map[string]string
	MirrorName       string    `json:"mirror_name"`
	MirrorNamespace  string    `json:"mirror_namespace"`
	SyncedAt         time.Time `json:"synced_at"`
}

// NewClient creates a new DB client using environment variables for credentials.
// Expected env vars:
//   DB_HOST, DB_PORT, DB_NAME, DB_USER, DB_PASSWORD, DB_SSLMODE

func NewClient() (*Client, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s dbname=%s user=%s password=%s sslmode=%s",
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_NAME", "configmirror"),
		getEnv("DB_USER", "pawapay_admin"),
		os.Getenv("DB_PASSWORD"), // Never has a default — must be set
		getEnv("DB_SSLMODE", "require"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open DB connection: %w", err)
	}

	// Verify connection is alive
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping DB: %w", err)
	}

	// Connection pool settings
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &Client{db: db}, nil
}

// Migrate creates the required table if it doesn't exist.
// Call this once at operator startup.
func (c *Client) Migrate() error {
	query := `
	CREATE TABLE IF NOT EXISTS mirrored_configmaps (
		id               SERIAL PRIMARY KEY,
		name             VARCHAR(253)  NOT NULL,
		source_namespace VARCHAR(63)   NOT NULL,
		target_namespace VARCHAR(63)   NOT NULL,
		data             JSONB         NOT NULL DEFAULT '{}',
		mirror_name      VARCHAR(253)  NOT NULL,
		mirror_namespace VARCHAR(63)   NOT NULL,
		synced_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

		-- Unique constraint: one row per (configmap, target namespace, mirror CR)
		CONSTRAINT unique_cm_mirror UNIQUE (name, source_namespace, target_namespace, mirror_name)
	);

	-- Index for fast lookups by mirror CR
	CREATE INDEX IF NOT EXISTS idx_mirror_name ON mirrored_configmaps (mirror_name, mirror_namespace);

	-- Index for lookups by ConfigMap name
	CREATE INDEX IF NOT EXISTS idx_cm_name ON mirrored_configmaps (name, source_namespace);
	`

	_, err := c.db.Exec(query)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}
	return nil
}

// UpsertConfigMap inserts or updates a ConfigMap record in RDS.
// Uses ON CONFLICT to handle re-syncs gracefully.
func (c *Client) UpsertConfigMap(
	name, sourceNS, targetNS string,
	data map[string]string,
	mirrorName, mirrorNS string,
) error {
	// Serialize the ConfigMap data to JSON
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal configmap data: %w", err)
	}

	query := `
	INSERT INTO mirrored_configmaps
		(name, source_namespace, target_namespace, data, mirror_name, mirror_namespace, synced_at)
	VALUES
		($1, $2, $3, $4, $5, $6, NOW())
	ON CONFLICT (name, source_namespace, target_namespace, mirror_name)
	DO UPDATE SET
		data      = EXCLUDED.data,
		synced_at = NOW()
	`

	_, err = c.db.Exec(query,
		name, sourceNS, targetNS,
		string(dataJSON),
		mirrorName, mirrorNS,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert configmap %s/%s → %s: %w",
			sourceNS, name, targetNS, err)
	}

	return nil
}

// DeleteConfigMap removes records for a ConfigMap that no longer exists
// or is no longer selected by the mirror.
func (c *Client) DeleteConfigMap(name, sourceNS, mirrorName string) error {
	query := `
	DELETE FROM mirrored_configmaps
	WHERE name = $1
	  AND source_namespace = $2
	  AND mirror_name = $3
	`

	_, err := c.db.Exec(query, name, sourceNS, mirrorName)
	if err != nil {
		return fmt.Errorf("failed to delete configmap record %s/%s: %w",
			sourceNS, name, err)
	}
	return nil
}

// ListByMirror returns all records persisted for a given ConfigMirror CR
func (c *Client) ListByMirror(mirrorName, mirrorNS string) ([]ConfigMapRecord, error) {
	query := `
	SELECT id, name, source_namespace, target_namespace, data, mirror_name, mirror_namespace, synced_at
	FROM mirrored_configmaps
	WHERE mirror_name = $1 AND mirror_namespace = $2
	ORDER BY synced_at DESC
	`

	rows, err := c.db.Query(query, mirrorName, mirrorNS)
	if err != nil {
		return nil, fmt.Errorf("failed to list configmaps for mirror %s: %w", mirrorName, err)
	}
	defer rows.Close()

	var records []ConfigMapRecord
	for rows.Next() {
		var r ConfigMapRecord
		if err := rows.Scan(
			&r.ID, &r.Name, &r.SourceNamespace, &r.TargetNamespace,
			&r.Data, &r.MirrorName, &r.MirrorNamespace, &r.SyncedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		records = append(records, r)
	}

	return records, rows.Err()
}

// Close closes the database connection pool
func (c *Client) Close() error {
	return c.db.Close()
}

// getEnv returns an env var value or a fallback default
func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}