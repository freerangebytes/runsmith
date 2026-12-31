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

import corev1 "k8s.io/api/core/v1"

const defaultContainerName = "test-container"
const defaultContainerImage = "alpine:latest"

type ContainerBuilder struct {
	obj corev1.Container
}

// NewContainerBuilder creats a new ContainerBuilder with defaults.
func NewContainerBuilder() *ContainerBuilder {
	return &ContainerBuilder{
		obj: corev1.Container{
			Name:  defaultContainerName,
			Image: defaultContainerImage,
		},
	}
}

// WithName sets the name for the container
func (b *ContainerBuilder) WithName(name string) *ContainerBuilder {
	b.obj.Name = name

	return b
}

// WithImage sets the image for the container
func (b *ContainerBuilder) WithImage(image string) *ContainerBuilder {
	b.obj.Image = image

	return b
}

// WithEnvVar adds an EnvVar to the container.
func (b *ContainerBuilder) WithEnvVar(envVar corev1.EnvVar) *ContainerBuilder {
	b.obj.Env = append(b.obj.Env, *envVar.DeepCopy())

	return b
}

// Build returns a deep copy of the resulting container from the builder.
func (b *ContainerBuilder) Build() corev1.Container {
	return *b.obj.DeepCopy()
}
