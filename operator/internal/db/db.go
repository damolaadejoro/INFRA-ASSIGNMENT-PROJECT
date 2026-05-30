// internal/db/client.go
// Connects to PostgreSQL (RDS) using credentials from AWS Secrets Manager
// and persists ConfigMap data.

package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	_ "github.com/lib/pq"
)

// Client wraps a *sql.DB and exposes ConfigMap persistence methods.
type Client struct {
	db *sql.DB
}

// rdsSecret matches the JSON stored in Secrets Manager by RDS managed passwords.
type rdsSecret struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	DBName   string `json:"dbname"`
}

// New fetches credentials from Secrets Manager and opens a DB connection.
func New(ctx context.Context) (*Client, error) {
	secretARN := os.Getenv("RDS_SECRET_ARN")
	if secretARN == "" {
		return nil, fmt.Errorf("RDS_SECRET_ARN env var not set")
	}

	// Load AWS config (uses IRSA when running in-cluster)
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Fetch secret
	sm := secretsmanager.NewFromConfig(cfg)
	out, err := sm.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: &secretARN,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get secret %s: %w", secretARN, err)
	}

	var secret rdsSecret
	if err := json.Unmarshal([]byte(*out.SecretString), &secret); err != nil {
		return nil, fmt.Errorf("failed to parse secret JSON: %w", err)
	}

	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=require",
		secret.Host, secret.Port, secret.Username, secret.Password, secret.DBName,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open DB: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping DB: %w", err)
	}

	c := &Client{db: db}
	if err := c.migrate(ctx); err != nil {
		return nil, fmt.Errorf("migration failed: %w", err)
	}

	return c, nil
}

// migrate creates the configmaps table if it doesn't exist.
func (c *Client) migrate(ctx context.Context) error {
	_, err := c.db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS mirrored_configmaps (
			id                BIGSERIAL PRIMARY KEY,
			name              TEXT NOT NULL,
			source_namespace  TEXT NOT NULL,
			target_namespace  TEXT NOT NULL,
			mirror_cr_name    TEXT NOT NULL,
			mirror_cr_namespace TEXT NOT NULL,
			data              JSONB NOT NULL DEFAULT '{}',
			updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (name, source_namespace, target_namespace)
		);
	`)
	return err
}

// UpsertConfigMap inserts or updates a ConfigMap record in RDS.
func (c *Client) UpsertConfigMap(
	name, sourceNS, targetNS string,
	data map[string]string,
	mirrorName, mirrorNS string,
) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal configmap data: %w", err)
	}

	_, err = c.db.Exec(`
		INSERT INTO mirrored_configmaps
			(name, source_namespace, target_namespace, mirror_cr_name, mirror_cr_namespace, data, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (name, source_namespace, target_namespace)
		DO UPDATE SET
			data                = EXCLUDED.data,
			mirror_cr_name      = EXCLUDED.mirror_cr_name,
			mirror_cr_namespace = EXCLUDED.mirror_cr_namespace,
			updated_at          = NOW()
	`, name, sourceNS, targetNS, mirrorName, mirrorNS, jsonData)
	return err
}

// Close closes the underlying DB connection.
func (c *Client) Close() error {
	return c.db.Close()
}