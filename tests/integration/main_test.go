package integration_test

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"app/tests/testsupport"
)

var databaseURL string

func TestMain(m *testing.M) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	container, err := testsupport.StartPostgres(ctx)
	cancel()
	if err != nil {
		fmt.Fprintf(os.Stderr, "integration PostgreSQL: %v\n", err)
		os.Exit(1)
	}
	databaseURL = container.URL

	code := m.Run()
	if err := container.Terminate(); err != nil {
		fmt.Fprintf(os.Stderr, "terminate integration PostgreSQL: %v\n", err)
		if code == 0 {
			code = 1
		}
	}

	os.Exit(code)
}
