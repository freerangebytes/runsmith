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

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const defaultPodName = "test-pod"

type PodBuilder struct {
	obj *corev1.Pod

	containers          []corev1.Container
	terminationMessages map[string]string
}

func NewPodBuilder() *PodBuilder {
	container := NewContainerBuilder().Build()

	return &PodBuilder{
		obj: &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{
				Name:      defaultPodName,
				Namespace: defaultNamespace,
			},
			Spec: corev1.PodSpec{
				RestartPolicy: "Never",
				Containers: []corev1.Container{
					container,
				},
			},
		},
		terminationMessages: make(map[string]string),
	}
}

// WithName sets the name of the pod
func (b *PodBuilder) WithName(name string) *PodBuilder {
	b.obj.Name = name
	return b
}

// WithNamespace sets the namespace for the pod
func (b *PodBuilder) WithNamespace(namespace string) *PodBuilder {
	b.obj.Namespace = namespace
	return b
}

// WithContainer sets a container for the pod. It overrides the default container.
// If called multiple times, all containers will be added.
func (b *PodBuilder) WithContainer(container corev1.Container) *PodBuilder {
	b.containers = append(b.containers, *container.DeepCopy())
	return b
}

// WithCreationTimestamp sets the creation timestamp for the pod.
func (b *PodBuilder) WithCreationTimestamp(creationTime time.Time) *PodBuilder {
	b.obj.CreationTimestamp = metav1.NewTime(creationTime)
	return b
}

// WithLabel adds a label to the pod.
func (b *PodBuilder) WithLabel(key, value string) *PodBuilder {
	if b.obj.Labels == nil {
		b.obj.Labels = make(map[string]string)
	}

	b.obj.Labels[key] = value
	return b
}

// WithTerminationMessage sets the termination message for the specified container.
func (b *PodBuilder) WithTerminationMessage(containerName, message string) *PodBuilder {
	b.terminationMessages[containerName] = message
	return b
}

// WithPhase sets the phase for the pod.
func (b *PodBuilder) WithPhase(phase corev1.PodPhase) *PodBuilder {
	b.obj.Status.Phase = phase
	return b
}

// Build returns a deep copy of the Pod
func (b *PodBuilder) Build() *corev1.Pod {
	if b.containers != nil {
		b.obj.Spec.Containers = b.containers
	}

	// This MUST come after setting the containers on the spec as it depends on it
	if len(b.terminationMessages) != 0 {
		statuses := []corev1.ContainerStatus{}

		for _, container := range b.obj.Spec.Containers {
			if message, ok := b.terminationMessages[container.Name]; ok {
				statuses = append(statuses, corev1.ContainerStatus{
					Name: container.Name,
					State: corev1.ContainerState{
						Terminated: &corev1.ContainerStateTerminated{
							Message: message,
						},
					},
				})
			}

		}

		b.obj.Status.ContainerStatuses = statuses
	}

	return b.obj.DeepCopy()
}

// BuildTemplate returns PodTemplateSpec from the builder
func (b *PodBuilder) BuildTemplate() *corev1.PodTemplateSpec {

	return &corev1.PodTemplateSpec{
		Spec: b.Build().Spec,
	}
}
