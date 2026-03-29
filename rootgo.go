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

// New creates a new Session from the given bot token.
// GrpcAddr defaults to DEV_GRPC_IP:DEV_GRPC_PORT environment variables,
// falling back to localhost:50051 if not set.
// CommunityID defaults to the COMMUNITY_ID environment variable.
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
