// Copyright 2026 blubskye
// SPDX-License-Identifier: AGPL-3.0-or-later

// Command pingpong is a minimal rootgo bot that replies "pong" to "ping".
// Set DEV_TOKEN, DEV_GRPC_IP, DEV_GRPC_PORT, and COMMUNITY_ID before running.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	rootgo "github.com/blubskye/gorootapp"
)

func main() {
	token := os.Getenv("DEV_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "DEV_TOKEN not set")
		os.Exit(1)
	}

	s, err := rootgo.New(token)
	if err != nil {
		panic(err)
	}

	s.AddHandler(func(s *rootgo.Session, e *rootgo.Connect) {
		fmt.Println("Connected to Root!")
	})

	s.AddHandler(func(s *rootgo.Session, e *rootgo.ChannelMessageCreate) {
		if e.Content == "ping" {
			if _, err := s.ChannelMessageSend(e.ChannelID, "pong"); err != nil {
				fmt.Fprintf(os.Stderr, "send error: %v\n", err)
			}
		}
	})

	if err := s.Open(); err != nil {
		panic(err)
	}
	defer s.Close()

	fmt.Println("Bot is running. Press Ctrl+C to stop.")
	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM)
	<-sc
	fmt.Println("Shutting down.")
}
