// Copyright 2026 blubskye
// SPDX-License-Identifier: AGPL-3.0-or-later

package rootgo

import (
	"testing"
	"time"
)

func TestJobSchedulerOneShot(t *testing.T) {
	s, _ := New("testtoken")
	fired := make(chan *Job, 1)
	s.AddHandler(func(_ *Session, e *JobFired) {
		fired <- e.Job
	})
	s.JobScheduler = newJobScheduler(s)

	start := time.Now().Add(50 * time.Millisecond)
	job, err := s.JobScheduler.Create(JobCreateRequest{
		ResourceID: "test-resource",
		Tag:        "test",
		Schedule:   JobSchedule{Start: start, Interval: JobIntervalOneTime},
	})
	if err != nil {
		t.Fatal(err)
	}

	select {
	case j := <-fired:
		if j.ID != job.ID {
			t.Errorf("fired job ID %q != created %q", j.ID, job.ID)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("job did not fire within 500ms")
	}
}

func TestJobSchedulerListByTag(t *testing.T) {
	s, _ := New("testtoken")
	s.JobScheduler = newJobScheduler(s)
	future := time.Now().Add(time.Hour)
	s.JobScheduler.Create(JobCreateRequest{Tag: "foo", ResourceID: "r1", Schedule: JobSchedule{Start: future}})
	s.JobScheduler.Create(JobCreateRequest{Tag: "foo", ResourceID: "r2", Schedule: JobSchedule{Start: future}})
	s.JobScheduler.Create(JobCreateRequest{Tag: "bar", ResourceID: "r3", Schedule: JobSchedule{Start: future}})
	jobs, _ := s.JobScheduler.ListByTag("foo")
	if len(jobs) != 2 {
		t.Errorf("got %d, want 2", len(jobs))
	}
}
