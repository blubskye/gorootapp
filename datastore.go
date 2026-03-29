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

// DataStore is a SQLite-backed key-value store.
// Stub — expanded in Task 15.
type DataStore struct{}

// openDataStore opens or creates the SQLite database at path.
// Stub — expanded in Task 15.
func openDataStore(path string) (*DataStore, error) {
	return &DataStore{}, nil
}

// close closes the DataStore.
// Stub — expanded in Task 15.
func (ds *DataStore) close() {}
