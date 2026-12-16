package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/workflows"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("scan-due-libraries", workflows.ScanDueLibraries).EveryMinute().WithoutOverlapping()
}
