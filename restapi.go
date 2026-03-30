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
	pb "github.com/blubskye/gorootapp/internal/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
	"google.golang.org/protobuf/types/known/wrapperspb"
)

// ─── Messages ─────────────────────────────────────────────────────────────────

// ChannelMessageSend sends a text message to a channel. Returns the created Message.
func (s *Session) ChannelMessageSend(channelID, content string) (*Message, error) {
	return s.ChannelMessageSendComplex(channelID, &MessageSend{Content: content})
}

// ChannelMessageSendComplex sends a message with optional URIs.
func (s *Session) ChannelMessageSendComplex(channelID string, data *MessageSend) (*Message, error) {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	req := &pb.MessageCreateRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		Content:     wrapperspb.String(data.Content),
	}
	resp, err := s.msgClient.Create(s.callCtx(), req)
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	// The response only contains the new message ID; fetch full message.
	return s.ChannelMessage(channelID, uuidFromProto(resp.Id))
}

// ChannelMessageEdit edits a message. Returns the updated Message.
func (s *Session) ChannelMessageEdit(channelID, messageID, content string) (*Message, error) {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	msgProto, err := uuidToProto(messageID)
	if err != nil {
		return nil, err
	}
	req := &pb.MessageEditRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		Id:          msgProto,
		Content:     content,
	}
	resp, err := s.msgClient.Edit(s.callCtx(), req)
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return messageFromPacket(resp.Message), nil
}

// ChannelMessageDelete deletes a message.
func (s *Session) ChannelMessageDelete(channelID, messageID string) error {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	msgProto, err := uuidToProto(messageID)
	if err != nil {
		return err
	}
	_, err = s.msgClient.Delete(s.callCtx(), &pb.MessageDeleteRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		Id:          msgProto,
	})
	return wrapGRPCError(err)
}

// ChannelMessage fetches a single message by ID.
func (s *Session) ChannelMessage(channelID, messageID string) (*Message, error) {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	msgProto, err := uuidToProto(messageID)
	if err != nil {
		return nil, err
	}
	resp, err := s.msgClient.Get(s.callCtx(), &pb.MessageGetRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		Id:          msgProto,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return messageFromPacket(resp.Message), nil
}

// ChannelMessages fetches up to limit messages from a channel.
// If beforeID is non-empty, fetches messages before that message's timestamp (2 RPCs).
// Note: limit is applied client-side; the full server response is always fetched.
func (s *Session) ChannelMessages(channelID string, limit int, beforeID string) ([]*Message, error) {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	req := &pb.MessageListRequest{
		ContainerId:          chanProto,
		CommunityId:          commProto,
		MessageDirectionTake: 0, // 0 = before (most recent first)
	}
	if beforeID != "" {
		ts := uuidToTime(beforeID)
		req.DateAt = timestamppb.New(ts)
	}
	resp, err := s.msgClient.List(s.callCtx(), req)
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	msgs := make([]*Message, 0, len(resp.Message))
	for _, p := range resp.Message {
		msgs = append(msgs, messageFromPacket(p))
		if limit > 0 && len(msgs) >= limit {
			break
		}
	}
	return msgs, nil
}

// ChannelMessagePin pins a message.
func (s *Session) ChannelMessagePin(channelID, messageID string) error {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	msgProto, err := uuidToProto(messageID)
	if err != nil {
		return err
	}
	_, err = s.msgClient.PinCreate(s.callCtx(), &pb.MessagePinCreateRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		MessageId:   msgProto,
	})
	return wrapGRPCError(err)
}

// ChannelMessageUnpin unpins a message.
func (s *Session) ChannelMessageUnpin(channelID, messageID string) error {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	msgProto, err := uuidToProto(messageID)
	if err != nil {
		return err
	}
	_, err = s.msgClient.PinDelete(s.callCtx(), &pb.MessagePinDeleteRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		MessageId:   msgProto,
	})
	return wrapGRPCError(err)
}

// ChannelPinnedMessages lists all pinned messages in a channel.
func (s *Session) ChannelPinnedMessages(channelID string) ([]*Message, error) {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.msgClient.PinList(s.callCtx(), &pb.MessagePinListRequest{
		ContainerId: chanProto,
		CommunityId: commProto,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	msgs := make([]*Message, 0, len(resp.Message))
	for _, p := range resp.Message {
		msgs = append(msgs, messageFromPacket(p))
	}
	return msgs, nil
}

// ChannelMessageReactionAdd adds a reaction to a message.
func (s *Session) ChannelMessageReactionAdd(channelID, messageID, shortcode string) error {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	msgProto, err := uuidToProto(messageID)
	if err != nil {
		return err
	}
	_, err = s.msgClient.ReactionCreate(s.callCtx(), &pb.MessageReactionCreateRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		MessageId:   msgProto,
		Shortcode:   shortcode,
	})
	return wrapGRPCError(err)
}

// ChannelMessageReactionRemove removes a reaction from a message.
func (s *Session) ChannelMessageReactionRemove(channelID, messageID, shortcode string) error {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	msgProto, err := uuidToProto(messageID)
	if err != nil {
		return err
	}
	_, err = s.msgClient.ReactionDelete(s.callCtx(), &pb.MessageReactionDeleteRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		MessageId:   msgProto,
		Shortcode:   shortcode,
	})
	return wrapGRPCError(err)
}

// ChannelTyping sends a typing indicator to a channel.
func (s *Session) ChannelTyping(channelID string) error {
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	_, err = s.msgClient.SetTypingIndicator(s.callCtx(), &pb.MessageSetTypingIndicatorRequest{
		ContainerId: chanProto,
		CommunityId: commProto,
		IsTyping:    true,
	})
	return wrapGRPCError(err)
}

// ─── Channels ─────────────────────────────────────────────────────────────────

func channelFromResponse(r *pb.ChannelResponse) *Channel {
	return &Channel{
		ID:          uuidFromProto(r.Id),
		CommunityID: uuidFromProto(r.CommunityId),
		GroupID:     uuidFromProto(r.ChannelGroupId),
		Name:        r.Name,
		Type:        ChannelType(r.ChannelType),
		Position:    r.Position,
	}
}

func (s *Session) Channel(channelID string) (*Channel, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	idProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	resp, err := s.chanClient.Get(s.callCtx(), &pb.ChannelGetRequest{
		CommunityId: commProto,
		Id:          idProto,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return channelFromResponse(resp), nil
}

func (s *Session) Channels(communityID string) ([]*Channel, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.chanClient.List(s.callCtx(), &pb.ChannelListRequest{CommunityId: commProto})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	out := make([]*Channel, 0, len(resp.Channels))
	for _, c := range resp.Channels {
		out = append(out, channelFromResponse(c))
	}
	return out, nil
}

func (s *Session) ChannelCreate(communityID, name string, channelType ChannelType) (*Channel, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.chanClient.Create(s.callCtx(), &pb.ChannelCreateRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Name:        name,
		ChannelType: int32(channelType),
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return &Channel{
		ID:          uuidFromProto(resp.Id),
		CommunityID: uuidFromProto(resp.CommunityId),
		GroupID:     uuidFromProto(resp.ChannelGroupId),
		Name:        resp.Name,
		Type:        ChannelType(resp.ChannelType),
	}, nil
}

func (s *Session) ChannelEdit(channelID string, data *ChannelEdit) (*Channel, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	idProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	resp, err := s.chanClient.Edit(s.callCtx(), &pb.ChannelEditRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Id:          idProto,
		Name:        data.Name,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return channelFromResponse(resp), nil
}

func (s *Session) ChannelDelete(channelID string) error {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	idProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	_, err = s.chanClient.Delete(s.callCtx(), &pb.ChannelDeleteRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Id:          idProto,
	})
	return wrapGRPCError(err)
}

// ─── Channel Groups ───────────────────────────────────────────────────────────

func channelGroupFromResponse(r *pb.ChannelGroupResponse) *ChannelGroup {
	return &ChannelGroup{
		ID:          uuidFromProto(r.Id),
		CommunityID: uuidFromProto(r.CommunityId),
		Name:        r.Name,
		Position:    r.Position,
	}
}

func (s *Session) ChannelGroup(groupID string) (*ChannelGroup, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	idProto, err := uuidToProto(groupID)
	if err != nil {
		return nil, err
	}
	resp, err := s.chanGroupClient.Get(s.callCtx(), &pb.ChannelGroupGetRequest{
		CommunityId: commProto,
		Id:          idProto,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return channelGroupFromResponse(resp), nil
}

func (s *Session) ChannelGroups(communityID string) ([]*ChannelGroup, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.chanGroupClient.List(s.callCtx(), &pb.ChannelGroupListRequest{CommunityId: commProto})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	out := make([]*ChannelGroup, 0, len(resp.ChannelGroups))
	for _, g := range resp.ChannelGroups {
		out = append(out, channelGroupFromResponse(g))
	}
	return out, nil
}

func (s *Session) ChannelGroupCreate(communityID, name string) (*ChannelGroup, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.chanGroupClient.Create(s.callCtx(), &pb.ChannelGroupCreateRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Name:        name,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return &ChannelGroup{
		ID:          uuidFromProto(resp.Id),
		CommunityID: uuidFromProto(resp.CommunityId),
		Name:        resp.Name,
	}, nil
}

func (s *Session) ChannelGroupEdit(groupID string, data *ChannelGroupEdit) (*ChannelGroup, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	idProto, err := uuidToProto(groupID)
	if err != nil {
		return nil, err
	}
	resp, err := s.chanGroupClient.Edit(s.callCtx(), &pb.ChannelGroupEditRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Id:          idProto,
		Name:        data.Name,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return channelGroupFromResponse(resp), nil
}

func (s *Session) ChannelGroupDelete(groupID string) error {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	idProto, err := uuidToProto(groupID)
	if err != nil {
		return err
	}
	_, err = s.chanGroupClient.Delete(s.callCtx(), &pb.ChannelGroupDeleteRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Id:          idProto,
	})
	return wrapGRPCError(err)
}

// ─── Community ────────────────────────────────────────────────────────────────

func (s *Session) Community(communityID string) (*Community, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.communityClient.Get(s.callCtx(), &pb.CommunityGetRequest{CommunityId: commProto})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return &Community{ID: uuidFromProto(resp.Id), Name: resp.Name, OwnerUserID: uuidFromProto(resp.OwnerUserId)}, nil
}

func (s *Session) CommunityEdit(communityID string, data *CommunityEdit) (*Community, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.communityClient.Edit(s.callCtx(), &pb.CommunityEditRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Name:        data.Name,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return &Community{ID: uuidFromProto(resp.Id), Name: resp.Name}, nil
}

func (s *Session) CommunityMember(communityID, userID string) (*CommunityMember, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	userProto, err := uuidToProto(userID)
	if err != nil {
		return nil, err
	}
	resp, err := s.memberClient.Get(s.callCtx(), &pb.CommunityMemberGetRequest{
		CommunityId: commProto,
		UserId:      userProto,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return memberExtFromProto(communityID, resp), nil
}

func (s *Session) CommunityMembers(communityID string) ([]*CommunityMember, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.memberClient.ListAll(s.callCtx(), &pb.CommunityMemberListAllRequest{CommunityId: commProto})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	out := make([]*CommunityMember, 0, len(resp.CommunityMembers))
	for _, m := range resp.CommunityMembers {
		out = append(out, memberExtFromProto(communityID, m))
	}
	return out, nil
}

func (s *Session) CommunityMemberKick(communityID, userID string) error {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return err
	}
	userProto, err := uuidToProto(userID)
	if err != nil {
		return err
	}
	_, err = s.banClient.Kick(s.callCtx(), &pb.CommunityMemberBanKickRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		UserId:      userProto,
	})
	return wrapGRPCError(err)
}

func (s *Session) CommunityMemberBan(communityID, userID string) error {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return err
	}
	userProto, err := uuidToProto(userID)
	if err != nil {
		return err
	}
	_, err = s.banClient.Create(s.callCtx(), &pb.CommunityMemberBanCreateRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		UserId:      userProto,
	})
	return wrapGRPCError(err)
}

func (s *Session) CommunityMemberUnban(communityID, userID string) error {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return err
	}
	userProto, err := uuidToProto(userID)
	if err != nil {
		return err
	}
	_, err = s.banClient.Delete(s.callCtx(), &pb.CommunityMemberBanDeleteRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		UserId:      userProto,
	})
	return wrapGRPCError(err)
}

func (s *Session) CommunityMemberBans(communityID string) ([]*CommunityMemberBan, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.banClient.List(s.callCtx(), &pb.CommunityMemberBanListRequest{CommunityId: commProto})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	out := make([]*CommunityMemberBan, 0, len(resp.CommunityMemberBans))
	for _, b := range resp.CommunityMemberBans {
		ban := &CommunityMemberBan{
			ID:          uuidFromProto(b.Id),
			CommunityID: uuidFromProto(b.CommunityId),
			UserID:      uuidFromProto(b.UserId),
			AgentUserID: uuidFromProto(b.AgentUserId),
		}
		if b.ExpiresAt != nil {
			t := b.ExpiresAt.AsTime()
			ban.ExpiresAt = &t
		}
		out = append(out, ban)
	}
	return out, nil
}

func (s *Session) CommunityRoleCreate(communityID string, data *RoleCreate) (*Role, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	req := &pb.CommunityRoleCreateRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Name:        data.Name,
	}
	if data.ColorHex != "" {
		req.ColorHex = wrapperspb.String(data.ColorHex)
	}
	resp, err := s.roleClient.Create(s.callCtx(), req)
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return &Role{ID: uuidFromProto(resp.Id), CommunityID: communityID, Name: resp.Name, ColorHex: resp.ColorHex}, nil
}

func (s *Session) CommunityRoleEdit(communityID, roleID string, data *RoleEdit) (*Role, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	idProto, err := uuidToProto(roleID)
	if err != nil {
		return nil, err
	}
	resp, err := s.roleClient.Edit(s.callCtx(), &pb.CommunityRoleEditRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Id:          idProto,
		Name:        data.Name,
		ColorHex:    data.ColorHex,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return &Role{ID: uuidFromProto(resp.Id), CommunityID: communityID, Name: resp.Name, ColorHex: resp.ColorHex}, nil
}

func (s *Session) CommunityRoleDelete(communityID, roleID string) error {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return err
	}
	idProto, err := uuidToProto(roleID)
	if err != nil {
		return err
	}
	_, err = s.roleClient.Delete(s.callCtx(), &pb.CommunityRoleDeleteRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		Id:          idProto,
	})
	return wrapGRPCError(err)
}

func (s *Session) CommunityRoles(communityID string) ([]*Role, error) {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return nil, err
	}
	resp, err := s.roleClient.List(s.callCtx(), &pb.CommunityRoleListRequest{CommunityId: commProto})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	out := make([]*Role, 0, len(resp.CommunityRoles))
	for _, r := range resp.CommunityRoles {
		out = append(out, roleFromProto(communityID, r))
	}
	return out, nil
}

func (s *Session) CommunityMemberRoleAdd(communityID, userID, roleID string) error {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return err
	}
	userProto, err := uuidToProto(userID)
	if err != nil {
		return err
	}
	roleProto, err := uuidToProto(roleID)
	if err != nil {
		return err
	}
	_, err = s.memberRoleClient.Add(s.callCtx(), &pb.CommunityMemberRoleAddRequest{
		Context:         &pb.RootContext{CommandId: newCommandID()},
		CommunityId:     commProto,
		CommunityRoleId: roleProto,
		UserIds:         []*pb.Uuid{userProto},
	})
	return wrapGRPCError(err)
}

func (s *Session) CommunityMemberRoleRemove(communityID, userID, roleID string) error {
	commProto, err := uuidToProto(communityID)
	if err != nil {
		return err
	}
	userProto, err := uuidToProto(userID)
	if err != nil {
		return err
	}
	roleProto, err := uuidToProto(roleID)
	if err != nil {
		return err
	}
	_, err = s.memberRoleClient.Remove(s.callCtx(), &pb.CommunityMemberRoleRemoveRequest{
		Context:         &pb.RootContext{CommandId: newCommandID()},
		CommunityId:     commProto,
		CommunityRoleId: roleProto,
		UserIds:         []*pb.Uuid{userProto},
	})
	return wrapGRPCError(err)
}

// ─── Voice ────────────────────────────────────────────────────────────────────

func (s *Session) VoiceMuteDeafen(channelID, userID string, mute, deafen bool) error {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	userProto, err := uuidToProto(userID)
	if err != nil {
		return err
	}
	req := &pb.WebRtcSetMuteAndDeafenOtherRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		ContainerId: chanProto,
		UserId:      userProto,
		IsMuted:     wrapperspb.Bool(mute),
		IsDeafened:  wrapperspb.Bool(deafen),
	}
	_, err = s.webRtcClient.SetMuteAndDeafenOther(s.callCtx(), req)
	return wrapGRPCError(err)
}

func (s *Session) VoiceKick(channelID, userID string) error {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	userProto, err := uuidToProto(userID)
	if err != nil {
		return err
	}
	_, err = s.webRtcClient.Kick(s.callCtx(), &pb.WebRtcKickRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		CommunityId: commProto,
		ContainerId: chanProto,
		UserId:      userProto,
	})
	return wrapGRPCError(err)
}

func (s *Session) VoiceMembers(channelID string) ([]*VoiceState, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	resp, err := s.webRtcClient.List(s.callCtx(), &pb.WebRtcListRequest{
		CommunityId: commProto,
		ContainerId: chanProto,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	out := make([]*VoiceState, 0, len(resp.Members))
	for _, m := range resp.Members {
		out = append(out, &VoiceState{
			UserID:    uuidFromProto(m.UserId),
			ChannelID: channelID,
			Muted:     m.IsMuted,
			Deafened:  m.IsDeafened,
		})
	}
	return out, nil
}

// ─── Files ────────────────────────────────────────────────────────────────────

func fileFromProto(f *pb.FileResponse) *ChannelFile {
	out := &ChannelFile{
		ID:        uuidFromProto(f.Id),
		ChannelID: uuidFromProto(f.ContainerId),
		Name:      f.Name,
		MimeType:  f.MimeType,
		Size:      f.Length,
	}
	if f.ModifiedAt != nil {
		out.ModifiedAt = f.ModifiedAt.AsTime()
	}
	return out
}

func (s *Session) ChannelFile(channelID, fileID string) (*ChannelFile, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	idProto, err := uuidToProto(fileID)
	if err != nil {
		return nil, err
	}
	resp, err := s.fileClient.Get(s.callCtx(), &pb.FileGetRequest{
		CommunityId: commProto,
		ContainerId: chanProto,
		Id:          idProto,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	f := fileFromProto(resp)
	f.CommunityID = s.CommunityID
	return f, nil
}

func (s *Session) ChannelFiles(channelID string) ([]*ChannelFile, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return nil, err
	}
	resp, err := s.fileClient.List(s.callCtx(), &pb.FileListRequest{
		CommunityId: commProto,
		ContainerId: chanProto,
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	out := make([]*ChannelFile, 0, len(resp.Files))
	for _, f := range resp.Files {
		cf := fileFromProto(f)
		cf.CommunityID = s.CommunityID
		out = append(out, cf)
	}
	return out, nil
}

func (s *Session) ChannelFileDelete(channelID, fileID string) error {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	chanProto, err := uuidToProto(channelID)
	if err != nil {
		return err
	}
	idProto, err := uuidToProto(fileID)
	if err != nil {
		return err
	}
	_, err = s.fileClient.Delete(s.callCtx(), &pb.FileDeleteRequest{
		CommunityId: commProto,
		ContainerId: chanProto,
		Id:          idProto,
	})
	return wrapGRPCError(err)
}

// ─── Access Rules ─────────────────────────────────────────────────────────────

func accessRuleFromProto(r *pb.AccessRuleResponse) *AccessRule {
	return &AccessRule{
		ChannelOrGroupID: uuidFromProto(r.ChannelOrChannelGroupId),
		RoleOrMemberID:   uuidFromProto(r.RoleOrMemberId),
		Permissions:      overlayToPermissions(r.Overlay),
	}
}

func overlayToPermissions(o *pb.AccessRuleOverlay) ChannelPermissions {
	if o == nil {
		return ChannelPermissions{}
	}
	boolPtr := func(w *wrapperspb.BoolValue) *bool {
		if w == nil {
			return nil
		}
		v := w.Value
		return &v
	}
	return ChannelPermissions{
		View:                  boolPtr(o.View),
		CreateMessage:         boolPtr(o.CreateMessage),
		DeleteMessageOther:    boolPtr(o.DeleteMessageOther),
		ManagePinnedMessages:  boolPtr(o.ManagePinnedMessages),
		ViewMessageHistory:    boolPtr(o.ViewMessageHistory),
		CreateMessageReaction: boolPtr(o.CreateMessageReaction),
		VoiceTalk:             boolPtr(o.VoiceTalk),
		VoiceMuteOther:        boolPtr(o.VoiceMuteOther),
		VoiceDeafenOther:      boolPtr(o.VoiceDeafenOther),
		VoiceKick:             boolPtr(o.VoiceKick),
		ManageFiles:           boolPtr(o.ManageFiles),
	}
}

func permissionsToOverlay(p ChannelPermissions) *pb.AccessRuleOverlay {
	boolVal := func(v *bool) *wrapperspb.BoolValue {
		if v == nil {
			return nil
		}
		return wrapperspb.Bool(*v)
	}
	return &pb.AccessRuleOverlay{
		View:                  boolVal(p.View),
		CreateMessage:         boolVal(p.CreateMessage),
		DeleteMessageOther:    boolVal(p.DeleteMessageOther),
		ManagePinnedMessages:  boolVal(p.ManagePinnedMessages),
		ViewMessageHistory:    boolVal(p.ViewMessageHistory),
		CreateMessageReaction: boolVal(p.CreateMessageReaction),
		VoiceTalk:             boolVal(p.VoiceTalk),
		VoiceMuteOther:        boolVal(p.VoiceMuteOther),
		VoiceDeafenOther:      boolVal(p.VoiceDeafenOther),
		VoiceKick:             boolVal(p.VoiceKick),
		ManageFiles:           boolVal(p.ManageFiles),
	}
}

func (s *Session) AccessRuleCreate(data *AccessRuleCreate) (*AccessRule, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	chanProto, err := uuidToProto(data.ChannelOrGroupID)
	if err != nil {
		return nil, err
	}
	roleProto, err := uuidToProto(data.RoleOrMemberID)
	if err != nil {
		return nil, err
	}
	resp, err := s.accessRuleClient.Create(s.callCtx(), &pb.AccessRuleCreateRequest{
		Context:                 &pb.RootContext{CommandId: newCommandID()},
		CommunityId:             commProto,
		ChannelOrChannelGroupId: chanProto,
		RoleOrMemberId:          roleProto,
		Overlay:                 permissionsToOverlay(data.Permissions),
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return accessRuleFromProto(resp), nil
}

func (s *Session) AccessRuleEdit(channelOrGroupID, roleOrMemberID string, data *AccessRuleEdit) (*AccessRule, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	chanProto, err := uuidToProto(channelOrGroupID)
	if err != nil {
		return nil, err
	}
	roleProto, err := uuidToProto(roleOrMemberID)
	if err != nil {
		return nil, err
	}
	resp, err := s.accessRuleClient.Edit(s.callCtx(), &pb.AccessRuleEditRequest{
		Context:                 &pb.RootContext{CommandId: newCommandID()},
		CommunityId:             commProto,
		ChannelOrChannelGroupId: chanProto,
		RoleOrMemberId:          roleProto,
		Overlay:                 permissionsToOverlay(data.Permissions),
	})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	return accessRuleFromProto(resp), nil
}

func (s *Session) AccessRuleDelete(channelOrGroupID, roleOrMemberID string) error {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return err
	}
	chanProto, err := uuidToProto(channelOrGroupID)
	if err != nil {
		return err
	}
	roleProto, err := uuidToProto(roleOrMemberID)
	if err != nil {
		return err
	}
	_, err = s.accessRuleClient.Delete(s.callCtx(), &pb.AccessRuleDeleteRequest{
		Context:                 &pb.RootContext{CommandId: newCommandID()},
		CommunityId:             commProto,
		ChannelOrChannelGroupId: chanProto,
		RoleOrMemberId:          roleProto,
	})
	return wrapGRPCError(err)
}

func (s *Session) AccessRules(channelOrGroupID string) ([]*AccessRule, error) {
	commProto, err := uuidToProto(s.CommunityID)
	if err != nil {
		return nil, err
	}
	chanProto, err := uuidToProto(channelOrGroupID)
	if err != nil {
		return nil, err
	}
	resp, err := s.accessRuleClient.ListByChannelOrChannelGroup(s.callCtx(),
		&pb.AccessRuleListByChannelOrChannelGroupRequest{
			CommunityId:             commProto,
			ChannelOrChannelGroupId: chanProto,
		})
	if err != nil {
		return nil, wrapGRPCError(err)
	}
	out := make([]*AccessRule, 0, len(resp.AccessRules))
	for _, r := range resp.AccessRules {
		out = append(out, accessRuleFromProto(r))
	}
	return out, nil
}
