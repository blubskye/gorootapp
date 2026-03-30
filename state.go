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

import "sync"

// State is the in-memory cache of community state populated from events.
// Stub — expanded in Task 14.
type State struct {
	sync.RWMutex
	Community *Community
	Members   map[string]*CommunityMember
	Roles     map[string]*Role
	Channels  map[string]*Channel
}

// NewState creates a new empty State cache.
func NewState() *State {
	return &State{
		Members:  make(map[string]*CommunityMember),
		Roles:    make(map[string]*Role),
		Channels: make(map[string]*Channel),
	}
}

// onEvent is called by handleEvent to update the state cache.
// Stub — expanded in Task 14.
func (st *State) onEvent(t string, i interface{}) {}

// Message looks up a cached message by ID. Returns nil, false if not found.
// Stub — expanded in Task 14.
func (st *State) Message(id string) (*Message, bool) {
	st.RLock()
	defer st.RUnlock()
	return nil, false
}
