// Copyright 2026 blubskye
// SPDX-License-Identifier: AGPL-3.0-or-later

package rootgo

import (
	"testing"
	"time"
)

func TestDataStoreSetGet(t *testing.T) {
	ds, err := openDataStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer ds.close()

	type val struct{ Name string }
	if err := ds.Set("key1", val{Name: "hello"}, nil); err != nil {
		t.Fatal(err)
	}
	var got val
	if err := ds.Get("key1", &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "hello" {
		t.Errorf("got %q, want %q", got.Name, "hello")
	}
}

func TestDataStoreDelete(t *testing.T) {
	ds, err := openDataStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer ds.close()
	ds.Set("del", "value", nil)
	ds.Delete("del")
	var v string
	if err := ds.Get("del", &v); err == nil {
		t.Error("expected error after delete")
	}
}

func TestDataStoreExpiry(t *testing.T) {
	ds, err := openDataStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer ds.close()
	past := time.Now().Add(-time.Second)
	ds.Set("expired", "value", &past)
	var v string
	if err := ds.Get("expired", &v); err == nil {
		t.Error("expected expired key to be missing")
	}
}

func TestDataStoreSelect(t *testing.T) {
	ds, err := openDataStore(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer ds.close()
	ds.Set("prefix:a", "va", nil)
	ds.Set("prefix:b", "vb", nil)
	ds.Set("other:c", "vc", nil)
	results, err := ds.Select("prefix:%")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Errorf("got %d results, want 2", len(results))
	}
}
