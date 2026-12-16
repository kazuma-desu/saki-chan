package events

import (
	"go.laravel.com/broadcast"

	"app/models"
)

type JobRunUpdated struct {
	Run models.JobRun `json:"run"`
}

func (JobRunUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private("jobs")}
}

func (JobRunUpdated) BroadcastAs() string { return "JobRunUpdated" }

func (JobRunUpdated) BroadcastNow() bool { return true }
