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

package rootgo_test

import (
	"testing"

	rootgo "github.com/blubskye/gorootapp"
)

func TestNew(t *testing.T) {
	s, err := rootgo.New("testtoken")
	if err != nil {
		t.Fatal(err)
	}
	if s.Token != "testtoken" {
		t.Errorf("Token = %q, want %q", s.Token, "testtoken")
	}
	if !s.StateEnabled {
		t.Error("StateEnabled should default to true")
	}
	if s.LogLevel != rootgo.LogInformational {
		t.Errorf("LogLevel = %d, want %d", s.LogLevel, rootgo.LogInformational)
	}
}
