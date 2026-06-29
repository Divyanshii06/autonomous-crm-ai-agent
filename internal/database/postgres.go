package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

// InitPostgres initializes a PostgreSQL connection
func InitPostgres() (*sql.DB, error) {
	dbHost := os.Getenv("POSTGRES_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}

	dbPort := os.Getenv("POSTGRES_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	dbUser := os.Getenv("POSTGRES_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}

	dbPassword := os.Getenv("POSTGRES_PASSWORD")
	if dbPassword == "" {
		dbPassword = "postgres"
	}

	dbName := os.Getenv("POSTGRES_DB")
	if dbName == "" {
		dbName = "apexflow"
	}

	psqlInfo := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Printf("Error opening PostgreSQL connection: %v", err)
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	// Test the connection
	if err := db.Ping(); err != nil {
		log.Printf("Error pinging PostgreSQL: %v", err)
		return nil, fmt.Errorf("failed to ping PostgreSQL: %w", err)
	}

	log.Printf("PostgreSQL connected successfully to %s:%s/%s", dbHost, dbPort, dbName)

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	return db, nil
}

// InitPostgresSchema initializes the database schema
func InitPostgresSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS crm_data (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		type VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		metadata JSONB,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS vectors (
		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		crm_data_id UUID REFERENCES crm_data(id) ON DELETE CASCADE,
		vector_data BYTEA NOT NULL,
		dimensions INT NOT NULL,
		metadata JSONB,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_crm_data_type ON crm_data(type);
	CREATE INDEX IF NOT EXISTS idx_vectors_crm_data_id ON vectors(crm_data_id);
	`

	_, err := db.Exec(schema)
	if err != nil {
		log.Printf("Error initializing PostgreSQL schema: %v", err)
		return fmt.Errorf("failed to initialize schema: %w", err)
	}

	log.Println("PostgreSQL schema initialized successfully")
	return nil
}

// InsertCRMData inserts CRM data into PostgreSQL
func InsertCRMData(db *sql.DB, dataType, content string, metadata interface{}) (string, error) {
	var id string
	err := db.QueryRow(
		"INSERT INTO crm_data (type, content, metadata) VALUES ($1, $2, $3) RETURNING id",
		dataType, content, metadata,
	).Scan(&id)

	if err != nil {
		log.Printf("Error inserting CRM data: %v", err)
		return "", fmt.Errorf("failed to insert CRM data: %w", err)
	}

	return id, nil
}

// GetCRMData retrieves CRM data from PostgreSQL
func GetCRMData(db *sql.DB, id string) (map[string]interface{}, error) {
	var dataType, content string
	var metadata interface{}

	err := db.QueryRow(
		"SELECT type, content, metadata FROM crm_data WHERE id = $1",
		id,
	).Scan(&dataType, &content, &metadata)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("CRM data not found with id: %s", id)
		}
		log.Printf("Error retrieving CRM data: %v", err)
		return nil, fmt.Errorf("failed to retrieve CRM data: %w", err)
	}

	return map[string]interface{}{
		"id":       id,
		"type":     dataType,
		"content":  content,
		"metadata": metadata,
	}, nil
}
