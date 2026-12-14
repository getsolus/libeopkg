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

package shared

import (
	"encoding/xml"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackageMarshal(t *testing.T) {
	pkg := Package{
		Name:    "nvidia-open",
		Summary: LocalisedFields{{Value: "NVIDIA open GPU kernel modules", Lang: "en"}},
		License: []string{"GPL-2.0-only", "MIT"},
	}

	b, err := xml.Marshal(pkg)
	if err != nil {
		t.Fatalf("Unable to marshal package: %s", err)
	}
	out := string(b)

	for _, want := range []string{
		"<License>GPL-2.0-only</License>",
		"<License>MIT</License>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Expected %q in output: %s", want, out)
		}
	}

	for _, unwanted := range []string{
		"<RuntimeDependencies>",
		"<Provides>",
		"<Conflicts>",
		"<Replaces>",
		"<DeltaPackages>",
	} {
		if strings.Contains(out, unwanted) {
			t.Errorf("Did not expect %q in empty package output: %s", unwanted, out)
		}
	}

	deps := []Dependency{{Name: "glibc"}}
	conflicts := []string{"foo"}
	replaces := []string{"bar"}
	deltas := []Delta{{
		ReleaseFrom: 102,
		PackageURI:  "z/zed/zed-102-104-1-x86_64.delta.eopkg",
		PackageSize: 80492825,
		PackageHash: "945cb02348e958e49802b68a464a5f6e704fa187",
	}}
	pkg.RuntimeDependencies = &deps
	pkg.Conflicts = &conflicts
	pkg.Replaces = &replaces
	pkg.Provides = &Provides{PkgConfig: []string{"nvidia-open.pc"}}
	pkg.DeltaPackages = &deltas

	b, err = xml.Marshal(pkg)
	if err != nil {
		t.Fatalf("Unable to marshal populated package: %s", err)
	}
	out = string(b)

	if strings.Index(out, "<Conflicts>") > strings.Index(out, "<Replaces>") {
		t.Errorf("Conflicts should be emitted before Replaces: %s", out)
	}
	for _, want := range []string{
		"<RuntimeDependencies>",
		"<Dependency>glibc</Dependency>",
		"<Provides>",
		"<PkgConfig>nvidia-open.pc</PkgConfig>",
		"<DeltaPackages>",
		`<Delta releaseFrom="102">`,
		"<PackageURI>z/zed/zed-102-104-1-x86_64.delta.eopkg</PackageURI>",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Expected %q in output: %s", want, out)
		}
	}
}

func TestPackageClean(t *testing.T) {
	deps := []Dependency{}
	deltas := []Delta{}
	pkg := Package{
		Summary:             LocalisedFields{{Value: " summary ", Lang: "en"}},
		Description:         LocalisedFields{{Value: " description ", Lang: "en"}},
		RuntimeDependencies: &deps,
		Provides:            &Provides{},
		DeltaPackages:       &deltas,
	}

	pkg.Clean()

	if pkg.Summary[0].Value != "summary" {
		t.Errorf("Summary was not cleaned: %q", pkg.Summary[0].Value)
	}
	if pkg.Description[0].Value != "description" {
		t.Errorf("Description was not cleaned: %q", pkg.Description[0].Value)
	}
	if pkg.RuntimeDependencies != nil {
		t.Errorf("Empty RuntimeDependencies was not normalized to nil")
	}
	if pkg.Provides != nil {
		t.Errorf("Empty Provides was not normalized to nil")
	}
	if pkg.DeltaPackages != nil {
		t.Errorf("Empty DeltaPackages was not normalized to nil")
	}
}

// GetPathComponent will get the source part of the string which is used
// in all subdirectories of the repository.
//
// For all packages with a source name of 4 or more characters, the path
// component will be split on this, i.e.:
//
//	libr/libreoffice
//
// For all other packages, the first letter of the source name is used, i.e.:
//
//	n/nano
func (p *Package) GetPathComponent() string {
	nom := strings.ToLower(p.Source.Name)
	letter := nom[0:1]
	if strings.HasPrefix(nom, "lib") && len(nom) > 3 {
		return filepath.Join(nom[0:4], nom)
	}
	return filepath.Join(letter, nom)
}
