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
	"slices"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const defaultRunbookName = "runbook"

type RunbookBuilder struct {
	obj *runsmithv1alpha1.Runbook

	containers []corev1.Container
	parameters []runsmithv1alpha1.RunbookParameter
	secrets    []runsmithv1alpha1.RunbookSecret
}

// NewRunbookBuilder returns a new RunbookBuilder with defaults set
func NewRunbookBuilder() *RunbookBuilder {
	return &RunbookBuilder{
		obj: &runsmithv1alpha1.Runbook{
			ObjectMeta: metav1.ObjectMeta{
				Name:      defaultRunbookName,
				Namespace: defaultNamespace,
			},
			Spec: runsmithv1alpha1.RunbookSpec{
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{
						Containers: []corev1.Container{
							{
								Name:  defaultContainerName,
								Image: defaultContainerImage,
							},
						},
					},
				},
				Parameters: []runsmithv1alpha1.RunbookParameter{
					{
						InputMeta: runsmithv1alpha1.InputMeta{
							Name: runsmithv1alpha1.InputName(DefaultRunbookStringParameterName),
						},
						Type: "string",
					},
					{
						InputMeta: runsmithv1alpha1.InputMeta{
							Name: runsmithv1alpha1.InputName(DefaultRunbookIntParameterName),
						},
						Type: "int",
					},
				},
			},
		},
	}
}

// WithName sets the name for the Runbook
func (b *RunbookBuilder) WithName(name string) *RunbookBuilder {
	b.obj.Name = name
	return b
}

// WithNamespace sets the namespace for the Runbook
func (b *RunbookBuilder) WithNamespace(namespace string) *RunbookBuilder {
	b.obj.Namespace = namespace
	return b
}

// WithContainer sets a container for the pod definition. It overrides the default container.
// If called multiple times, all containers will be added.
func (b *RunbookBuilder) WithContainer(container corev1.Container) *RunbookBuilder {
	b.containers = append(b.containers, *container.DeepCopy())
	return b
}

// WithPd sets the pod spec for the runbook.
func (b *RunbookBuilder) WithPod(pod corev1.PodTemplateSpec) *RunbookBuilder {
	b.obj.Spec.Template = *pod.DeepCopy()

	return b
}

// WithParameter adds a parameter to the runbook. It overrides the default parameters.
// If called multiple times, all parameters will be added.
func (b *RunbookBuilder) WithParameter(param runsmithv1alpha1.RunbookParameter) *RunbookBuilder {
	b.parameters = append(b.parameters, *param.DeepCopy())

	return b
}

// SetParameters sets the parameters for the runbook. This overrides all defaults.
func (b *RunbookBuilder) SetParameters(params []runsmithv1alpha1.RunbookParameter) *RunbookBuilder {
	b.parameters = deepCopySlice(params)

	return b
}

// WithSecret adds a secret to the runbook. It overrides the default secrets.
// If called multiple times, all secrets will be added.
func (b *RunbookBuilder) WithSecret(secret runsmithv1alpha1.RunbookSecret) *RunbookBuilder {
	b.secrets = append(b.secrets, *secret.DeepCopy())

	return b
}

// SetSecrets sets the secrets for the runbook. This overrides all defaults.
func (b *RunbookBuilder) SetSecrets(secrets []runsmithv1alpha1.RunbookSecret) *RunbookBuilder {
	b.secrets = deepCopySlice(secrets)

	return b
}

// Build returns a deep copy of the Runbook
func (b *RunbookBuilder) Build() *runsmithv1alpha1.Runbook {
	if b.containers != nil {
		b.obj.Spec.Template.Spec.Containers = slices.Clone(b.containers)
	}

	if b.parameters != nil {
		b.obj.Spec.Parameters = b.parameters
	}

	if b.secrets != nil {
		b.obj.Spec.Secrets = b.secrets
	}

	return b.obj.DeepCopy()
}
