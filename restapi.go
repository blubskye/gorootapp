// Copyright 2026 blubskye
// SPDX-License-Identifier: AGPL-3.0-or-later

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
	chanProto, _ := uuidToProto(channelID)
	commProto, _ := uuidToProto(s.CommunityID)
	msgProto, _ := uuidToProto(messageID)
	_, err := s.msgClient.PinCreate(s.callCtx(), &pb.MessagePinCreateRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		MessageId:   msgProto,
	})
	return wrapGRPCError(err)
}

// ChannelMessageUnpin unpins a message.
func (s *Session) ChannelMessageUnpin(channelID, messageID string) error {
	chanProto, _ := uuidToProto(channelID)
	commProto, _ := uuidToProto(s.CommunityID)
	msgProto, _ := uuidToProto(messageID)
	_, err := s.msgClient.PinDelete(s.callCtx(), &pb.MessagePinDeleteRequest{
		Context:     &pb.RootContext{CommandId: newCommandID()},
		ContainerId: chanProto,
		CommunityId: commProto,
		MessageId:   msgProto,
	})
	return wrapGRPCError(err)
}

// ChannelPinnedMessages lists all pinned messages in a channel.
func (s *Session) ChannelPinnedMessages(channelID string) ([]*Message, error) {
	chanProto, _ := uuidToProto(channelID)
	commProto, _ := uuidToProto(s.CommunityID)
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
	chanProto, _ := uuidToProto(channelID)
	commProto, _ := uuidToProto(s.CommunityID)
	msgProto, _ := uuidToProto(messageID)
	_, err := s.msgClient.ReactionCreate(s.callCtx(), &pb.MessageReactionCreateRequest{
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
	chanProto, _ := uuidToProto(channelID)
	commProto, _ := uuidToProto(s.CommunityID)
	msgProto, _ := uuidToProto(messageID)
	_, err := s.msgClient.ReactionDelete(s.callCtx(), &pb.MessageReactionDeleteRequest{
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
	chanProto, _ := uuidToProto(channelID)
	commProto, _ := uuidToProto(s.CommunityID)
	_, err := s.msgClient.SetTypingIndicator(s.callCtx(), &pb.MessageSetTypingIndicatorRequest{
		ContainerId: chanProto,
		CommunityId: commProto,
		IsTyping:    true,
	})
	return wrapGRPCError(err)
}
