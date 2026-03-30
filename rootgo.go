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

// Package rootgo is a Go SDK for the Root Communications chat platform.
// It enables writing bots and other integrations in Go, following the
// same naming conventions as github.com/bwmarrin/discordgo.
package rootgo

import "os"

// New creates a new Session for the given bot token.
//
// Connection parameters are read from environment variables:
//   - DEV_GRPC_IP / DEV_GRPC_PORT — gRPC server address (default: localhost:50051)
//   - COMMUNITY_ID — community UUID the bot operates in
//
// The returned Session is not yet connected; call [Session.Open] to establish
// the gRPC stream and begin receiving events.
//
//	s, err := rootgo.New(os.Getenv("DEV_TOKEN"))
//	s.AddHandler(func(s *rootgo.Session, e *rootgo.ChannelMessageCreate) { … })
//	s.Open()
//	defer s.Close()
func New(token string) (*Session, error) {
	grpcAddr := os.Getenv("DEV_GRPC_IP") + ":" + os.Getenv("DEV_GRPC_PORT")
	if grpcAddr == ":" {
		grpcAddr = "localhost:50051"
	}
	s := &Session{
		Token:        token,
		GrpcAddr:     grpcAddr,
		CommunityID:  os.Getenv("COMMUNITY_ID"),
		StateEnabled: true,
		SyncEvents:   false,
		LogLevel:     LogInformational,
	}
	if s.StateEnabled {
		s.State = NewState()
	}
	return s, nil
}
