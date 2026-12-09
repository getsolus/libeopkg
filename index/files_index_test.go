//
// Copyright © 2026 Solus Project
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package index

import (
	"crypto/sha1"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

const (
	filesIndexTestFile = "../testdata/eopkg-files.xml"
)

func TestFilesIndexLoad(t *testing.T) {
	fi, err := LoadFilesIndex(filesIndexTestFile)
	if err != nil {
		t.Fatalf("Should have loaded successfully: %s", err)
	}
	if len(fi.Packages) != 2 {
		t.Fatalf("Expected 2 packages, got %d", len(fi.Packages))
	}

	pkg := fi.Packages[0]
	if pkg.Name != "nano" {
		t.Fatalf("Invalid package name: %s", pkg.Name)
	}
	if pkg.Version != "4.7" {
		t.Fatalf("Invalid package version: %s", pkg.Version)
	}
	if pkg.Release != "118" {
		t.Fatalf("Invalid package release: %s", pkg.Release)
	}
	if len(pkg.Files) != 3 {
		t.Fatalf("Expected 3 files, got %d", len(pkg.Files))
	}
}

func TestFilesIndexSearch(t *testing.T) {
	fi, err := LoadFilesIndex(filesIndexTestFile)
	if err != nil {
		t.Fatalf("Should have loaded successfully: %s", err)
	}

	matches := fi.Search("nano")
	if len(matches) != 4 {
		t.Fatalf("Expected 4 matches for nano, got %d", len(matches))
	}

	// A leading slash must be ignored and matching must be case-insensitive.
	matches = fi.Search("/USR/BIN/VIMDIFF")
	if len(matches) != 1 {
		t.Fatalf("Expected 1 match for /USR/BIN/VIMDIFF, got %d", len(matches))
	}
	if matches[0].Package != "vim" || matches[0].Path != "usr/bin/vimdiff" {
		t.Fatalf("Unexpected match: %#v", matches[0])
	}

	if matches = fi.Search("does-not-exist"); len(matches) != 0 {
		t.Fatalf("Expected no matches, got %d", len(matches))
	}
}

func TestFilesIndexSave(t *testing.T) {
	fi, err := LoadFilesIndex(filesIndexTestFile)
	if err != nil {
		t.Fatalf("Should have loaded successfully: %s", err)
	}

	dir := t.TempDir()
	if err = fi.Save(dir); err != nil {
		t.Fatalf("Should have saved successfully: %s", err)
	}

	indexFile := filepath.Join(dir, FilesIndexFilename)
	for _, out := range []string{indexFile, indexFile + ".xz", indexFile + ".sha1sum", indexFile + ".xz.sha1sum"} {
		if _, err = os.Stat(out); err != nil {
			t.Fatalf("Expected output file %s: %s", out, err)
		}
	}

	// The uncompressed output must round-trip.
	saved, err := LoadFilesIndex(indexFile)
	if err != nil {
		t.Fatalf("Should have reloaded saved index: %s", err)
	}
	if len(saved.Packages) != len(fi.Packages) {
		t.Fatalf("Package count changed: %d != %d", len(saved.Packages), len(fi.Packages))
	}

	// Verify the generated checksum against the file contents.
	expected, err := fileSHA1(indexFile)
	if err != nil {
		t.Fatalf("Unable to hash %s: %s", indexFile, err)
	}
	actual, err := os.ReadFile(indexFile + ".sha1sum")
	if err != nil {
		t.Fatalf("Unable to read checksum: %s", err)
	}
	if string(actual) != expected {
		t.Fatalf("Invalid checksum: %s != %s", actual, expected)
	}
}

func fileSHA1(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha1.New()
	if _, err = io.Copy(h, f); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}
