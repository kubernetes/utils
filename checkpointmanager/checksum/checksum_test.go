/*
Copyright 2026 The Kubernetes Authors.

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

package checksum

import "testing"

type data struct {
	Name    string
	Devices map[string][]string
	Count   *int
}

// TestNew pins what k8s.io/kubernetes/pkg/kubelet/checkpointmanager/checksum
// returns for the same input. Checkpoint files contain these values.
func TestNew(t *testing.T) {
	one := 1
	testCases := []struct {
		data any
		want Checksum
	}{
		{`{"a":1}`, 450284253},
		{[]byte(`{"a":1}`), 1187653614},
		{data{"n", map[string][]string{"b": {"2"}, "a": {"1"}}, &one}, 3372207220},
	}

	for i, tc := range testCases {
		if got := New(tc.data); got != tc.want {
			t.Errorf("[%d]: expected %d, got %d", i, tc.want, got)
		}
	}
}
