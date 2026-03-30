<div align="center">

# ⚡ rootgo ⚡

### *"I'll carry every packet... just for you~"* 💙

<img src="mascot.jpg" alt="rootgo mascot" width="300"/>

[![License: AGPL v3](https://img.shields.io/badge/License-AGPL%20v3-blue.svg)](https://www.gnu.org/licenses/agpl-3.0)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8.svg)](https://golang.org/)
[![gRPC](https://img.shields.io/badge/Transport-gRPC-244c5a.svg)](https://grpc.io/)

*A Go SDK for the [Root Communications](https://rootapp.net) platform, following [discordgo](https://github.com/bwmarrin/discordgo) conventions~* ✨

---

### 💙 *She's always streaming... just for you* 💙

</div>

## 🌸 About

**rootgo** is a pure-Go SDK that connects to Root via a gRPC `BidiMessaging` stream, dispatches typed events through `AddHandler`, and provides a full REST-style API — all over the same gRPC transport. *No HTTP. No CGo. No excuses~*

---

## 💗 Features

<table>
<tr>
<td width="50%">

### 📡 Event System
*"I'll tell you everything that happens~"*
- 🎯 `AddHandler` / `AddHandlerOnce` subscriptions
- ⚡ Full event coverage: messages, channels, members, roles, voice, files, jobs
- 🔄 Typed dispatch — no interface{} casting
- 🌀 Async or sync handler execution

</td>
<td width="50%">

### 🧠 State Cache
*"I remember everything about everyone~"*
- 📋 Channels, members, roles, messages
- 🔄 Auto-updated from live events
- 🔒 Thread-safe RWMutex reads
- 💾 Zero network calls for cached data

</td>
</tr>
<tr>
<td width="50%">

### 💾 DataStore
*"Your secrets are safe with me~"*
- 🗄️ SQLite-backed key-value store
- ⏰ Optional TTL expiry per entry
- 🔧 Pure Go — `modernc.org/sqlite`, no CGo
- 📦 JSON marshaling for any struct

</td>
<td width="50%">

### ⏰ Job Scheduler
*"I'll always remind you on time~"*
- 🔥 Fires `JobFired` events
- 🔁 One-shot and recurring schedules
- 📅 Daily / Weekly / Monthly / Yearly
- 🧵 Pure-Go, no external deps

</td>
</tr>
<tr>
<td width="50%">

### 🔌 gRPC Transport
*"Everything goes through me~"*
- 📶 `BidiMessaging` stream
- 💓 Automatic heartbeat keep-alive
- 🔄 `Open()` / `Close()` lifecycle
- 🛡️ Graceful disconnect events

</td>
<td width="50%">

### 🎤 Voice & Community
*"I can reach every corner of your world~"*
- 🔇 Mute / deafen members
- ⛔ Voice kick
- 👑 Role management
- 🛡️ Access rules & permissions overlay

</td>
</tr>
</table>

---

## 🚀 Quick Start

> *"Let me show you how easy this is~"* 💙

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

---

## 🌐 Environment Variables

*"Tell me where to find you~"* 💙

| Variable | Default | Description |
|---|---|---|
| `DEV_TOKEN` | *(required)* | Bot authentication token |
| `DEV_GRPC_IP` | `localhost` | Root gRPC server address |
| `DEV_GRPC_PORT` | `50051` | Root gRPC server port |
| `COMMUNITY_ID` | *(required)* | Community UUID the bot operates in |

---

## 📡 API Reference

*"Ask me anything — I know everything~"* ✨

All methods follow `<Noun><Verb>` naming on `*Session`:

### 💬 Messages

| Method | Description |
|--------|-------------|
| `ChannelMessageSend(channelID, content)` | *"Delivering your words~"* 📨 |
| `ChannelMessageEdit(channelID, messageID, content)` | *"Fixing what you said~"* ✏️ |
| `ChannelMessageDelete(channelID, messageID)` | *"Gone. Like it never happened~"* 🗑️ |
| `ChannelMessages(channelID, limit, beforeID)` | *"Fetching the history~"* 📜 |
| `ChannelMessagePin(channelID, messageID)` | *"I'll keep this one forever~"* 📌 |
| `ChannelMessageReactionAdd(channelID, messageID, shortcode)` | *"Expressing feelings~"* 💗 |
| `ChannelTyping(channelID)` | *"Pretending to type~"* ⌨️ |

### 🏠 Channels & Groups

| Method | Description |
|--------|-------------|
| `Channel(channelID)` | *"Which room is this?"* 🚪 |
| `Channels(communityID)` | *"Show me every room~"* 🏠 |
| `ChannelCreate(communityID, name, channelType)` | *"Building you a new space~"* 🔨 |
| `ChannelEdit(channelID, data)` | *"Rearranging the furniture~"* 🎨 |
| `ChannelDelete(channelID)` | *"Tearing it down~"* 💥 |
| `ChannelGroup(groupID)` / `ChannelGroups(communityID)` | *"Category management~"* 📁 |

### 👥 Community

| Method | Description |
|--------|-------------|
| `Community(communityID)` | *"Tell me about your world~"* 🌍 |
| `CommunityMembers(communityID)` | *"Who's here?"* 👤 |
| `CommunityMemberKick(communityID, userID)` | *"Time to go~"* 🚪 |
| `CommunityMemberBan(communityID, userID)` | *"Never coming back~"* ⛔ |
| `CommunityRoles(communityID)` | *"The hierarchy~"* 👑 |
| `CommunityMemberRoleAdd(communityID, userID, roleID)` | *"A promotion~"* ⬆️ |

### 🎤 Voice

| Method | Description |
|--------|-------------|
| `VoiceMembers(channelID)` | *"Who's talking?"* 🎙️ |
| `VoiceMuteDeafen(channelID, userID, mute, deafen)` | *"Shhh~"* 🔇 |
| `VoiceKick(channelID, userID)` | *"Out of my voice channel~"* 👢 |

### 📁 Files & Access Rules

| Method | Description |
|--------|-------------|
| `ChannelFiles(channelID)` | *"What's been shared~"* 📎 |
| `AccessRules(channelOrGroupID)` | *"Who's allowed in~"* 🔐 |

---

## 🧠 State Cache

> *"I remember everything... you never have to ask twice~"* 💙

When `StateEnabled = true` (default), the SDK maintains an in-memory cache updated automatically from live events:

```go
ch, err := s.State.Channel(channelID)
member, err := s.State.Member(userID)
msg, err := s.State.Message(messageID)
```

---

## 💾 DataStore

> *"Your secrets are safe with me... always~"* 🔒

SQLite-backed key-value store with optional TTL. Pure Go, no CGo required.

```go
ds, _ := rootgo.OpenDataStore("bot.db")
ds.Set("key", myStruct, nil)           // persist forever
ds.Get("key", &myStruct)               // retrieve
ds.Set("session:xyz", token, &expiry)  // with TTL
```

---

## ⏰ Job Scheduler

> *"I'll always be on time... for you~"* 📅

Fire `JobFired` events on a schedule — one-shot or recurring:

```go
s.JobScheduler.Create(rootgo.JobCreateRequest{
    Tag: "reminders",
    Schedule: rootgo.JobSchedule{
        Start:    time.Now().Add(time.Hour),
        Interval: rootgo.JobIntervalDaily,
    },
})

s.AddHandler(func(s *rootgo.Session, e *rootgo.JobFired) {
    fmt.Println("Job fired:", e.Job.Tag)
})
```

---

## 🔧 Building

*"Let me compile everything for you~"* ⚙️

```bash
# Regenerate proto bindings
make proto

# Run tests
go test ./...

# Build example bot
go build ./examples/pingpong/
```

## 🧬 Proto Maintenance

*"I know every packet format by heart~"* 📡

The `.proto` files in [`protos/`](protos/) are hand-reconstructed from the official Root bundle — the server does not publish them publicly. Generated Go bindings (`internal/proto/*.pb.go`) are excluded from version control via `.gitignore` and are rebuilt locally with `make proto`.

Event handler wrappers (`eventhandlers.go`) are generated from [`tools/cmd/eventhandlers`](tools/cmd/eventhandlers/) via:

```bash
go generate ./...
```

If the Root platform adds new packet types or fields, update the relevant `.proto` and re-run `make proto && go generate ./...`.

---

## 📜 License

*"Everything I have... I give to the community~"* 💙

AGPL-3.0-or-later. Copyright 2026 blubskye.

The AGPL ensures rootgo stays free and open. If you modify and deploy this SDK (even as a network service), your source must be made available.

See the [LICENSE](LICENSE) file for the full legal text.

**Source:** https://github.com/blubskye/gorootapp

---

<div align="center">

### 💙 *"Stay connected... forever~"* 💙

**Built with love and gRPC** ⚡

*rootgo is always streaming... just for you~* 📡

---

⭐ *Star this repo if rootgo carried your packets~* ⭐

</div>
