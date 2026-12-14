//
// Copyright © 2017-2020 Solus Project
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

package shared

import (
	"fmt"
	"path/filepath"
)

// Package represents the package metadata shared between eopkg archives and
// repository indexes.
type Package struct {
	Name string
	// Brief description, one line, of the package functionality
	Summary LocalisedFields
	// A full fleshed description of the package
	Description         LocalisedFields
	IsA                 string `xml:"IsA,omitempty"`    // Legacy
	PartOf              string `xml:"PartOf,omitempty"` // component
	License             []string
	RuntimeDependencies *[]Dependency `xml:"RuntimeDependencies>Dependency,omitempty"`
	Conflicts           *[]string     `xml:"Conflicts>Package,omitempty"`
	Replaces            *[]string     `xml:"Replaces>Package,omitempty"`
	Provides            *Provides     `xml:"Provides,omitempty"`
	History             []Update      `xml:"History>Update"`
	// Binary details
	BuildHost           string
	Distribution        string
	DistributionRelease string
	Architecture        string
	InstalledSize       int64
	PackageSize         int64
	PackageHash         string
	PackageURI          string
	DeltaPackages       *[]Delta `xml:"DeltaPackages>Delta,omitempty"` // Only emitted in the repository index
	PackageFormat       string   // Version
	// Index needs this, so do we for source==release matching
	Source Source
}

// GetID will return the package ID for ferryd
func (p *Package) GetID() string {
	return filepath.Base(p.PackageURI)
}

// GetRelease is a helpful wrapper to return the package's current release
func (p *Package) GetRelease() int {
	return p.History[0].Release
}

// GetVersion is a helpful wrapper to return the package's current version
func (p *Package) GetVersion() string {
	return p.History[0].Version
}

// DeltaName returns the filename (without extension) of a delta package
func (p *Package) DeltaName(newRelease int) string {
	return fmt.Sprintf("%s-%d-%d-%s-%s",
		p.Name,
		p.GetRelease(),
		newRelease,
		p.DistributionRelease,
		p.Architecture)
}

// IsDeltaPossible will compare the two input packages and determine if it
// is possible for a delta to be considered. Note that we do not compare the
// distribution _name_ because Solus already had to do a rename once, and that
// broke delta updates. Let's not do that again. eopkg should in reality determine
// delta applicability based on repo origin + upgrade path, not names
func (p *Package) IsDeltaPossible(newPackage *Package) bool {
	return p.GetRelease() < newPackage.GetRelease() &&
		p.Name == newPackage.Name &&
		p.DistributionRelease == newPackage.DistributionRelease &&
		p.Architecture == newPackage.Architecture
}

// Normalize clears empty optional fields so they are omitted when marshalling.
func (p *Package) Normalize() {
	if p.RuntimeDependencies != nil && len(*p.RuntimeDependencies) == 0 {
		p.RuntimeDependencies = nil
	}
	if p.Provides != nil &&
		len(p.Provides.COMAR) == 0 &&
		len(p.Provides.PkgConfig) == 0 &&
		len(p.Provides.PkgConfig32) == 0 {
		p.Provides = nil
	}
	if p.DeltaPackages != nil && len(*p.DeltaPackages) == 0 {
		p.DeltaPackages = nil
	}
}

// Clean removes unnecessary whitespace, adds missing language attributes, and
// normalizes empty optional fields.
func (p *Package) Clean() {
	p.Summary.Clean()
	p.Description.Clean()
	p.Normalize()
}
