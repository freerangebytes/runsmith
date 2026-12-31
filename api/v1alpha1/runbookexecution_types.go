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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

type Requester struct {
	// +kubebuilder:validation:MinLength=1
	Username string `json:"username"`

	// The UID of the user
	// +optional
	UID string `json:"uid,omitempty"`

	// The groups the requester belongs to
	// +listType=atomic
	// +optional
	Groups []string `json:"groups,omitempty"`
}

// RunsmithExecutionContext is context of the execution and is set
// at admission. Anything that is user supplied is overwritten and
// updates will be rejected.
type RunsmithExecutionContext struct {
	CreatedBy Requester `json:"createdBy"`
}

type RunbookParameterInput struct {
	// Name of the parameter
	Name InputName `json:"name"`

	// Value for the parameter
	// +kubebuilder:validation:MaxLength=10240
	Value string `json:"value"`
}

type RunbookSecretInput struct {
	// Name of the secret defined in the runbook
	Name InputName `json:"name"`

	// The secret reference
	Secret SecretKeyRef `json:"secret,omitempty"`
}

// RunbookExecutionSpec defines the desired state of RunbookExecution
// +required
// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec is immutable after execution"
type RunbookExecutionSpec struct {
	// The name of the runbook to execute
	// +kubebuilder:validation:MinLength=1
	RunbookName string `json:"runbookName"`

	// Parameter input for the runbook. All required parameters must be specified.
	// +kubebuilder:validation:MaxItems=50
	// +listType=map
	// +listMapKey=name
	Parameters []RunbookParameterInput `json:"parameters,omitempty"`

	// Secret input for the runbook. All required secrets must be specified.
	// +kubebuilder:validation:MaxItems=50
	// +listType=map
	// +listMapKey=name
	Secrets []RunbookSecretInput `json:"secrets,omitempty"`

	// RunsmithExecutionContext is admission managed context about the execution.
	// +optional
	RunsmithExecutionContext *RunsmithExecutionContext `json:"runsmithExecutionContext,omitempty"`
}

// RunbookExecutionStatus defines the observed state of RunbookExecution.
type RunbookExecutionStatus struct {
	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the RunbookExecution resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// The runbook's spec as it was when the execution started.
	// +optional
	Runbook *RunbookSpec `json:"runbook,omitempty"`

	// The termination messages from the containers defined in the runbook Pod spec.
	// +optional
	Outputs map[string]string `json:"outputs,omitempty"`

	// The time the execution started
	StartTime *metav1.Time `json:"startTime,omitempty"`
	// The time the execution completed
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// RunbookExecution is the Schema for the runbookexecutions API
type RunbookExecution struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of RunbookExecution
	// +required
	Spec RunbookExecutionSpec `json:"spec"`

	// status defines the observed state of RunbookExecution
	// +optional
	Status RunbookExecutionStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// RunbookExecutionList contains a list of RunbookExecution
type RunbookExecutionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []RunbookExecution `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &RunbookExecution{}, &RunbookExecutionList{})
		return nil
	})
}
