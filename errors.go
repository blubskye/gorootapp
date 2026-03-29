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
	"errors"
	"fmt"

	"google.golang.org/grpc/status"
)

// ErrorCode mirrors the JS SDK's ErrorCodeType enum.
type ErrorCode int

const (
	ErrCodeServerError   ErrorCode = 1
	ErrCodeNotFound      ErrorCode = 2
	ErrCodeAlreadyExists ErrorCode = 3
	ErrCodeBanned        ErrorCode = 8
	ErrCodeNoPermission  ErrorCode = 10
)

// RootError wraps a gRPC status error with a typed error code.
type RootError struct {
	Code       ErrorCode
	Message    string
	GRPCStatus *status.Status
}

func (e *RootError) Error() string {
	return fmt.Sprintf("rootgo: [%d] %s", e.Code, e.Message)
}

// Sentinel errors
var (
	ErrAlreadyOpen   = errors.New("rootgo: session already open")
	ErrNotOpen       = errors.New("rootgo: session not open")
	ErrNilState      = errors.New("rootgo: state not enabled")
	ErrStateNotFound = errors.New("rootgo: item not found in state")
)

// wrapGRPCError converts a gRPC transport error into a *RootError.
// Root uses custom error codes in proto response bodies rather than gRPC status codes,
// so all transport errors are classified as ErrCodeServerError. The original gRPC
// status is preserved in GRPCStatus for callers who need additional detail.
func wrapGRPCError(err error) error {
	if err == nil {
		return nil
	}
	s, ok := status.FromError(err)
	if !ok {
		return err
	}
	return &RootError{
		Code:       ErrCodeServerError,
		Message:    s.Message(),
		GRPCStatus: s,
	}
}
