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
	"testing"
	"time"
)

func TestUUIDRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		high64 uint64
		low64  uint64
	}{
		{
			name:   "zero UUID",
			input:  "AAAAAAAAAAAAAAAAAAAAAA",
			high64: 0,
			low64:  0,
		},
		{
			name:  "example channel ID",
			// "ACTAwpQAgAuAAAAAAAAAAQ" decodes to:
			// bytes: 00 24 C0 C2 94 00 80 0B 80 00 00 00 00 00 00 01
			input:  "ACTAwpQAgAuAAAAAAAAAAQ",
			high64: 0x0024C0C29400800B,
			low64:  0x8000000000000001,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, l, err := uuidDecode(c.input)
			if err != nil {
				t.Fatal(err)
			}
			if h != c.high64 || l != c.low64 {
				t.Errorf("decode: got high=%x low=%x, want high=%x low=%x",
					h, l, c.high64, c.low64)
			}
			if got := uuidEncode(c.high64, c.low64); got != c.input {
				t.Errorf("encode: got %q, want %q", got, c.input)
			}
		})
	}
}

func TestUUIDToTime(t *testing.T) {
	// "ACTAwpQAgAuAAAAAAAAAAQ" — high64 = 0x0024C0C29400800B
	// offsetMs = 0x0024C0C29400800B >> 16 = 157852800000 ms
	// totalMs = 1577836800000 + 157852800000 = 1735689600000 ms = 2025-01-01T00:00:00Z
	id := "ACTAwpQAgAuAAAAAAAAAAQ"
	ts := uuidToTime(id)
	want := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	if !ts.Equal(want) {
		t.Errorf("uuidToTime: got %v, want %v", ts, want)
	}
}

func TestUUIDDecodeErrors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"too short", "tooshort"},
		{"too long", "AAAAAAAAAAAAAAAAAAAAAAA"},  // 23 chars
		{"invalid base64 char", "AAAAAAAAAAAAAAAAAAAAA!"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, err := uuidDecode(c.input)
			if err == nil {
				t.Errorf("uuidDecode(%q): expected error, got nil", c.input)
			}
		})
	}
}

func TestUUIDFromProtoNil(t *testing.T) {
	if got := uuidFromProto(nil); got != "" {
		t.Errorf("uuidFromProto(nil): got %q, want empty string", got)
	}
}

func TestNewCommandID(t *testing.T) {
	a := newCommandID()
	b := newCommandID()
	if a.High64 == b.High64 && a.Low64 == b.Low64 {
		t.Error("two calls returned identical command IDs")
	}
}
