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

// EventHandler is the interface all generated event handlers implement.
type EventHandler interface {
	Type() string
	Handle(*Session, interface{})
	New() interface{}
}

type eventHandlerInstance struct {
	eventHandler EventHandler
	lock         sync.Mutex
	removed      bool
}

func (s *Session) addEventHandler(eh EventHandler, once bool) func() {
	s.handlersMu.Lock()
	defer s.handlersMu.Unlock()

	if s.handlers == nil {
		s.handlers = make(map[string][]*eventHandlerInstance)
	}
	if s.onceHandlers == nil {
		s.onceHandlers = make(map[string][]*eventHandlerInstance)
	}

	ehi := &eventHandlerInstance{eventHandler: eh}
	if once {
		s.onceHandlers[eh.Type()] = append(s.onceHandlers[eh.Type()], ehi)
	} else {
		s.handlers[eh.Type()] = append(s.handlers[eh.Type()], ehi)
	}
	return func() {
		ehi.lock.Lock()
		ehi.removed = true
		ehi.lock.Unlock()
		s.removeEventHandlerInstance(eh.Type(), ehi)
	}
}

func (s *Session) removeEventHandlerInstance(t string, ehi *eventHandlerInstance) {
	s.handlersMu.Lock()
	defer s.handlersMu.Unlock()
	for i, h := range s.handlers[t] {
		if h == ehi {
			s.handlers[t] = append(s.handlers[t][:i], s.handlers[t][i+1:]...)
			return
		}
	}
	for i, h := range s.onceHandlers[t] {
		if h == ehi {
			s.onceHandlers[t] = append(s.onceHandlers[t][:i], s.onceHandlers[t][i+1:]...)
			return
		}
	}
}

// AddHandler registers a typed event handler and returns a deregister function.
//
// handler must be a func(*Session, *T) where T is a known event type (e.g.
// *ChannelMessageCreate, *Connect, *VoiceStateUpdate). Passing an unrecognised
// type logs an error and returns a no-op deregister function.
//
// By default handlers run in their own goroutine. Set [Session.SyncEvents] to
// true to run them synchronously — but note that synchronous handlers must not
// call AddHandler or AddHandlerOnce (deadlock).
//
//	remove := s.AddHandler(func(s *rootgo.Session, e *rootgo.ChannelMessageCreate) {
//	    fmt.Println(e.Content)
//	})
//	defer remove()
func (s *Session) AddHandler(handler interface{}) func() {
	eh := handlerForInterface(handler)
	if eh == nil {
		s.log(LogError, "AddHandler: unknown handler type %T", handler)
		return func() {}
	}
	return s.addEventHandler(eh, false)
}

// AddHandlerOnce registers a one-shot handler that fires once then removes itself.
func (s *Session) AddHandlerOnce(handler interface{}) func() {
	eh := handlerForInterface(handler)
	if eh == nil {
		s.log(LogError, "AddHandlerOnce: unknown handler type %T", handler)
		return func() {}
	}
	return s.addEventHandler(eh, true)
}

// handle dispatches an event to all registered handlers of the matching type.
func (s *Session) handle(t string, i interface{}) {
	s.handlersMu.RLock()

	dispatch := func(ehi *eventHandlerInstance) {
		ehi.lock.Lock()
		if ehi.removed {
			ehi.lock.Unlock()
			return
		}
		ehi.lock.Unlock()
		if s.SyncEvents {
			ehi.eventHandler.Handle(s, i)
		} else {
			go ehi.eventHandler.Handle(s, i)
		}
	}

	for _, h := range s.handlers[t] {
		dispatch(h)
	}

	// Snapshot and clear once-handlers under write lock to avoid data race.
	// Lock promotion is not supported, so we release RLock first.
	s.handlersMu.RUnlock()
	s.handlersMu.Lock()
	once := s.onceHandlers[t]
	s.onceHandlers[t] = nil
	s.handlersMu.Unlock()

	for _, h := range once {
		dispatch(h)
	}
}

// handleEvent takes an event type string and value, updates state, then dispatches.
func (s *Session) handleEvent(t string, i interface{}) {
	// Update state if enabled
	if s.StateEnabled && s.State != nil {
		s.State.onEvent(t, i)
	}
	s.handle(t, i)
}
