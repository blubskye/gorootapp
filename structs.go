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

import "time"

// ─── Enums ────────────────────────────────────────────────────────────────────

type ChannelType int

const (
	ChannelTypeText         ChannelType = 0
	ChannelTypeThreadedText ChannelType = 1
	ChannelTypeVoice        ChannelType = 2
	ChannelTypeApp          ChannelType = 3
)

type MessageType int

const (
	MessageTypeUserMessage MessageType = 0
	MessageTypeSystem      MessageType = 1
)

type RoleType int

const (
	RoleTypeStandard RoleType = 0
	RoleTypeEveryone RoleType = 1
)

type UserOnlineStatus int

const (
	UserOnlineStatusDisconnected UserOnlineStatus = 0
	UserOnlineStatusInactive     UserOnlineStatus = 1
	UserOnlineStatusActive       UserOnlineStatus = 2
)

type JobInterval int

const (
	JobIntervalOneTime JobInterval = 0
	JobIntervalDaily   JobInterval = 1
	JobIntervalWeekly  JobInterval = 2
	JobIntervalMonthly JobInterval = 3
	JobIntervalYearly  JobInterval = 4
)

// PacketType enum values extracted from @rootsdk/server-bot v0.17.0
const (
	packetTypeChannelCreated             = 5101
	packetTypeChannelEdited              = 5102
	packetTypeChannelDeleted             = 5103
	packetTypeChannelGroupCreated        = 5201
	packetTypeChannelGroupEdited         = 5202
	packetTypeChannelGroupDeleted        = 5203
	packetTypeCommunityMemberAttach      = 5502
	packetTypeCommunityMemberDetach      = 5503
	packetTypeChannelFileCreated         = 5701
	packetTypeChannelFileEdited          = 5702
	packetTypeChannelFileDeleted         = 5703
	packetTypeChannelMessageReactionAdd  = 5801
	packetTypeChannelMessageReactionDel  = 5802
	packetTypeChannelMessagePinCreated   = 5803
	packetTypeChannelMessagePinDeleted   = 5804
	packetTypeChannelMessageCreated      = 5805
	packetTypeChannelMessageEdited       = 5806
	packetTypeChannelMessageDeleted      = 5807
	packetTypeChannelMessageTyping       = 5808
	packetTypeWebRtcUserDetach           = 6002
	packetTypeCommunityMemberBanCreated  = 6201
	packetTypeCommunityMemberBanDeleted  = 6202
	packetTypeCommunityMemberRoleAdded   = 6302
	packetTypeCommunityMemberRoleRemoved = 6303
)

// ─── Data model ───────────────────────────────────────────────────────────────

type Message struct {
	ID          string
	ChannelID   string
	CommunityID string
	UserID      string
	Content     string
	Type        MessageType
	CreatedAt   time.Time
	EditedAt    *time.Time
	DeletedAt   *time.Time
	PinnedAt    *time.Time
	URIs        []MessageURI
	Reactions   []MessageReaction
}

type MessageURI struct {
	URI      string
	FileName string
	MimeType string
	Size     int64
}

type MessageReaction struct {
	Shortcode string
	UserID    string
}

type Channel struct {
	ID          string
	CommunityID string
	GroupID     string
	Name        string
	Type        ChannelType
	Position    float32
}

type ChannelGroup struct {
	ID          string
	CommunityID string
	Name        string
	Position    float32
}

type Community struct {
	ID          string
	Name        string
	OwnerUserID string
}

type CommunityMember struct {
	UserID      string
	CommunityID string
	Nickname    string
	RoleIDs     []string
	JoinedAt    time.Time
}

type Role struct {
	ID          string
	CommunityID string
	Name        string
	ColorHex    string
	Type        RoleType
	Position    float32
}

type User struct {
	ID             string
	Nickname       string
	ProfilePicture string
	OnlineStatus   UserOnlineStatus
}

type VoiceState struct {
	UserID    string
	ChannelID string
	Muted     bool
	Deafened  bool
}

type CommunityMemberBan struct {
	ID          string
	UserID      string
	CommunityID string
	AgentUserID string
	ExpiresAt   *time.Time
}

type ChannelFile struct {
	ID          string
	ChannelID   string
	CommunityID string
	Name        string
	MimeType    string
	Size        int64
	ModifiedAt  time.Time
}

type AccessRule struct {
	ChannelOrGroupID string
	RoleOrMemberID   string
	Permissions      ChannelPermissions
}

type ChannelPermissions struct {
	View                  *bool
	CreateMessage         *bool
	DeleteMessageOther    *bool
	ManagePinnedMessages  *bool
	ViewMessageHistory    *bool
	CreateMessageReaction *bool
	VoiceTalk             *bool
	VoiceMuteOther        *bool
	VoiceDeafenOther      *bool
	VoiceKick             *bool
	ManageFiles           *bool
}

type Job struct {
	ID           string
	ResourceID   string
	Tag          string
	Schedule     JobSchedule
	NextFireTime time.Time
}

type JobSchedule struct {
	Start    time.Time
	End      *time.Time
	Interval JobInterval
}

// ─── Request / parameter types ────────────────────────────────────────────────

type MessageSend struct {
	Content string
	URIs    []MessageURI
}

type ChannelEdit struct {
	Name string
}

type ChannelGroupEdit struct {
	Name string
}

type CommunityEdit struct {
	Name string
}

type RoleCreate struct {
	Name     string
	ColorHex string
}

type RoleEdit struct {
	Name     string
	ColorHex string
}

type AccessRuleCreate struct {
	ChannelOrGroupID string
	RoleOrMemberID   string
	Permissions      ChannelPermissions
}

type AccessRuleEdit struct {
	Permissions ChannelPermissions
}

type JobCreateRequest struct {
	ResourceID string
	Tag        string
	Schedule   JobSchedule
}

type KeyValue struct {
	Key       string
	Value     []byte
	ExpiresAt *time.Time
}
