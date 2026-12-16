package e2e_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"app/catalog"
	"app/tests"
	"app/tests/testsupport"
)

type cliResult struct {
	stdout string
	stderr string
	code   int
}

type cliRunner struct {
	binary string
	root   string
	env    []string
}

func TestCLIAddsScansAndExportsARealPostgresLibrary(t *testing.T) {
	// Given
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	container, err := testsupport.StartPostgres(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := container.Terminate(); err != nil {
			t.Errorf("terminate PostgreSQL: %v", err)
		}
	})

	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "saki")
	build := exec.CommandContext(ctx, "go", "build", "-o", binary, ".")
	build.Dir = root
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	runner := cliRunner{
		binary: binary,
		root:   root,
		env: []string{
			"APP_ENV=testing",
			"APP_DEBUG=true",
			"APP_KEY=01234567890123456789012345678901",
			"APP_URL=http://127.0.0.1",
			"BROADCAST_CONNECTION=discard",
			"CACHE_STORE=memory",
			"DATABASE_URL=" + container.URL,
			"INERTIA_SSR=false",
			"LOG_LEVEL=error",
			"OTEL_SDK_DISABLED=true",
			"QUEUE_CONNECTION=sync",
			"SESSION_DRIVER=memory",
			"WORKFLOW_STORE=memory",
		},
	}
	libraryRoot := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(libraryRoot, "Hoshi no Tabi v01.cbz"),
		tests.CBZ(t, map[string][]byte{"1.png": []byte("page-one"), "2.png": []byte("page-two")}),
		0o644,
	); err != nil {
		t.Fatal(err)
	}

	// When
	assertCLIExit(t, runner.run(ctx, "migrate", "--force"), 0)
	assertCLIExit(t, runner.run(ctx, "library:add", "--help"), 0)
	assertCLIExit(t, runner.run(ctx, "library:add", filepath.Join(libraryRoot, "missing")), 1)
	assertCLIExit(t, runner.run(ctx, "library:add", "--name=E2E Library", libraryRoot), 0)
	assertCLIExit(t, runner.run(ctx, "library:scan", "--sync"), 0)
	exported := runner.run(ctx, "catalog:export")
	assertCLIExit(t, exported, 0)

	// Then
	var document catalog.Document
	if err := json.Unmarshal([]byte(exported.stdout), &document); err != nil {
		t.Fatalf("decode catalog export: %v\nstdout=%s\nstderr=%s", err, exported.stdout, exported.stderr)
	}
	if len(document.Libraries) != 1 || document.Libraries[0].Path != libraryRoot {
		t.Fatalf("libraries=%+v", document.Libraries)
	}
	if len(document.Series) != 1 || document.Series[0].Title != "Hoshi no Tabi" {
		t.Fatalf("series=%+v", document.Series)
	}
	if len(document.Releases) != 1 || document.Releases[0].PageCount != 2 {
		t.Fatalf("releases=%+v", document.Releases)
	}
}

func (r cliRunner) run(ctx context.Context, args ...string) cliResult {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	command := exec.CommandContext(ctx, r.binary, args...)
	command.Dir = r.root
	command.Env = r.env
	command.Stdout = &stdout
	command.Stderr = &stderr

	err := command.Run()
	code := 0
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		code = -1
	}

	return cliResult{stdout: stdout.String(), stderr: stderr.String(), code: code}
}

func assertCLIExit(t *testing.T, result cliResult, expected int) {
	t.Helper()
	if result.code != expected {
		t.Fatalf("exit=%d want=%d\nstdout=%s\nstderr=%s", result.code, expected, result.stdout, result.stderr)
	}
}
