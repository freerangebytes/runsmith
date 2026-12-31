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

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

const defaultExecutionName = "runbookexecution"

type RunbookExecutionBuilder struct {
	obj *runsmithv1alpha1.RunbookExecution

	parameters []runsmithv1alpha1.RunbookParameterInput
	secrets    []runsmithv1alpha1.RunbookSecretInput
}

// NewRunbookExecutionBuilder creates a new builder for constructing RunbookExecutions.
func NewRunbookExecutionBuilder() *RunbookExecutionBuilder {
	return &RunbookExecutionBuilder{
		obj: &runsmithv1alpha1.RunbookExecution{
			ObjectMeta: metav1.ObjectMeta{
				Name:      defaultExecutionName,
				Namespace: defaultNamespace,
				UID:       types.UID("11111111-2222-3333-4444-555555555555"),
			},
			Spec: runsmithv1alpha1.RunbookExecutionSpec{
				RunbookName: defaultRunbookName,
				Parameters: []runsmithv1alpha1.RunbookParameterInput{
					{
						Name:  DefaultRunbookStringParameterName,
						Value: "aValue",
					},
				},
			},
		},
	}
}

// WithName sets the name of the RunbookExecution
func (b *RunbookExecutionBuilder) WithName(name string) *RunbookExecutionBuilder {
	b.obj.Name = name
	return b
}

// WithNamespace sets the namespace of the RunbookExecution
func (b *RunbookExecutionBuilder) WithNamespace(namespace string) *RunbookExecutionBuilder {
	b.obj.Namespace = namespace
	return b
}

// WithUID sets the UID for the RunbookExecution
func (b *RunbookExecutionBuilder) WithUID(uid string) *RunbookExecutionBuilder {
	b.obj.UID = types.UID(uid)
	return b
}

// WithCompletionTime sets the completion time for the RunbookExecution
func (b *RunbookExecutionBuilder) WithCompletionTime(duration time.Duration) *RunbookExecutionBuilder {
	age := metav1.NewTime(time.Now().Add(duration))
	b.obj.Status.CompletionTime = &age

	return b
}

// WithRunbook sets the RunbookName for the execution
func (b *RunbookExecutionBuilder) WithRunbook(runbook string) *RunbookExecutionBuilder {
	b.obj.Spec.RunbookName = runbook
	return b
}

// WithParameter adds the parameter and value to the RunbookExecution. It overrides any default parameters. If called multiple times, all
// parameters will be added.
func (b *RunbookExecutionBuilder) WithParameter(name string, value string) *RunbookExecutionBuilder {
	b.parameters = append(b.parameters, runsmithv1alpha1.RunbookParameterInput{
		Name:  runsmithv1alpha1.InputName(name),
		Value: value,
	})

	return b
}

// SetParameters sets the parameters to use for the RunbookExecution
func (b *RunbookExecutionBuilder) SetParameters(parameters []runsmithv1alpha1.RunbookParameterInput) *RunbookExecutionBuilder {
	b.parameters = deepCopySlice(parameters)

	return b
}

// WithSecret adds the secret and value to the RunbookExecution. It overrides any default secrets. If called multiple times, all
// secrets will be added.
func (b *RunbookExecutionBuilder) WithSecret(name string, secretName string, secretKey string) *RunbookExecutionBuilder {
	b.secrets = append(b.secrets, runsmithv1alpha1.RunbookSecretInput{
		Name: runsmithv1alpha1.InputName(name),
		Secret: runsmithv1alpha1.SecretKeyRef{
			Name: runsmithv1alpha1.ResourceName(secretName),
			Key:  secretKey,
		},
	})

	return b
}

// SetSecrets sets the secrets to use for the RunbookExecution
func (b *RunbookExecutionBuilder) SetSecrets(secrets []runsmithv1alpha1.RunbookSecretInput) *RunbookExecutionBuilder {
	b.secrets = deepCopySlice(secrets)

	return b
}

// WithRunbookSpec sets the runbook spec for the job
func (b *RunbookExecutionBuilder) WithRunbookSpec(runbookSpec runsmithv1alpha1.RunbookSpec) *RunbookExecutionBuilder {
	b.obj.Status.Runbook = runbookSpec.DeepCopy()

	return b
}

// Build returns a deep copy of the RunbookExecution
func (b *RunbookExecutionBuilder) Build() *runsmithv1alpha1.RunbookExecution {
	if b.parameters != nil {
		b.obj.Spec.Parameters = b.parameters
	}

	if b.secrets != nil {
		b.obj.Spec.Secrets = b.secrets
	}

	return b.obj.DeepCopy()
}
