// Copyright 2026 blubskye
// SPDX-License-Identifier: AGPL-3.0-or-later

package rootgo

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// DataStore is a SQLite-backed key-value store.
type DataStore struct {
	db *sql.DB
}

func openDataStore(path string) (*DataStore, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("rootgo: datastore open %q: %w", path, err)
	}
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS kv (
		key        TEXT PRIMARY KEY,
		value      BLOB NOT NULL,
		expires_at INTEGER
	)`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("rootgo: datastore init: %w", err)
	}
	return &DataStore{db: db}, nil
}

func (d *DataStore) close() error { return d.db.Close() }

// Set stores a JSON-encoded value under key. Pass nil expiresAt for no expiry.
func (d *DataStore) Set(key string, v interface{}, expiresAt *time.Time) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var exp *int64
	if expiresAt != nil {
		ms := expiresAt.UnixMilli()
		exp = &ms
	}
	_, err = d.db.Exec(
		`INSERT INTO kv(key, value, expires_at) VALUES(?,?,?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value, expires_at=excluded.expires_at`,
		key, data, exp,
	)
	return err
}

// Get decodes the stored value for key into v. Returns error if not found or expired.
func (d *DataStore) Get(key string, v interface{}) error {
	row := d.db.QueryRow(
		`SELECT value FROM kv WHERE key=? AND (expires_at IS NULL OR expires_at > ?)`,
		key, time.Now().UnixMilli(),
	)
	var data []byte
	if err := row.Scan(&data); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("rootgo: datastore: key %q not found", key)
		}
		return err
	}
	return json.Unmarshal(data, v)
}

// Delete removes a key.
func (d *DataStore) Delete(key string) error {
	_, err := d.db.Exec(`DELETE FROM kv WHERE key=?`, key)
	return err
}

// DeleteLike removes all keys matching an SQL LIKE pattern (e.g. "prefix:%").
func (d *DataStore) DeleteLike(pattern string) error {
	_, err := d.db.Exec(`DELETE FROM kv WHERE key LIKE ?`, pattern)
	return err
}

// Select returns all non-expired key-value pairs matching an SQL LIKE pattern.
func (d *DataStore) Select(pattern string) ([]KeyValue, error) {
	rows, err := d.db.Query(
		`SELECT key, value, expires_at FROM kv
		 WHERE key LIKE ? AND (expires_at IS NULL OR expires_at > ?)`,
		pattern, time.Now().UnixMilli(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KeyValue
	for rows.Next() {
		var kv KeyValue
		var exp *int64
		if err := rows.Scan(&kv.Key, &kv.Value, &exp); err != nil {
			return nil, err
		}
		if exp != nil {
			t := time.UnixMilli(*exp)
			kv.ExpiresAt = &t
		}
		out = append(out, kv)
	}
	return out, rows.Err()
}
