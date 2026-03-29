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

//go:generate go run tools/cmd/eventhandlers/main.go

// ─── Message events ───────────────────────────────────────────────────────────

type ChannelMessageCreate struct{ *Message }
type ChannelMessageUpdate struct {
	*Message
	BeforeUpdate *Message
}
type ChannelMessageDelete struct {
	ID          string
	ChannelID   string
	CommunityID string
}
type ChannelMessageReactionAdd struct {
	ChannelID   string
	MessageID   string
	UserID      string
	Shortcode   string
	CommunityID string
}
type ChannelMessageReactionRemove struct {
	ChannelID   string
	MessageID   string
	UserID      string
	Shortcode   string
	CommunityID string
}
type ChannelMessagePinCreate struct {
	ChannelID   string
	MessageID   string
	CommunityID string
}
type ChannelMessagePinDelete struct {
	ChannelID   string
	MessageID   string
	CommunityID string
}
type TypingStart struct {
	ChannelID   string
	UserID      string
	CommunityID string
}

// ─── Channel events ───────────────────────────────────────────────────────────

type ChannelCreate struct{ *Channel }
type ChannelUpdate struct {
	*Channel
	BeforeUpdate *Channel
}
type ChannelDelete struct{ *Channel }

type ChannelGroupCreate struct{ *ChannelGroup }
type ChannelGroupUpdate struct{ *ChannelGroup }
type ChannelGroupDelete struct{ *ChannelGroup }

// ─── Community events ─────────────────────────────────────────────────────────

type CommunityMemberAdd struct {
	UserID      string
	CommunityID string
}
type CommunityMemberRemove struct {
	UserID      string
	CommunityID string
}
type CommunityMemberBanAdd struct {
	UserID      string
	CommunityID string
}
type CommunityMemberBanRemove struct {
	UserID      string
	CommunityID string
}
type CommunityMemberRoleAdd struct {
	UserID      string
	CommunityID string
	RoleID      string
}
type CommunityMemberRoleRemove struct {
	UserID      string
	CommunityID string
	RoleID      string
}

// ─── File events ──────────────────────────────────────────────────────────────

type ChannelFileCreate struct{ *ChannelFile }
type ChannelFileUpdate struct{ *ChannelFile }
type ChannelFileDelete struct {
	FileID    string
	ChannelID string
}

// ─── Voice events ─────────────────────────────────────────────────────────────

type VoiceStateUpdate struct{ *VoiceState }

// ─── Job events ───────────────────────────────────────────────────────────────

type JobFired struct{ *Job }

// ─── Synthetic ────────────────────────────────────────────────────────────────

type Connect struct{}
type Disconnect struct{}
