/*
Copyright 2017 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package store

import (
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

func TestFileStore(t *testing.T) {
	store, err := NewFileStore(filepath.Join(t.TempDir(), "FileStore"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	testStore(t, store)
}

func testStore(t *testing.T, store Store) {
	testCases := []struct {
		key       string
		data      string
		expectErr bool
	}{
		{
			"id1",
			"data1",
			false,
		},
		{
			"id2",
			"data2",
			false,
		},
		{
			"/id1",
			"data1",
			true,
		},
		{
			".id1",
			"data1",
			true,
		},
		{
			"   ",
			"data2",
			true,
		},
		{
			"___",
			"data2",
			true,
		},
	}

	// Test add data.
	for _, c := range testCases {
		t.Log("test case: ", c)
		_, err := store.Read(c.key)
		if err == nil {
			t.Errorf("read %q before write: expected an error", c.key)
		}

		err = store.Write(c.key, []byte(c.data))
		if c.expectErr {
			if err == nil {
				t.Errorf("write %q: expected an error", c.key)
			}
			continue
		}

		if err != nil {
			t.Fatalf("write %q: unexpected error: %v", c.key, err)
		}
		// Test read data by key.
		data, err := store.Read(c.key)
		if err != nil {
			t.Fatalf("read %q: unexpected error: %v", c.key, err)
		}
		if string(data) != c.data {
			t.Errorf("read %q: expected %q, got %q", c.key, c.data, data)
		}
	}

	// Test list keys.
	keys, err := store.List()
	if err != nil {
		t.Errorf("list: unexpected error: %v", err)
	}
	sort.Strings(keys)
	if expected := []string{"id1", "id2"}; !reflect.DeepEqual(expected, keys) {
		t.Errorf("list: expected %v, got %v", expected, keys)
	}

	// Test Delete data
	for _, c := range testCases {
		if c.expectErr {
			continue
		}

		err = store.Delete(c.key)
		if err != nil {
			t.Fatalf("delete %q: unexpected error: %v", c.key, err)
		}
		_, err = store.Read(c.key)
		if err != ErrKeyNotFound {
			t.Errorf("read %q after delete: expected %v, got %v", c.key, ErrKeyNotFound, err)
		}
	}

	// Test delete non-existent key.
	err = store.Delete("id1")
	if err != nil {
		t.Errorf("delete of a non-existent key: unexpected error: %v", err)
	}

	// Test list keys.
	keys, err = store.List()
	if err != nil {
		t.Fatalf("list: unexpected error: %v", err)
	}
	if len(keys) != 0 {
		t.Errorf("list: expected no keys, got %v", keys)
	}
}
