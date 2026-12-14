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

// Delta describes a delta package that may be used for an update to save on bandwidth
// for the users.
//
// Delta upgrades are determined by placing the <DeltaPackages> section into the index, with
// each Delta listed with a releaseFrom. If the user is currently using one of the listed
// releaseFrom IDs in their installation, that delta package will be selected instead of the
// full package.
type Delta struct {
	ReleaseFrom int    `xml:"releaseFrom,attr,omitempty"` // Delta from specified release to this one
	PackageURI  string // Relative location to the package
	PackageSize int64  // Actual size on disk of the .eopkg
	PackageHash string // Sha1sum for this package
}
