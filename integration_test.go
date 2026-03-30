// Copyright 2026 blubskye
// SPDX-License-Identifier: AGPL-3.0-or-later

package rootgo_test

import (
	"os"
	"testing"
	"time"

	rootgo "github.com/blubskye/gorootapp"
)

func TestIntegrationConnect(t *testing.T) {
	if os.Getenv("DEV_TOKEN") == "" {
		t.Skip("DEV_TOKEN not set — skipping integration test")
	}
	s, err := rootgo.New(os.Getenv("DEV_TOKEN"))
	if err != nil {
		t.Fatal(err)
	}
	connected := make(chan struct{}, 1)
	s.AddHandlerOnce(func(_ *rootgo.Session, _ *rootgo.Connect) {
		close(connected)
	})
	if err := s.Open(); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	select {
	case <-connected:
		t.Log("connected successfully")
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for Connect event")
	}
}
