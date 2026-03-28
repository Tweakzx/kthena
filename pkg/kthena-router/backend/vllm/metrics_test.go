/*
Copyright The Volcano Authors.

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

package vllm

import "testing"

func TestMetricPortOrDefault_UsesDefaultMetricPort(t *testing.T) {
	if got := metricPortOrDefault(0); got != 8000 {
		t.Fatalf("expected default metric port 8000, got %d", got)
	}
}

func TestMetricPortOrDefault_UsesWorkloadPort(t *testing.T) {
	if got := metricPortOrDefault(18000); got != 18000 {
		t.Fatalf("expected workload port 18000, got %d", got)
	}
}
