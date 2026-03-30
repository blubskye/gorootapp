// Copyright 2026 blubskye
// SPDX-License-Identifier: AGPL-3.0-or-later

package rootgo

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"sync"
	"time"
)

// JobScheduler runs recurring and one-shot jobs, firing JobFired events.
type JobScheduler struct {
	mu      sync.Mutex
	session *Session
	jobs    map[string]*jobEntry
}

type jobEntry struct {
	job   Job
	timer *time.Timer
}

func newJobScheduler(s *Session) *JobScheduler {
	return &JobScheduler{
		session: s,
		jobs:    make(map[string]*jobEntry),
	}
}

func (js *JobScheduler) stop() {
	js.mu.Lock()
	defer js.mu.Unlock()
	for _, e := range js.jobs {
		e.timer.Stop()
	}
}

func newJobID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return uuidEncode(
		binary.BigEndian.Uint64(b[0:8]),
		binary.BigEndian.Uint64(b[8:16]),
	)
}

// Create schedules a new job.
func (js *JobScheduler) Create(req JobCreateRequest) (*Job, error) {
	now := time.Now()
	if req.Schedule.Start.IsZero() {
		return nil, fmt.Errorf("rootgo: job schedule start time required")
	}
	job := Job{
		ID:           newJobID(),
		ResourceID:   req.ResourceID,
		Tag:          req.Tag,
		Schedule:     req.Schedule,
		NextFireTime: req.Schedule.Start,
	}
	delay := job.NextFireTime.Sub(now)
	if delay < 0 {
		delay = 0
	}
	entry := &jobEntry{job: job}
	entry.timer = time.AfterFunc(delay, func() { js.fire(job.ID) })

	js.mu.Lock()
	js.jobs[job.ID] = entry
	js.mu.Unlock()
	return &job, nil
}

func (js *JobScheduler) fire(id string) {
	js.mu.Lock()
	entry, ok := js.jobs[id]
	if !ok {
		js.mu.Unlock()
		return
	}
	job := entry.job

	var nextDelay time.Duration
	switch job.Schedule.Interval {
	case JobIntervalDaily:
		nextDelay = 24 * time.Hour
	case JobIntervalWeekly:
		nextDelay = 7 * 24 * time.Hour
	case JobIntervalMonthly:
		nextDelay = 30 * 24 * time.Hour
	case JobIntervalYearly:
		nextDelay = 365 * 24 * time.Hour
	}

	now := time.Now()
	if nextDelay > 0 && (job.Schedule.End == nil || now.Add(nextDelay).Before(*job.Schedule.End)) {
		job.NextFireTime = now.Add(nextDelay)
		entry.job = job
		entry.timer.Reset(nextDelay)
	} else {
		delete(js.jobs, id)
	}
	js.mu.Unlock()

	jobCopy := job
	js.session.handleEvent("JobFired", &JobFired{&jobCopy})
}

// Get returns a job by ID.
func (js *JobScheduler) Get(id string) (*Job, error) {
	js.mu.Lock()
	defer js.mu.Unlock()
	if e, ok := js.jobs[id]; ok {
		j := e.job
		return &j, nil
	}
	return nil, ErrStateNotFound
}

// Delete cancels and removes a job.
func (js *JobScheduler) Delete(id string) error {
	js.mu.Lock()
	defer js.mu.Unlock()
	if e, ok := js.jobs[id]; ok {
		e.timer.Stop()
		delete(js.jobs, id)
		return nil
	}
	return ErrStateNotFound
}

// List returns all scheduled jobs.
func (js *JobScheduler) List() ([]*Job, error) {
	js.mu.Lock()
	defer js.mu.Unlock()
	out := make([]*Job, 0, len(js.jobs))
	for _, e := range js.jobs {
		j := e.job
		out = append(out, &j)
	}
	return out, nil
}

// ListByTag returns all jobs with the given tag.
func (js *JobScheduler) ListByTag(tag string) ([]*Job, error) {
	js.mu.Lock()
	defer js.mu.Unlock()
	var out []*Job
	for _, e := range js.jobs {
		if e.job.Tag == tag {
			j := e.job
			out = append(out, &j)
		}
	}
	return out, nil
}

// Edit updates an existing job's schedule.
func (js *JobScheduler) Edit(job *Job) error {
	js.mu.Lock()
	defer js.mu.Unlock()
	e, ok := js.jobs[job.ID]
	if !ok {
		return ErrStateNotFound
	}
	e.timer.Stop()
	delay := time.Until(job.Schedule.Start)
	if delay < 0 {
		delay = 0
	}
	e.job = *job
	e.timer.Reset(delay)
	return nil
}
