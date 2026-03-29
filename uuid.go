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
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	pb "github.com/blubskye/gorootapp/internal/proto"
)

const rootEpochMs = int64(1577836800000) // 2020-01-01T00:00:00Z

// uuidEncode converts proto UUID fields to a Root GUID string (22-char URL-safe base64).
func uuidEncode(high64, low64 uint64) string {
	b := make([]byte, 16)
	binary.BigEndian.PutUint64(b[0:8], high64)
	binary.BigEndian.PutUint64(b[8:16], low64)
	s := base64.StdEncoding.EncodeToString(b)
	s = strings.ReplaceAll(s, "+", "-")
	s = strings.ReplaceAll(s, "/", "_")
	return s[:22] // strip == padding
}

// uuidDecode converts a Root GUID string to proto UUID fields.
func uuidDecode(s string) (high64, low64 uint64, err error) {
	if len(s) != 22 {
		return 0, 0, fmt.Errorf("rootgo: uuid %q has wrong length %d (want 22)", s, len(s))
	}
	padded := strings.ReplaceAll(s, "-", "+")
	padded = strings.ReplaceAll(padded, "_", "/")
	padded += "=="
	b, err := base64.StdEncoding.DecodeString(padded)
	if err != nil {
		return 0, 0, fmt.Errorf("rootgo: uuid decode %q: %w", s, err)
	}
	return binary.BigEndian.Uint64(b[0:8]), binary.BigEndian.Uint64(b[8:16]), nil
}

// uuidToProto converts a Root GUID string to a proto Uuid message.
func uuidToProto(s string) (*pb.Uuid, error) {
	h, l, err := uuidDecode(s)
	if err != nil {
		return nil, err
	}
	return &pb.Uuid{High64: h, Low64: l}, nil
}

// uuidFromProto converts a proto Uuid message to a Root GUID string.
// Returns empty string if u is nil.
func uuidFromProto(u *pb.Uuid) string {
	if u == nil {
		return ""
	}
	return uuidEncode(u.High64, u.Low64)
}

// uuidToTime extracts the creation timestamp embedded in the first 6 bytes of a Root GUID.
func uuidToTime(s string) time.Time {
	if len(s) != 22 {
		return time.Time{}
	}
	h, _, err := uuidDecode(s)
	if err != nil {
		return time.Time{}
	}
	// First 6 bytes = big-endian ms offset from ROOT_EPOCH.
	// high64 stores bytes 0-7 big-endian; shift right 16 bits to get top 6 bytes as int64.
	offsetMs := int64(h >> 16)
	totalMs := rootEpochMs + offsetMs
	return time.UnixMilli(totalMs).UTC()
}

// newCommandID generates a random Uuid for use as a gRPC command idempotency key.
func newCommandID() *pb.Uuid {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("rootgo: newCommandID: " + err.Error())
	}
	return &pb.Uuid{
		High64: binary.BigEndian.Uint64(b[0:8]),
		Low64:  binary.BigEndian.Uint64(b[8:16]),
	}
}
