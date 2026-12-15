// Copyright 2026  Pantacor Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
//	Unless required by applicable law or agreed to in writing, software
//	distributed under the License is distributed on an "AS IS" BASIS,
//	WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//	See the License for the specific language governing permissions and
//	limitations under the License.
package state

import (
	"encoding/base64"
	"reflect"
	"testing"
)

func TestSignatureCoverageGeneralJWS(t *testing.T) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"pvs":{"include":["app/**"],"exclude":["app/notes"]}}`))
	state := PvrMap{
		"app/config": "abc",
		"app/notes":  "def",
		"other/file": "xyz",
		"_sigs/app": map[string]interface{}{
			"#spec": "pvs@2",
			"signatures": []interface{}{map[string]interface{}{
				"protected": header,
			}},
		},
	}
	protected, excluded, err := SignatureCoverage(state, "_sigs/app")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(protected, []string{"app/config"}) {
		t.Fatalf("protected = %v, want [app/config]", protected)
	}
	if !reflect.DeepEqual(excluded, []string{"app/notes"}) {
		t.Fatalf("excluded = %v, want [app/notes]", excluded)
	}
}

func TestParseSignatureMatchRejectsMalformedHeaders(t *testing.T) {
	for _, tc := range []struct {
		name      string
		signature PvrMap
	}{
		{"non-string spec", PvrMap{"#spec": 2}},
		{"missing header", PvrMap{"#spec": "pvs@2"}},
		{"malformed protected header", PvrMap{"#spec": "pvs@2", "protected": "!"}},
		{"missing match", PvrMap{"#spec": "pvs@2", "protected": "e30"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseSignatureMatch(tc.signature); err == nil {
				t.Fatal("ParseSignatureMatch accepted a malformed header")
			}
		})
	}
}
