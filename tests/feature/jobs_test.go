package feature_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"
	"go.laravel.com/workflowtest"

	"app/events"
	"app/jobs"
	"app/models"
	"app/runs"
	"app/tests"
	"app/workflows"
)

func TestJobsAreIdempotentOnceFinished(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	run, err := runs.Create(client.Context(), "scan", "Scan", lib.ID)
	if err != nil {
		t.Fatal(err)
	}
	job := jobs.ScanLibrary{RunID: run.ID, LibraryID: lib.ID}

	client.Attempt(job).AssertSucceeded()
	client.Attempt(job).AssertSucceeded()

	client.AssertDatabaseCount("job_attempts", 1)
	client.AssertDatabaseCount("releases", 3)
}

func TestACancelledRunStopsAtItsNextCheckpoint(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	run, err := runs.Create(client.Context(), "scan", "Scan", lib.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &run, db.Values{"status": models.RunRunning}); err != nil {
		t.Fatal(err)
	}

	client.From("/jobs").Post(fmt.Sprintf("/jobs/%d/cancellation", run.ID), nil).AssertRedirect("/jobs")
	client.Attempt(jobs.ScanLibrary{RunID: run.ID, LibraryID: lib.ID}).AssertSucceeded()

	client.AssertDatabaseHas("job_runs", db.Values{"id": run.ID, "status": "cancelled"})
	client.AssertDatabaseCount("releases", 0)
}

func TestFailedAttemptsAreRecordedAndTheFinalFailureSticks(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := models.Library{Name: "Gone", Path: t.TempDir() + "/missing"}
	if err := model.Create(client.Context(), &lib); err != nil {
		t.Fatal(err)
	}
	run, err := runs.Create(client.Context(), "scan", "Scan", lib.ID)
	if err != nil {
		t.Fatal(err)
	}
	job := jobs.ScanLibrary{RunID: run.ID, LibraryID: lib.ID}

	client.Attempt(job)
	client.AssertDatabaseHas("job_runs", db.Values{"id": run.ID, "status": "queued", "attempts": 1})
	client.AssertDatabaseHas("job_attempts", db.Values{"job_run_id": run.ID, "number": 1, "status": "failed"})

	if err := job.Failed(client.Context(), errors.New("gave up")); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("job_runs", db.Values{"id": run.ID, "status": "failed", "error": "gave up"})

	client.Get(fmt.Sprintf("/jobs/%d", run.ID)).AssertOK().AssertInertia("Jobs/Show").AssertProp("attempts.0.status", "failed")
}

func TestProgressIsBroadcastLive(t *testing.T) {
	client, _ := tests.SignedIn(t)
	broadcasts := broadcasttest.New(client)
	lib := sampleLibrary(t, client)
	run, err := runs.Create(client.Context(), "scan", "Scan", lib.ID)
	if err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.ScanLibrary{RunID: run.ID, LibraryID: lib.ID}).AssertSucceeded()

	broadcasts.AssertBroadcasted(func(e events.JobRunUpdated, _ broadcasttest.Broadcast) bool {
		return e.Run.ID == run.ID && e.Run.Status == models.RunSucceeded
	})
}

func TestTheScanPipelineScansHashesAndMatches(t *testing.T) {
	client, _ := tests.SignedIn(t)
	httpclienttest.New(client).PreventStrayRequests().Respond("mangaupdates.test/v1/series/search", searchResults())
	lib := sampleLibrary(t, client)
	var pipeline workflows.ScanPipeline
	for _, kind := range []string{"scan", "hash", "match"} {
		run, err := runs.Create(client.Context(), kind, kind, lib.ID)
		if err != nil {
			t.Fatal(err)
		}
		switch kind {
		case "scan":
			pipeline.ScanRunID = run.ID
		case "hash":
			pipeline.HashRunID = run.ID
		default:
			pipeline.MatchRunID = run.ID
		}
	}
	pipeline.LibraryID = lib.ID

	workflowtest.Start(client, pipeline).AssertCompleted().AssertStepRan("scan").AssertStepRan("hash").AssertStepRan("match")

	client.AssertDatabaseCount("releases", 3)
	client.AssertDatabaseMissing("releases", db.Values{"status": "pending"})
	client.AssertDatabaseHas("series", db.Values{"key": "alpha", "match_state": "no_match"})
	for _, id := range []int64{pipeline.ScanRunID, pipeline.HashRunID, pipeline.MatchRunID} {
		client.AssertDatabaseHas("job_runs", db.Values{"id": id, "status": "succeeded"})
	}
}

func TestScanNowStartsThePipelineOnce(t *testing.T) {
	client, _ := tests.SignedIn(t)
	started := workflowtest.New(client)
	lib := sampleLibrary(t, client)

	client.From("/settings").Post(fmt.Sprintf("/libraries/%d/scans", lib.ID), nil).AssertRedirect("/settings")
	client.From("/settings").Post(fmt.Sprintf("/libraries/%d/scans", lib.ID), nil).AssertRedirect("/settings")

	started.AssertStartedTimes[workflows.ScanPipeline](1)
	client.Get("/jobs").AssertOK().AssertInertia("Jobs/Index").AssertProp("runs.total", 3)
}

func TestFullScanStartsSelectedActions(t *testing.T) {
	client, _ := tests.SignedIn(t)
	started := workflowtest.New(client)
	lib := sampleLibrary(t, client)

	client.From("/settings").Post(fmt.Sprintf("/libraries/%d/scans", lib.ID), map[string][]string{
		"mode": {"full"}, "rehash": {"1"}, "metadata": {"1"},
	}).AssertRedirect("/settings")

	started.AssertStarted(func(p workflows.ScanPipeline) bool {
		return p.LibraryID == lib.ID && p.RehashAll && p.MatchAll
	})
}

func TestFullScanRequiresAnAction(t *testing.T) {
	client, _ := tests.SignedIn(t)
	started := workflowtest.New(client)
	lib := sampleLibrary(t, client)

	client.From("/settings").Post(fmt.Sprintf("/libraries/%d/scans", lib.ID), map[string][]string{
		"mode": {"full"},
	}).AssertInvalid("actions")

	started.AssertNothingStarted()
	client.AssertDatabaseCount("job_runs", 0)
}

func TestHashLibraryAllRehashesAReadyRelease(t *testing.T) {
	client, _ := tests.SignedIn(t)
	lib := sampleLibrary(t, client)
	tests.Scan(t, client, &lib)
	before := tests.Release(t, client, "Alpha/Alpha v02.cbz")
	if before.HashedAt == nil {
		t.Fatal("fixture release must already be hashed")
	}
	run, err := runs.Create(client.Context(), "hash", "Rehash", lib.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(2 * time.Minute)

	client.Attempt(jobs.HashLibrary{RunID: run.ID, LibraryID: lib.ID, All: true}).AssertSucceeded()

	after := tests.Release(t, client, before.Path)
	if after.HashedAt == nil || !after.HashedAt.After(*before.HashedAt) {
		t.Fatalf("hashed_at=%v, before=%v", after.HashedAt, before.HashedAt)
	}
	client.AssertDatabaseHas("job_runs", db.Values{"id": run.ID, "progress": 3, "status": models.RunSucceeded})
}

func TestMatchLibraryAllIncludesAnAlreadyMatchedSeries(t *testing.T) {
	client, _ := tests.SignedIn(t)
	httpclienttest.New(client).PreventStrayRequests().Respond("mangaupdates.test/v1/series/search", searchResults(
		map[string]any{"series_id": 101, "title": "Paper Lanterns"},
	))
	series := seriesNamed(t, client, "Paper Lanterns")
	if err := model.Update(client.Context(), &series, db.Values{
		"match_state": models.Matched, "provider": "existing", "provider_id": "canonical",
	}); err != nil {
		t.Fatal(err)
	}
	run, err := runs.Create(client.Context(), "match", "Requery", series.ID)
	if err != nil {
		t.Fatal(err)
	}
	release := tests.Release(t, client, "Paper Lanterns v01.cbz")

	client.Attempt(jobs.MatchLibrary{RunID: run.ID, LibraryID: release.LibraryID, All: true}).AssertSucceeded()

	client.AssertDatabaseHas("metadata_candidates", db.Values{"series_id": series.ID, "external_id": "101"})
	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "match_state": models.Matched, "provider": "existing", "provider_id": "canonical"})
}

func TestFailedRunsCanBeRetried(t *testing.T) {
	client, _ := tests.SignedIn(t)
	httpclienttest.New(client).PreventStrayRequests().Respond("mangaupdates.test/v1/series/search", searchResults())
	series := seriesNamed(t, client, "Paper Lanterns")
	failed := models.JobRun{Kind: "match-series", Label: "Match", SubjectID: &series.ID, Status: models.RunFailed}
	if err := model.Create(client.Context(), &failed); err != nil {
		t.Fatal(err)
	}

	client.Post(fmt.Sprintf("/jobs/%d/retry", failed.ID), nil).AssertRedirectToRoute("jobs.index")

	client.AssertDatabaseHas("job_runs", db.Values{"kind": "match-series", "status": "succeeded", "subject_id": series.ID})
	client.AssertDatabaseHas("series", db.Values{"id": series.ID, "match_state": "no_match"})
}
