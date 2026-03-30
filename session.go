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
	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"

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
	// SyncEvents causes event handlers to run synchronously in the listen goroutine.
	// When true, handlers must NOT call AddHandler or AddHandlerOnce (deadlock).
	// Default is false (handlers run in separate goroutines).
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
	s.wg.Add(1)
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

// listen reads from the BidiMessaging stream and dispatches decoded events.
func (s *Session) listen() {
	defer s.wg.Done()
	for {
		select {
		case <-s.listening:
			return
		default:
		}

		msg, err := s.stream.Recv()
		if err != nil {
			select {
			case <-s.listening:
				return
			default:
				s.log(LogWarning, "listen: stream recv: %v", err)
				s.handleEvent("Disconnect", &Disconnect{})
				return
			}
		}

		if err := s.decodePacket(msg.Message); err != nil {
			s.log(LogWarning, "decodePacket: %v", err)
		}
	}
}

// readPacketType reads the packet_type field (field 1, varint) from raw proto bytes.
func readPacketType(data []byte) (int32, bool) {
	for len(data) > 0 {
		num, typ, n := protowire.ConsumeField(data)
		if n < 0 {
			return 0, false
		}
		if num == 1 && typ == protowire.VarintType {
			val, n2 := protowire.ConsumeVarint(data[protowire.SizeTag(1):])
			if n2 < 0 {
				return 0, false
			}
			return int32(val), true
		}
		data = data[n:]
	}
	return 0, false
}

// decodePacket decodes a raw event packet and dispatches the appropriate event.
func (s *Session) decodePacket(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	pt, ok := readPacketType(data)
	if !ok {
		return fmt.Errorf("no packet_type in %d bytes", len(data))
	}

	switch pt {
	case packetTypeChannelMessageCreated:
		var p pb.MessagePacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		msg := messageFromPacket(&p)
		s.handleEvent("ChannelMessageCreate", &ChannelMessageCreate{msg})

	case packetTypeChannelMessageEdited:
		var p pb.MessagePacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		msg := messageFromPacket(&p)
		var before *Message
		if s.StateEnabled && s.State != nil {
			before, _ = s.State.Message(msg.ID)
		}
		s.handleEvent("ChannelMessageUpdate", &ChannelMessageUpdate{Message: msg, BeforeUpdate: before})

	case packetTypeChannelMessageDeleted:
		var p pb.MessageDeletedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("ChannelMessageDelete", &ChannelMessageDelete{
			ID:          uuidFromProto(p.Id),
			ChannelID:   uuidFromProto(p.ContainerId),
			CommunityID: uuidFromProto(p.CommunityId),
		})

	case packetTypeChannelMessageReactionAdd:
		var p pb.MessageReactionPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("ChannelMessageReactionAdd", &ChannelMessageReactionAdd{
			ChannelID:   uuidFromProto(p.ContainerId),
			MessageID:   uuidFromProto(p.MessageId),
			UserID:      uuidFromProto(p.UserId),
			Shortcode:   p.Shortcode,
			CommunityID: uuidFromProto(p.CommunityId),
		})

	case packetTypeChannelMessageReactionDel:
		var p pb.MessageReactionPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("ChannelMessageReactionRemove", &ChannelMessageReactionRemove{
			ChannelID:   uuidFromProto(p.ContainerId),
			MessageID:   uuidFromProto(p.MessageId),
			UserID:      uuidFromProto(p.UserId),
			Shortcode:   p.Shortcode,
			CommunityID: uuidFromProto(p.CommunityId),
		})

	case packetTypeChannelMessagePinCreated:
		var p pb.MessagePacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("ChannelMessagePinCreate", &ChannelMessagePinCreate{
			ChannelID:   uuidFromProto(p.ContainerId),
			MessageID:   uuidFromProto(p.Id),
			CommunityID: uuidFromProto(p.CommunityId),
		})

	case packetTypeChannelMessagePinDeleted:
		var p pb.MessagePacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("ChannelMessagePinDelete", &ChannelMessagePinDelete{
			ChannelID:   uuidFromProto(p.ContainerId),
			MessageID:   uuidFromProto(p.Id),
			CommunityID: uuidFromProto(p.CommunityId),
		})

	case packetTypeChannelMessageTyping:
		var p pb.MessageSetTypingIndicatorPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		if p.IsTyping {
			s.handleEvent("TypingStart", &TypingStart{
				ChannelID:   uuidFromProto(p.ContainerId),
				UserID:      uuidFromProto(p.UserId),
				CommunityID: uuidFromProto(p.CommunityId),
			})
		}

	case packetTypeChannelCreated:
		var p pb.ChannelCreatedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		ch := &Channel{
			ID:          uuidFromProto(p.Id),
			CommunityID: uuidFromProto(p.CommunityId),
			GroupID:     uuidFromProto(p.ChannelGroupId),
			Name:        p.Name,
			Type:        ChannelType(p.ChannelType),
		}
		s.handleEvent("ChannelCreate", &ChannelCreate{ch})

	case packetTypeChannelEdited:
		var p pb.ChannelEditedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		ch := &Channel{
			ID:          uuidFromProto(p.Id),
			CommunityID: uuidFromProto(p.CommunityId),
			GroupID:     uuidFromProto(p.ChannelGroupId),
			Name:        p.Name,
		}
		var beforeCh *Channel
		if s.StateEnabled && s.State != nil {
			beforeCh, _ = s.State.Channel(ch.ID)
		}
		s.handleEvent("ChannelUpdate", &ChannelUpdate{Channel: ch, BeforeUpdate: beforeCh})

	case packetTypeChannelDeleted:
		var p pb.ChannelDeletedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		ch := &Channel{
			ID:          uuidFromProto(p.Id),
			CommunityID: uuidFromProto(p.CommunityId),
			GroupID:     uuidFromProto(p.ChannelGroupId),
		}
		s.handleEvent("ChannelDelete", &ChannelDelete{ch})

	case packetTypeChannelGroupCreated:
		var p pb.ChannelGroupCreatedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		g := &ChannelGroup{ID: uuidFromProto(p.Id), CommunityID: uuidFromProto(p.CommunityId), Name: p.Name}
		s.handleEvent("ChannelGroupCreate", &ChannelGroupCreate{g})

	case packetTypeChannelGroupEdited:
		var p pb.ChannelGroupEditedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		g := &ChannelGroup{ID: uuidFromProto(p.Id), CommunityID: uuidFromProto(p.CommunityId), Name: p.Name}
		s.handleEvent("ChannelGroupUpdate", &ChannelGroupUpdate{g})

	case packetTypeChannelGroupDeleted:
		var p pb.ChannelGroupDeletedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		g := &ChannelGroup{ID: uuidFromProto(p.Id), CommunityID: uuidFromProto(p.CommunityId)}
		s.handleEvent("ChannelGroupDelete", &ChannelGroupDelete{g})

	case packetTypeCommunityMemberAttach:
		var p pb.CommunityMemberAttachPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("CommunityMemberAdd", &CommunityMemberAdd{
			UserID:      uuidFromProto(p.UserId),
			CommunityID: uuidFromProto(p.CommunityId),
		})

	case packetTypeCommunityMemberDetach:
		var p pb.CommunityMemberAttachPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("CommunityMemberRemove", &CommunityMemberRemove{
			UserID:      uuidFromProto(p.UserId),
			CommunityID: uuidFromProto(p.CommunityId),
		})

	case packetTypeCommunityMemberBanCreated:
		var p pb.CommunityMemberBanCreatedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("CommunityMemberBanAdd", &CommunityMemberBanAdd{
			UserID:      uuidFromProto(p.UserId),
			CommunityID: uuidFromProto(p.CommunityId),
		})

	case packetTypeCommunityMemberBanDeleted:
		var p pb.CommunityMemberBanCreatedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("CommunityMemberBanRemove", &CommunityMemberBanRemove{
			UserID:      uuidFromProto(p.UserId),
			CommunityID: uuidFromProto(p.CommunityId),
		})

	case packetTypeCommunityMemberRoleAdded:
		var p pb.CommunityMemberRoleCreatedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		roleID := uuidFromProto(p.CommunityRoleId)
		commID := uuidFromProto(p.CommunityId)
		for _, uid := range p.UserIds {
			s.handleEvent("CommunityMemberRoleAdd", &CommunityMemberRoleAdd{
				UserID:      uuidFromProto(uid),
				CommunityID: commID,
				RoleID:      roleID,
			})
		}

	case packetTypeCommunityMemberRoleRemoved:
		var p pb.CommunityMemberRoleDeletedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		roleID := uuidFromProto(p.CommunityRoleId)
		commID := uuidFromProto(p.CommunityId)
		for _, uid := range p.UserIds {
			s.handleEvent("CommunityMemberRoleRemove", &CommunityMemberRoleRemove{
				UserID:      uuidFromProto(uid),
				CommunityID: commID,
				RoleID:      roleID,
			})
		}

	case packetTypeChannelFileCreated:
		var p pb.FileCreatedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		f := &ChannelFile{
			ID:          uuidFromProto(p.Id),
			ChannelID:   uuidFromProto(p.ContainerId),
			CommunityID: uuidFromProto(p.CommunityId),
			Name:        p.Name,
			MimeType:    p.MimeType,
			Size:        p.Length,
		}
		if p.ModifiedAt != nil {
			f.ModifiedAt = p.ModifiedAt.AsTime()
		}
		s.handleEvent("ChannelFileCreate", &ChannelFileCreate{f})

	case packetTypeChannelFileEdited:
		var p pb.FileEditedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		f := &ChannelFile{
			ID:          uuidFromProto(p.Id),
			ChannelID:   uuidFromProto(p.ContainerId),
			CommunityID: uuidFromProto(p.CommunityId),
			Name:        p.Name,
		}
		s.handleEvent("ChannelFileUpdate", &ChannelFileUpdate{f})

	case packetTypeChannelFileDeleted:
		var p pb.FileDeletedPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("ChannelFileDelete", &ChannelFileDelete{
			FileID:    uuidFromProto(p.Id),
			ChannelID: uuidFromProto(p.ContainerId),
		})

	case packetTypeWebRtcUserDetach:
		var p pb.WebRtcUserDetachPacket
		if err := proto.Unmarshal(data, &p); err != nil {
			return err
		}
		s.handleEvent("VoiceStateUpdate", &VoiceStateUpdate{&VoiceState{
			UserID:    uuidFromProto(p.UserId),
			ChannelID: uuidFromProto(p.ContainerId),
		}})

	default:
		s.log(LogDebug, "unhandled packet_type %d (%d bytes)", pt, len(data))
	}
	return nil
}

// messageFromPacket converts a proto MessagePacket to a public Message.
func messageFromPacket(p *pb.MessagePacket) *Message {
	m := &Message{
		ID:          uuidFromProto(p.Id),
		ChannelID:   uuidFromProto(p.ContainerId),
		CommunityID: uuidFromProto(p.CommunityId),
		UserID:      uuidFromProto(p.UserId),
		Content:     p.MessageContent,
		Type:        MessageType(p.MessageType),
	}
	m.CreatedAt = uuidToTime(m.ID)
	if p.EditedAt != nil {
		t := p.EditedAt.AsTime()
		m.EditedAt = &t
	}
	if p.DeletedAt != nil {
		t := p.DeletedAt.AsTime()
		m.DeletedAt = &t
	}
	if p.PinnedAt != nil {
		t := p.PinnedAt.AsTime()
		m.PinnedAt = &t
	}
	for _, u := range p.MessageUris {
		m.URIs = append(m.URIs, MessageURI{URI: u.Uri})
	}
	for _, r := range p.Reactions {
		m.Reactions = append(m.Reactions, MessageReaction{
			Shortcode: r.Shortcode,
			UserID:    uuidFromProto(r.UserId),
		})
	}
	return m
}

// memberExtFromProto converts a proto CommunityMemberExtendedResponse to CommunityMember.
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
func roleFromProto(communityID string, r *pb.CommunityRoleResponse) *Role {
	return &Role{
		ID:          uuidFromProto(r.Id),
		CommunityID: communityID,
		Name:        r.Name,
		ColorHex:    r.ColorHex,
		Position:    r.Position,
	}
}
