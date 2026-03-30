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

// State is an in-memory cache of community data, updated from events.
type State struct {
	sync.RWMutex
	Community *Community
	Channels  map[string]*Channel
	Members   map[string]*CommunityMember
	Roles     map[string]*Role
	Messages  map[string]*Message // messageID → Message
}

// NewState creates an empty State.
func NewState() *State {
	return &State{
		Channels: make(map[string]*Channel),
		Members:  make(map[string]*CommunityMember),
		Roles:    make(map[string]*Role),
		Messages: make(map[string]*Message),
	}
}

// Channel returns a channel by ID from the cache.
func (st *State) Channel(channelID string) (*Channel, error) {
	st.RLock()
	defer st.RUnlock()
	if c, ok := st.Channels[channelID]; ok {
		return c, nil
	}
	return nil, ErrStateNotFound
}

// Member returns a community member by userID from the cache.
func (st *State) Member(userID string) (*CommunityMember, error) {
	st.RLock()
	defer st.RUnlock()
	if m, ok := st.Members[userID]; ok {
		return m, nil
	}
	return nil, ErrStateNotFound
}

// Role returns a role by ID from the cache.
func (st *State) Role(roleID string) (*Role, error) {
	st.RLock()
	defer st.RUnlock()
	if r, ok := st.Roles[roleID]; ok {
		return r, nil
	}
	return nil, ErrStateNotFound
}

// Message returns a cached message by ID.
func (st *State) Message(messageID string) (*Message, error) {
	st.RLock()
	defer st.RUnlock()
	if m, ok := st.Messages[messageID]; ok {
		return m, nil
	}
	return nil, ErrStateNotFound
}

// onEvent updates the cache when an event fires.
func (st *State) onEvent(t string, i interface{}) {
	st.Lock()
	defer st.Unlock()
	switch t {
	case "ChannelCreate", "ChannelUpdate":
		switch ev := i.(type) {
		case *ChannelCreate:
			st.Channels[ev.Channel.ID] = ev.Channel
		case *ChannelUpdate:
			st.Channels[ev.Channel.ID] = ev.Channel
		}
	case "ChannelDelete":
		if e, ok := i.(*ChannelDelete); ok {
			delete(st.Channels, e.Channel.ID)
		}
	case "ChannelMessageCreate":
		if e, ok := i.(*ChannelMessageCreate); ok {
			st.Messages[e.Message.ID] = e.Message
		}
	case "ChannelMessageUpdate":
		if e, ok := i.(*ChannelMessageUpdate); ok {
			st.Messages[e.Message.ID] = e.Message
		}
	case "ChannelMessageDelete":
		if e, ok := i.(*ChannelMessageDelete); ok {
			delete(st.Messages, e.ID)
		}
	case "CommunityMemberAdd":
		if e, ok := i.(*CommunityMemberAdd); ok {
			if _, exists := st.Members[e.UserID]; !exists {
				st.Members[e.UserID] = &CommunityMember{UserID: e.UserID, CommunityID: e.CommunityID}
			}
		}
	case "CommunityMemberRemove":
		if e, ok := i.(*CommunityMemberRemove); ok {
			delete(st.Members, e.UserID)
		}
	}
}
