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
*/

package observability

import (
	"reflect"
	"testing"
)

func TestParseExtraAnnotations(t *testing.T) {
	got, err := parseExtraAnnotations(map[string]string{}, "key=env=prod,empty=,plain=value")
	if err != nil {
		t.Fatalf("parseExtraAnnotations() error = %v", err)
	}
	want := map[string]string{"key": "env=prod", "empty": "", "plain": "value"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseExtraAnnotations() = %v, want %v", got, want)
	}
}

func TestParseExtraAnnotationsInvalid(t *testing.T) {
	for _, input := range []string{"=value", "key", "key=value,=other"} {
		if _, err := parseExtraAnnotations(map[string]string{}, input); err == nil {
			t.Errorf("parseExtraAnnotations(%q) expected an error", input)
		}
	}
}
