// Copyright 2026 blubskye
//
// This file is part of gorootapp.
//
// gorootapp is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// gorootapp is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with gorootapp.  If not, see <https://www.gnu.org/licenses/>.

package rootgo

// JobScheduler schedules periodic and one-time jobs.
// Stub — expanded in Task 16.
type JobScheduler struct{}

// newJobScheduler creates a new JobScheduler bound to the given session.
// Stub — expanded in Task 16.
func newJobScheduler(s *Session) *JobScheduler {
	return &JobScheduler{}
}

// stop shuts down the scheduler and cancels pending jobs.
// Stub — expanded in Task 16.
func (js *JobScheduler) stop() {}
