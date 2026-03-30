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

// ChannelMessageCreate is fired when a new message is posted to a channel.
// The embedded *Message carries all message fields (ID, ChannelID, Content, Author, …).
type ChannelMessageCreate struct{ *Message }

// ChannelMessageUpdate is fired when a message is edited.
// BeforeUpdate holds the state before the edit (nil if the message was not cached).
type ChannelMessageUpdate struct {
	*Message
	BeforeUpdate *Message
}

// ChannelMessageDelete is fired when a message is deleted.
type ChannelMessageDelete struct {
	ID          string
	ChannelID   string
	CommunityID string
}

// ChannelMessageReactionAdd is fired when a user adds a reaction to a message.
// Shortcode is the reaction shortcode (e.g. "thumbsup").
type ChannelMessageReactionAdd struct {
	ChannelID   string
	MessageID   string
	UserID      string
	Shortcode   string
	CommunityID string
}

// ChannelMessageReactionRemove is fired when a user removes a reaction from a message.
type ChannelMessageReactionRemove struct {
	ChannelID   string
	MessageID   string
	UserID      string
	Shortcode   string
	CommunityID string
}

// ChannelMessagePinCreate is fired when a message is pinned.
type ChannelMessagePinCreate struct {
	ChannelID   string
	MessageID   string
	CommunityID string
}

// ChannelMessagePinDelete is fired when a message is unpinned.
type ChannelMessagePinDelete struct {
	ChannelID   string
	MessageID   string
	CommunityID string
}

// TypingStart is fired when a user begins typing in a channel.
type TypingStart struct {
	ChannelID   string
	UserID      string
	CommunityID string
}

// ─── Channel events ───────────────────────────────────────────────────────────

// ChannelCreate is fired when a new channel is created.
type ChannelCreate struct{ *Channel }

// ChannelUpdate is fired when a channel's settings change.
// BeforeUpdate holds the cached state before the change (nil if not cached).
type ChannelUpdate struct {
	*Channel
	BeforeUpdate *Channel
}

// ChannelDelete is fired when a channel is deleted.
type ChannelDelete struct{ *Channel }

// ChannelGroupCreate is fired when a new channel group (category) is created.
type ChannelGroupCreate struct{ *ChannelGroup }

// ChannelGroupUpdate is fired when a channel group is updated.
type ChannelGroupUpdate struct{ *ChannelGroup }

// ChannelGroupDelete is fired when a channel group is deleted.
type ChannelGroupDelete struct{ *ChannelGroup }

// ─── Community events ─────────────────────────────────────────────────────────

// CommunityMemberAdd is fired when a user joins the community.
type CommunityMemberAdd struct {
	UserID      string
	CommunityID string
}

// CommunityMemberRemove is fired when a user leaves or is removed from the community.
type CommunityMemberRemove struct {
	UserID      string
	CommunityID string
}

// CommunityMemberBanAdd is fired when a user is banned from the community.
type CommunityMemberBanAdd struct {
	UserID      string
	CommunityID string
}

// CommunityMemberBanRemove is fired when a user's ban is lifted.
type CommunityMemberBanRemove struct {
	UserID      string
	CommunityID string
}

// CommunityMemberRoleAdd is fired when a role is assigned to a member.
type CommunityMemberRoleAdd struct {
	UserID      string
	CommunityID string
	RoleID      string
}

// CommunityMemberRoleRemove is fired when a role is removed from a member.
type CommunityMemberRoleRemove struct {
	UserID      string
	CommunityID string
	RoleID      string
}

// ─── File events ──────────────────────────────────────────────────────────────

// ChannelFileCreate is fired when a file is uploaded to a channel.
type ChannelFileCreate struct{ *ChannelFile }

// ChannelFileUpdate is fired when a channel file's metadata is updated.
type ChannelFileUpdate struct{ *ChannelFile }

// ChannelFileDelete is fired when a file is removed from a channel.
type ChannelFileDelete struct {
	FileID    string
	ChannelID string
}

// ─── Voice events ─────────────────────────────────────────────────────────────

// VoiceStateUpdate is fired when a user's voice state changes
// (join, leave, mute, deafen, move between channels).
type VoiceStateUpdate struct{ *VoiceState }

// ─── Job events ───────────────────────────────────────────────────────────────

// JobFired is fired by the JobScheduler when a scheduled job's trigger time is reached.
// The embedded *Job contains the job's Tag, Schedule, and metadata.
type JobFired struct{ *Job }

// ─── Synthetic ────────────────────────────────────────────────────────────────

// Connect is a synthetic event fired once the gRPC stream is established and
// initial state has been loaded. It signals that the bot is ready to operate.
type Connect struct{}

// Disconnect is a synthetic event fired when the gRPC stream ends unexpectedly.
// Open() does not reconnect automatically; the caller should re-open if desired.
type Disconnect struct{}
