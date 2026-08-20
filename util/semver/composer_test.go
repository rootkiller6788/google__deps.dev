// Copyright 2023 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package semver

import "testing"

// Composer-specific tests.
// TODO: Investigate Composer's version semantics further.

var composerVersionParseTests = []versionParseTest{
	// The following tests are taken from advisory ranges observed in the wild.
	v("6.3.5.1", "", "6.3.5.1"),   // GHSA-jvg4-9rc2-wvcr.
	v("6.13.8.2", "", "6.13.8.2"), // GHSA-mrvj-7q4f-5p42.
	v("1.2.5", "", "1.2.5"),       // GHSA-mrvj-7q4f-5p42.
	v("2022.07", "", "2022.7"),    // GHSA-m8gv-gvhf-7rhp.
	v("v1.1", "", "1.1"),          // GHSA-rr5c-69c9-gj9f.

	// The following test is taken from a real package seen in the wild
	v("V1.0.0", "", "1.0.0"), // h2o-work/laravel-permission-manager

	// The following is an artificial test case
	v("vv1.1", "invalid version `vv1.1`", ""), // too many 'v's.
}

func TestComposerVersionParse(t *testing.T) {
	testVersionParse(t, Composer, composerVersionParseTests)
}

// Composer-specific constraint tests. Constraint parsing was previously
// unimplemented for Composer; the tokenizer indexed a table that had no
// entry for it, causing a panic on any Composer constraint.
var composerConstraintParseTests = []struct {
	cs, debug string
}{
	{"", "{[0.0.0:∞.∞.∞]}"}, // Empty constraint means everything.
	{"1.2.3", "{1.2.3}"},
	{"^1.2.3", "{[1.2.3:1.∞.∞]}"},
	{"^0.2.3", "{[0.2.3:0.2.∞]}"},
	{"~1", "{[1.0.0:1.∞.∞]}"},
	{"~1.2", "{[1.2.0:1.∞.∞]}"},
	{"~1.2.3", "{[1.2.3:1.2.∞]}"},
	{">=1.0 <2.0", "{[1.0.0:2.0.0)}"},
	{">=1.0,<2.0", "{[1.0.0:2.0.0)}"},
	{"1.2.*", "{[1.2.0:1.2.∞]}"},
	{"1.0 - 2.0", "{[1.0.0:2.0.∞]}"},
	{"^1.0.0 || ^3.0.0", "{[1.0.0:1.∞.∞],[3.0.0:3.∞.∞]}"},
}

func TestComposerConstraintParse(t *testing.T) {
	for _, test := range composerConstraintParseTests {
		c := parseConstraint(t, Composer, test.cs)
		if got, want := c.set.String(), test.debug; got != want {
			t.Errorf("%s constraint %q = %s, want %s", Composer, test.cs, got, want)
		}
	}
}

// TestComposerConstraintMatch checks that the parsed constraints match and
// exclude the expected concrete versions.
func TestComposerConstraintMatch(t *testing.T) {
	tests := []struct {
		cs      string
		matches []string
		excludes []string
	}{
		{"^1.2.3", []string{"1.2.3", "1.3.0", "1.9.9"}, []string{"1.2.2", "2.0.0"}},
		{"~1.2", []string{"1.2.0", "1.2.9", "1.9.9"}, []string{"1.1.9", "2.0.0"}},
		{"~1.2.3", []string{"1.2.3", "1.2.9"}, []string{"1.2.2", "1.3.0"}},
		{">=1.0 <2.0", []string{"1.0.0", "1.5.0"}, []string{"0.9.9", "2.0.0"}},
		{"1.2.*", []string{"1.2.0", "1.2.9"}, []string{"1.1.9", "1.3.0"}},
		{"1.0 - 2.0", []string{"1.0.0", "2.0.0", "2.0.9"}, []string{"0.9.9", "2.1.0"}},
		{"^1.0.0 || ^3.0.0", []string{"1.5.0", "3.5.0"}, []string{"0.9.9", "2.5.0", "4.0.0"}},
		{"", []string{"0.0.1", "9.9.9"}, []string{}},
	}
	for _, test := range tests {
		c := parseConstraint(t, Composer, test.cs)
		for _, v := range test.matches {
			if ok, err := c.set.Match(v); err != nil || !ok {
				t.Errorf("%s constraint %q should match %q (got ok=%v, err=%v)", Composer, test.cs, v, ok, err)
			}
		}
		for _, v := range test.excludes {
			if ok, err := c.set.Match(v); err != nil || ok {
				t.Errorf("%s constraint %q should exclude %q (got ok=%v, err=%v)", Composer, test.cs, v, ok, err)
			}
		}
	}
}
