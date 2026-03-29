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

import (
	"sync"

	"google.golang.org/grpc"

	pb "github.com/blubskye/gorootapp/internal/proto"
)

// Session is a connection to the Root platform. Create with New(), connect with Open().
type Session struct {
	sync.RWMutex

	// Configuration (set before Open())
	Token        string
	GrpcAddr     string
	CommunityID  string
	StateEnabled bool
	SyncEvents   bool
	LogLevel     int

	// Populated by Open()
	State        *State
	DataStore    *DataStore
	JobScheduler *JobScheduler

	// unexported gRPC state
	conn      *grpc.ClientConn
	stream    pb.AppMessageHostGrpcService_BidiMessagingClient
	listening chan struct{}
	sequence  int64

	// unexported service clients (populated by Open())
	msgClient        pb.MessageGrpcServiceClient
	chanClient       pb.ChannelGrpcServiceClient
	chanGroupClient  pb.ChannelGroupGrpcServiceClient
	communityClient  pb.CommunityGrpcServiceClient
	memberClient     pb.CommunityMemberGrpcServiceClient
	banClient        pb.CommunityMemberBanGrpcServiceClient
	roleClient       pb.CommunityRoleGrpcServiceClient
	memberRoleClient pb.CommunityMemberRoleGrpcServiceClient
	accessRuleClient pb.AccessRuleGrpcServiceClient
	fileClient       pb.FileGrpcServiceClient
	webRtcClient     pb.WebRtcGrpcServiceClient

	// Event handlers
	handlersMu   sync.RWMutex
	handlers     map[string][]*eventHandlerInstance
	onceHandlers map[string][]*eventHandlerInstance
}

// log emits a log message if msgL <= s.LogLevel.
func (s *Session) log(msgL int, format string, a ...interface{}) {
	if msgL > s.LogLevel {
		return
	}
	Logger(msgL, 0, format, a...)
}
