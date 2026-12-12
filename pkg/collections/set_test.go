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

package collections

import (
	"slices"
	"testing"

	"k8s.io/apimachinery/pkg/util/sets"
)

func TestNewSetAndList(t *testing.T) {
	s := NewSet("us-west1", "us-central1", "us-west1")
	s.Insert("us-east1")

	if got, want := s.Len(), 3; got != want {
		t.Fatalf("Len() = %d, want %d", got, want)
	}
	if !s.Has("us-east1") || s.Has("europe-west1") {
		t.Fatalf("unexpected membership in %v", s)
	}

	got := List(s)
	want := []string{"us-central1", "us-east1", "us-west1"}
	if !slices.Equal(got, want) {
		t.Errorf("List() = %v, want %v", got, want)
	}
}

func TestKeySet(t *testing.T) {
	m := map[string]int{"b": 2, "a": 1, "c": 3}
	got := List(KeySet(m))
	want := []string{"a", "b", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("List(KeySet()) = %v, want %v", got, want)
	}
}

func TestInteropWithApimachinerySets(t *testing.T) {
	var apimachinerySet sets.Set[string] = NewSet("a", "b")
	var collectionSet Set[string] = sets.New("b", "c")

	union := apimachinerySet.Union(collectionSet)
	got := List(union)
	want := []string{"a", "b", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("List(Union()) = %v, want %v", got, want)
	}
}
