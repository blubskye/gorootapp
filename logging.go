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
	"fmt"
	"log"
)

// Log levels mirror discordgo.
const (
	LogError         = 0
	LogWarning       = 1
	LogInformational = 2
	LogDebug         = 3
)

// Logger is the function used to log messages. Replace to redirect output.
var Logger func(msgL, caller int, format string, a ...interface{}) = defaultLogger

func defaultLogger(msgL, caller int, format string, a ...interface{}) {
	var prefix string
	if msgL >= 0 && msgL <= LogDebug {
		prefix = [...]string{"ERROR", "WARN ", "INFO ", "DEBUG"}[msgL]
	} else {
		prefix = "???  "
	}
	log.Printf("[rootgo][%s] %s", prefix, fmt.Sprintf(format, a...))
}
