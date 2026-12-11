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
	"encoding/xml"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/getsolus/libeopkg/shared"
)

const (
	// FilesIndexFilename is the canonical filename of a repository files index.
	FilesIndexFilename = "eopkg-files.xml"
)

// PackageFileList is the file list for a single binary package within a
// repository files index.
type PackageFileList struct {
	// Name of the package
	Name string
	// Version of the package, if recorded
	Version string `xml:",omitempty"`
	// Release of the package, if recorded
	Release string `xml:",omitempty"`
	// Files provided by the package, relative to the filesystem root
	Files []string `xml:"Files>File,omitempty"`
}

// FilesIndex is the optional supplemental index containing the file paths of
// the packages in a repository.
//
// It is downloaded separately from the main index and can be used to search
// for files provided by packages which are not installed.
type FilesIndex struct {
	XMLName  xml.Name          `xml:"PISI"`
	Packages []PackageFileList `xml:"Packages>Package"`
}

// FileMatch describes a file found in a files index.
type FileMatch struct {
	// Name of the package which provides the file
	Package string
	// Version of the package, if recorded
	Version string
	// Release of the package, if recorded
	Release string
	// Path of the file, relative to the filesystem root
	Path string
}

// LoadFilesIndex reads the files index from a file
func LoadFilesIndex(path string) (fi *FilesIndex, err error) {
	fi = &FilesIndex{}
	xmlFile, err := os.Open(path)
	if err != nil {
		return
	}
	defer xmlFile.Close()
	dec := xml.NewDecoder(xmlFile)
	err = dec.Decode(fi)
	return
}

// Save writes the files index out to a file, compresses it, and then generates
// hash files for both files.
//
// Packages and their file lists are sorted before writing so that the output is
// deterministic regardless of the order in which they were added.
func (fi *FilesIndex) Save(path string) error {
	indexFile := filepath.Join(path, FilesIndexFilename)
	xmlFile, err := os.Create(indexFile)
	if err != nil {
		return err
	}
	enc := xml.NewEncoder(xmlFile)
	enc.Indent("    ", "    ")
	if err = enc.Encode(fi.sorted()); err != nil {
		xmlFile.Close()
		return err
	}
	xmlFile.Close()
	if err = shared.XzFile(indexFile, true); err != nil {
		return err
	}
	if err = hashFile(indexFile); err != nil {
		return err
	}
	return hashFile(indexFile + ".xz")
}

// Search returns all files whose path contains term.
//
// Matching is case-insensitive and a leading slash on term is ignored, mirroring
// eopkg's search-file behaviour. Results are returned in index order.
func (fi *FilesIndex) Search(term string) []FileMatch {
	needle := strings.ToLower(strings.TrimPrefix(term, "/"))
	var matches []FileMatch
	for _, pkg := range fi.Packages {
		for _, path := range pkg.Files {
			if strings.Contains(strings.ToLower(path), needle) {
				matches = append(matches, FileMatch{
					Package: pkg.Name,
					Version: pkg.Version,
					Release: pkg.Release,
					Path:    path,
				})
			}
		}
	}
	return matches
}

// sorted returns a copy of the index with packages and their files ordered
// deterministically.
func (fi *FilesIndex) sorted() *FilesIndex {
	sorted := &FilesIndex{
		Packages: make([]PackageFileList, len(fi.Packages)),
	}
	for i, pkg := range fi.Packages {
		sorted.Packages[i] = pkg
		sorted.Packages[i].Files = append([]string(nil), pkg.Files...)
		sort.Strings(sorted.Packages[i].Files)
	}
	sort.Slice(sorted.Packages, func(i, j int) bool {
		a, b := sorted.Packages[i], sorted.Packages[j]
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Version != b.Version {
			return a.Version < b.Version
		}
		return a.Release < b.Release
	})
	return sorted
}
