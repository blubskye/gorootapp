<img src="mascot.jpg" alt="rootgo mascot" width="280" align="right"/>

# rootgo

A Go SDK for the [Root Communications](https://rootapp.net) platform, following [discordgo](https://github.com/bwmarrin/discordgo) conventions.

Connects to Root via gRPC (`BidiMessaging` stream), dispatches typed events through `AddHandler`, and provides a full REST-style API over the same gRPC transport.

## Features

- `AddHandler` / `AddHandlerOnce` event subscription (discordgo pattern)
- Full event coverage: messages, channels, channel groups, community members, roles, files, voice, jobs
- In-memory `State` cache updated automatically from events
- `DataStore` — SQLite-backed key-value store with optional TTL (`modernc.org/sqlite`, no CGo)
- `JobScheduler` — pure-Go scheduler firing `JobFired` events (one-shot and recurring)
- All gRPC transport; no HTTP/REST to the server

## Quick Start

```go
package main

import (
    "fmt"
    "os"
    "os/signal"
    "syscall"

    rootgo "github.com/blubskye/gorootapp"
)

func main() {
    s, err := rootgo.New(os.Getenv("DEV_TOKEN"))
    if err != nil {
        panic(err)
    }

    s.AddHandler(func(s *rootgo.Session, e *rootgo.Connect) {
        fmt.Println("Connected!")
    })

    s.AddHandler(func(s *rootgo.Session, e *rootgo.ChannelMessageCreate) {
        if e.Content == "ping" {
            s.ChannelMessageSend(e.ChannelID, "pong")
        }
    })

    s.Open()
    defer s.Close()

    sc := make(chan os.Signal, 1)
    signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM)
    <-sc
}
```

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `DEV_TOKEN` | *(required)* | Bot authentication token |
| `DEV_GRPC_IP` | `localhost` | Root gRPC server address |
| `DEV_GRPC_PORT` | `50051` | Root gRPC server port |
| `COMMUNITY_ID` | *(required)* | Community UUID the bot operates in |

## API

All methods follow `<Noun><Verb>` naming on `*Session`:

```go
// Messages
s.ChannelMessageSend(channelID, content)
s.ChannelMessageEdit(channelID, messageID, content)
s.ChannelMessageDelete(channelID, messageID)
s.ChannelMessages(channelID, limit, beforeID)
s.ChannelMessagePin(channelID, messageID)
s.ChannelMessageReactionAdd(channelID, messageID, shortcode)
s.ChannelTyping(channelID)

// Channels & Groups
s.Channel(channelID)
s.Channels(communityID)
s.ChannelCreate(communityID, name, channelType)
s.ChannelEdit(channelID, data)
s.ChannelDelete(channelID)
s.ChannelGroup(groupID) / s.ChannelGroups(communityID)

// Community
s.Community(communityID)
s.CommunityMembers(communityID)
s.CommunityMemberKick(communityID, userID)
s.CommunityMemberBan(communityID, userID)
s.CommunityRoles(communityID)
s.CommunityMemberRoleAdd(communityID, userID, roleID)

// Voice
s.VoiceMembers(channelID)
s.VoiceMuteDeafen(channelID, userID, mute, deafen)
s.VoiceKick(channelID, userID)

// Files & Access Rules
s.ChannelFiles(channelID)
s.AccessRules(channelOrGroupID)
```

## State Cache

When `StateEnabled = true` (default), the SDK maintains an in-memory cache of channels, members, roles, and recent messages:

```go
ch, err := s.State.Channel(channelID)
member, err := s.State.Member(userID)
msg, err := s.State.Message(messageID)
```

## DataStore

```go
ds, _ := rootgo.OpenDataStore("bot.db")
ds.Set("key", myStruct, nil)           // persist
ds.Get("key", &myStruct)               // retrieve
ds.Set("session:xyz", token, &expiry)  // with TTL
```

## Job Scheduler

```go
s.JobScheduler.Create(rootgo.JobCreateRequest{
    Tag:      "reminders",
    Schedule: rootgo.JobSchedule{
        Start:    time.Now().Add(time.Hour),
        Interval: rootgo.JobIntervalDaily,
    },
})

s.AddHandler(func(s *rootgo.Session, e *rootgo.JobFired) {
    fmt.Println("Job fired:", e.Job.Tag)
})
```

## Building

```bash
# Regenerate proto bindings
make proto

# Run tests
go test ./...

# Build example
go build ./examples/pingpong/
```

## License

AGPL-3.0-or-later. Copyright 2026 blubskye.
