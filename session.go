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
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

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
	wg        sync.WaitGroup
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

// tokenCreds implements grpc.PerRPCCredentials using the bot token.
type tokenCreds struct{ token string }

func (t tokenCreds) GetRequestMetadata(_ context.Context, _ ...string) (map[string]string, error) {
	return map[string]string{"authorization": t.token}, nil
}
func (t tokenCreds) RequireTransportSecurity() bool { return false }

// callCtx returns a context with the bot token attached as gRPC metadata.
func (s *Session) callCtx() context.Context {
	return metadata.AppendToOutgoingContext(context.Background(), "authorization", s.Token)
}

// Open dials gRPC, starts the BidiMessaging event stream, loads initial state,
// and fires a synthetic Connect event.
func (s *Session) Open() error {
	s.Lock()

	if s.listening != nil {
		s.Unlock()
		return ErrAlreadyOpen
	}

	// Dial gRPC
	conn, err := grpc.NewClient(s.GrpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(tokenCreds{token: s.Token}),
	)
	if err != nil {
		s.Unlock()
		return fmt.Errorf("rootgo: dial %s: %w", s.GrpcAddr, err)
	}
	s.conn = conn

	// Build service clients
	s.msgClient = pb.NewMessageGrpcServiceClient(conn)
	s.chanClient = pb.NewChannelGrpcServiceClient(conn)
	s.chanGroupClient = pb.NewChannelGroupGrpcServiceClient(conn)
	s.communityClient = pb.NewCommunityGrpcServiceClient(conn)
	s.memberClient = pb.NewCommunityMemberGrpcServiceClient(conn)
	s.banClient = pb.NewCommunityMemberBanGrpcServiceClient(conn)
	s.roleClient = pb.NewCommunityRoleGrpcServiceClient(conn)
	s.memberRoleClient = pb.NewCommunityMemberRoleGrpcServiceClient(conn)
	s.accessRuleClient = pb.NewAccessRuleGrpcServiceClient(conn)
	s.fileClient = pb.NewFileGrpcServiceClient(conn)
	s.webRtcClient = pb.NewWebRtcGrpcServiceClient(conn)

	// Open BidiMessaging stream
	msgHostClient := pb.NewAppMessageHostGrpcServiceClient(conn)
	stream, err := msgHostClient.BidiMessaging(s.callCtx())
	if err != nil {
		s.Unlock()
		conn.Close()
		return fmt.Errorf("rootgo: BidiMessaging: %w", err)
	}
	s.stream = stream

	// Initialize DataStore
	dbPath := os.Getenv("DATABASE_CONFIG")
	if dbPath == "" {
		dbPath = "./rootgo.db"
	}
	ds, err := openDataStore(dbPath)
	if err != nil {
		s.Unlock()
		conn.Close()
		return fmt.Errorf("rootgo: datastore: %w", err)
	}
	s.DataStore = ds

	// Initialize JobScheduler
	s.JobScheduler = newJobScheduler(s)

	// Load initial state
	if s.StateEnabled && s.CommunityID != "" {
		if err := s.loadInitialState(); err != nil {
			s.log(LogWarning, "loadInitialState: %v", err)
		}
	}

	s.listening = make(chan struct{})
	s.wg.Add(1)
	go s.heartbeat()
	go s.listen()

	s.Unlock() // release before firing event so handlers can read session fields
	s.handleEvent("Connect", &Connect{})
	return nil
}

// loadInitialState fetches community members and roles to seed the State cache.
func (s *Session) loadInitialState() error {
	if s.State == nil {
		return nil
	}
	u, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	resp, err := s.communityClient.GetExtended(s.callCtx(), &pb.CommunityGetExtendedRequest{CommunityId: u})
	if err != nil {
		return wrapGRPCError(err)
	}
	s.State.Lock()
	defer s.State.Unlock()
	s.State.Community = &Community{
		ID:   uuidFromProto(resp.Id),
		Name: resp.Name,
	}
	for _, m := range resp.CommunityMembers {
		mem := memberExtFromProto(s.CommunityID, m)
		s.State.Members[mem.UserID] = mem
	}
	for _, r := range resp.CommunityRoles {
		role := roleFromProto(s.CommunityID, r)
		s.State.Roles[role.ID] = role
	}
	return nil
}

// Close closes the event stream and gRPC connection, fires a Disconnect event.
func (s *Session) Close() error {
	s.Lock()

	if s.listening == nil {
		s.Unlock()
		return ErrNotOpen
	}

	close(s.listening)
	s.listening = nil
	s.Unlock()         // release lock while waiting so heartbeat can exit cleanly
	s.wg.Wait()        // wait for heartbeat to drain before CloseSend
	s.Lock()

	if s.stream != nil {
		if err := s.stream.CloseSend(); err != nil {
			s.log(LogWarning, "Close: CloseSend: %v", err)
		}
	}
	if s.DataStore != nil {
		s.DataStore.close()
	}
	if s.JobScheduler != nil {
		s.JobScheduler.stop()
	}

	var connErr error
	if s.conn != nil {
		connErr = s.conn.Close()
		s.conn = nil
	}

	s.Unlock() // release before firing event
	s.handleEvent("Disconnect", &Disconnect{})
	return connErr
}

// heartbeat sends periodic pings on the BidiMessaging stream to keep it alive.
func (s *Session) heartbeat() {
	defer s.wg.Done()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.listening:
			return
		case <-ticker.C:
			s.Lock()
			seq := s.sequence
			s.sequence++
			stream := s.stream
			s.Unlock()
			if stream == nil {
				return
			}
			msg := &pb.AppRpcMessageToClient{
				SequenceNumber: seq,
				MessageType:    0, // heartbeat
			}
			if err := stream.Send(msg); err != nil {
				s.log(LogWarning, "heartbeat send: %v", err)
				return
			}
		}
	}
}

// listen is added in Task 11 — stub so package compiles.
func (s *Session) listen() {
	// TODO: implemented in Task 11
	<-s.listening
}

// memberExtFromProto converts a proto CommunityMemberExtendedResponse to CommunityMember.
// Stub helper — state.go (Task 14) will use a richer version.
func memberExtFromProto(communityID string, m *pb.CommunityMemberExtendedResponse) *CommunityMember {
	mem := &CommunityMember{
		UserID:      uuidFromProto(m.UserId),
		CommunityID: communityID,
		Nickname:    m.Nickname,
	}
	for _, rid := range m.CommunityRoleIds {
		mem.RoleIDs = append(mem.RoleIDs, uuidFromProto(rid))
	}
	if m.SubscribedAt != nil {
		mem.JoinedAt = m.SubscribedAt.AsTime()
	}
	return mem
}

// roleFromProto converts a proto CommunityRoleResponse to Role.
// Stub helper — state.go (Task 14) will use a richer version.
func roleFromProto(communityID string, r *pb.CommunityRoleResponse) *Role {
	return &Role{
		ID:          uuidFromProto(r.Id),
		CommunityID: communityID,
		Name:        r.Name,
		ColorHex:    r.ColorHex,
		Position:    r.Position,
	}
}
