package testsupport

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/testcontainers/testcontainers-go"
	_ "github.com/testcontainers/testcontainers-go/modules/podman"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

type Postgres struct {
	container *postgres.PostgresContainer
	URL       string
}

func StartPostgres(ctx context.Context) (*Postgres, error) {
	configureContainerRuntime()

	container, err := postgres.Run(
		ctx,
		"postgres:17-alpine",
		postgres.WithDatabase("saki"),
		postgres.WithUsername("saki"),
		postgres.WithPassword("saki"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, fmt.Errorf("start PostgreSQL container: %w", err)
	}

	url, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = testcontainers.TerminateContainer(container)
		return nil, fmt.Errorf("read PostgreSQL connection string: %w", err)
	}

	return &Postgres{container: container, URL: url}, nil
}

func (p *Postgres) Terminate() error {
	return testcontainers.TerminateContainer(p.container)
}

func configureContainerRuntime() {
	if os.Getenv("TESTCONTAINERS_PROVIDER") == "podman" {
		configurePodman()
		return
	}
	if os.Getenv("TESTCONTAINERS_PROVIDER") != "" || os.Getenv("DOCKER_HOST") != "" {
		return
	}

	socket := filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "podman", "podman.sock")
	if info, err := os.Stat(socket); err == nil && info.Mode()&os.ModeSocket != 0 { // #nosec G703 -- fixed socket path under XDG_RUNTIME_DIR
		_ = os.Setenv("TESTCONTAINERS_PROVIDER", "podman")
		configurePodman()
	}
}

func configurePodman() {
	if os.Getenv("DOCKER_HOST") == "" {
		socket := filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "podman", "podman.sock")
		_ = os.Setenv("DOCKER_HOST", "unix://"+socket)
	}
	if os.Getenv("TESTCONTAINERS_RYUK_DISABLED") == "" {
		_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	}
}
