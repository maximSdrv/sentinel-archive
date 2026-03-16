package integration_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"sentinel-archive-api/internal/db/models"
)

var testDB *gorm.DB

func TestMain(m *testing.M) {
	ctx := context.Background()

	// Colima compatibility: set DOCKER_HOST if colima socket exists and DOCKER_HOST is not set.
	if os.Getenv("DOCKER_HOST") == "" {
		colimaSocket := os.Getenv("HOME") + "/.colima/default/docker.sock"
		if _, err := os.Stat(colimaSocket); err == nil {
			os.Setenv("DOCKER_HOST", "unix://"+colimaSocket)
		}
	}
	// Disable Ryuk reaper — it can't reach the host through colima's network.
	// Cleanup is handled explicitly via defer pgContainer.Terminate(ctx).
	os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")

	pgContainer, err := tcpostgres.Run(ctx,
		"postgres:16-alpine",
		tcpostgres.WithDatabase("testdb"),
		tcpostgres.WithUsername("test"),
		tcpostgres.WithPassword("test"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to start postgres container: %v\n", err)
		os.Exit(1)
	}
	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable", "TimeZone=UTC")
	if err != nil {
		pgContainer.Terminate(ctx) //nolint:errcheck
		fmt.Fprintf(os.Stderr, "failed to get connection string: %v\n", err)
		os.Exit(1)
	}

	testDB, err = gorm.Open(gormpostgres.Open(dsn), &gorm.Config{})
	if err != nil {
		pgContainer.Terminate(ctx) //nolint:errcheck
		fmt.Fprintf(os.Stderr, "failed to connect to test db: %v\n", err)
		os.Exit(1)
	}

	if err := testDB.AutoMigrate(&models.Suppression{}, &models.Alarm{}); err != nil {
		pgContainer.Terminate(ctx) //nolint:errcheck
		fmt.Fprintf(os.Stderr, "failed to migrate: %v\n", err)
		os.Exit(1)
	}

	code := m.Run()
	pgContainer.Terminate(ctx) //nolint:errcheck
	os.Exit(code)
}
