package integration

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/purushothdl/gochat-backend/internal/database"
	_ "github.com/lib/pq"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestDatabase holds the test container and database connection
type TestDatabase struct {
	Container *postgres.PostgresContainer
	Pool      *pgxpool.Pool
	IsMock    bool // Flag to indicate if this is a mock database
}

// NewTestDatabase creates a new PostgreSQL container for testing
func NewTestDatabase(ctx context.Context) (*TestDatabase, error) {
	// Check if we should skip Docker (for Windows without Docker support)
	if os.Getenv("SKIP_DOCKER_TESTS") == "true" {
		log.Printf("Warning: SKIP_DOCKER_TESTS is set, using mock database")
		return &TestDatabase{
			Container: nil,
			Pool:      nil,
			IsMock:    true,
		}, nil
	}

	// Try to create a real container first with panic recovery
	var postgresContainer *postgres.PostgresContainer
	var err error
	
	func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Warning: Docker panic recovered, using mock database: %v", r)
				err = fmt.Errorf("docker panic: %v", r)
			}
		}()
		
		postgresContainer, err = postgres.RunContainer(ctx,
			testcontainers.WithImage("postgres:15-alpine"),
			postgres.WithDatabase("testdb"),
			postgres.WithUsername("testuser"),
			postgres.WithPassword("testpass"),
			testcontainers.WithWaitStrategy(
				wait.ForLog("database system is ready to accept connections").
					WithOccurrence(2).
					WithStartupTimeout(5*time.Minute),
			),
		)
	}()
	
	if err != nil || postgresContainer == nil {
		// If Docker fails, fall back to mock database
		log.Printf("Warning: Failed to start PostgreSQL container, using mock database: %v", err)
		return &TestDatabase{
			Container: nil,
			Pool:      nil,
			IsMock:    true,
		}, nil
	}

	// Get connection string
	connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		postgresContainer.Terminate(ctx)
		return nil, fmt.Errorf("failed to get connection string: %w", err)
	}

	// Connect to database using pgxpool
	poolConfig, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		postgresContainer.Terminate(ctx)
		return nil, fmt.Errorf("failed to parse connection config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		postgresContainer.Terminate(ctx)
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Ping the database to ensure connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		postgresContainer.Terminate(ctx)
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &TestDatabase{
		Container: postgresContainer,
		Pool:      pool,
		IsMock:    false,
	}, nil
}

// ConnectToDB creates a standard SQL database connection for libraries that need it
func (td *TestDatabase) ConnectToDB() (*sql.DB, error) {
	if td.IsMock {
		return nil, fmt.Errorf("mock database does not support SQL connections")
	}

	connStr, err := td.Container.ConnectionString(context.Background(), "sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf("failed to get connection string: %w", err)
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Ping the database to ensure connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// RunMigrations runs database migrations using the embedded migration system
func (td *TestDatabase) RunMigrations() error {
	if td.IsMock {
		// Mock database - skip migrations
		return nil
	}

	migrationRunner := database.NewMigrationRunner(td.Pool)
	
	// Set the migration directory to use embedded files
	migrationRunner.SetMigrationDir("internal/infrastructure/postgres/migrations")
	
	if err := migrationRunner.RunMigrations(); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	
	return nil
}

// Cleanup terminates the container and closes connections
func (td *TestDatabase) Cleanup(ctx context.Context) {
	if td.Pool != nil {
		td.Pool.Close()
	}
	if td.Container != nil {
		if err := td.Container.Terminate(ctx); err != nil {
			log.Printf("Warning: failed to terminate container: %v", err)
		}
	}
}

// GetConnectionPool returns the pgxpool for direct database access
func (td *TestDatabase) GetConnectionPool() *pgxpool.Pool {
	return td.Pool
}

// IsAvailable returns true if the database is available for use
func (td *TestDatabase) IsAvailable() bool {
	return !td.IsMock && td.Pool != nil
}