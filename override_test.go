/*
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

SPDX-License-Identifier: Apache-2.0
*/

package main

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestWalkOverridesRemovedEntry(t *testing.T) {
	root, err := ioutil.TempDir("", "weasel-overrides-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	for _, name := range []string{"a", "b", "c"} {
		if err := ioutil.WriteFile(filepath.Join(root, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}

	var seen string
	err = walkOverrides(root, func(path string, info os.FileInfo) error {
		if info.IsDir() {
			return nil
		}
		seen += info.Name()
		if info.Name() == "a" {
			// Walk already read the sorted names, but has not statted b yet.
			return os.Remove(filepath.Join(root, "b"))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen != "ac" {
		t.Fatalf("visited %q, want ac", seen)
	}
}

func TestWalkOverridesMissingRoot(t *testing.T) {
	root, err := ioutil.TempDir("", "weasel-missing-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	err = walkOverrides(filepath.Join(root, "missing"), func(string, os.FileInfo) error {
		t.Fatal("visited missing root")
		return nil
	})
	if !os.IsNotExist(err) {
		t.Fatalf("missing root error = %v", err)
	}
}
