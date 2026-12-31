/*
Copyright 2026 Edward Smith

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

package builders

const defaultNamespace = "default"
const DefaultRunbookStringParameterName = "testparam"
const DefaultRunbookIntParameterName = "testintparam"

type deepCopier[T any] interface {
	*T
	DeepCopyInto(*T)
}

// deepCopySlice creates a copy of a slice, performing a DeepCopy of all elements in the slice.
func deepCopySlice[T any, P deepCopier[T]](src []T) []T {
	if src == nil {
		return nil
	}

	dst := make([]T, len(src))
	for i := range src {
		P(&src[i]).DeepCopyInto(&dst[i])
	}

	return dst
}
