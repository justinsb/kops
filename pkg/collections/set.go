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

// Package collections provides generic collection types and helpers for kOps.
// It aliases k8s.io/apimachinery/pkg/util/sets so values remain directly
// interoperable with existing Kubernetes set types across the codebase.
package collections

import (
	"cmp"

	"k8s.io/apimachinery/pkg/util/sets"
)

// Set is a generic set of comparable elements backed by k8s.io/apimachinery/pkg/util/sets.Set.
type Set[T comparable] = sets.Set[T]

// NewSet creates a Set initialized with the given items.
func NewSet[T comparable](items ...T) Set[T] {
	return sets.New(items...)
}

// KeySet creates a Set containing all keys of m.
func KeySet[T comparable, V any](m map[T]V) Set[T] {
	return sets.KeySet(m)
}

// List returns the elements of s as a sorted slice.
func List[T cmp.Ordered](s Set[T]) []T {
	return sets.List(s)
}
