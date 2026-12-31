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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// Shared metadata for all input types.
type InputMeta struct {
	Name InputName `json:"name"`

	// A description that can be shown when someone is selecting a value.
	// +optional
	Description *string `json:"description,omitempty"`

	// Whether the input is required.
	// +optional
	Required bool `json:"required,omitempty"`
}

// The type of a parameter
// +kubebuilder:validation:Enum=string;int;float;bool
type ParameterType string

// RunbookParameter defines the parameters for a runbook
// +kubebuilder:validation:XValidation:rule="self.type == 'string' || (!has(self.regex) && !has(self.minLength) && !has(self.maxLength))",message="regex, minLength and maxLength apply only to string parameters"
// +kubebuilder:validation:XValidation:rule="self.type in ['int', 'float'] || (!has(self.min) && !has(self.max))",message="min and max apply only to int and float parameters"
type RunbookParameter struct {
	InputMeta `json:",inline"`

	// The default value for the input.
	// +optional
	Default *string `json:"default,omitempty"`

	// The type for the parameter.
	Type ParameterType `json:"type"`

	// A regex expression to validate the parameter value against.
	// +optional
	Regex *string `json:"regex,omitempty"`

	// The minimum value the parameter can be.
	// +optional
	Min *string `json:"min,omitempty"`

	// The maximum value the parameter can be.
	// +optional
	Max *string `json:"max,omitempty"`

	// The minimum length for the parameter value. Only used for strings.
	// +kubebuilder:validation:Minimum=0
	// +optional
	MinLength *int `json:"minLength,omitempty"`

	// The maximum length for the parameter value. Only used for strings.
	// +kubebuilder:validation:Minimum=0
	// +optional
	MaxLength *int `json:"maxLength,omitempty"`
}

// RunbookSecret defines a secret reference that the user can supply to a runbook.
type RunbookSecret struct {
	InputMeta `json:",inline"`

	// The default value for the input.
	// +optional
	Default *SecretKeyRef `json:"default,omitempty"`

	// A list of allowed secret names
	// +kubebuilder:validation:items:MinLength=1
	// +optional
	Allowed []ResourceName `json:"allowed,omitempty"`

	// A regex expression to validate the secret name.
	// +optional
	AllowedPattern *string `json:"allowedPattern,omitempty"`
}

// RunbookSpec defines the desired state of Runbook
type RunbookSpec struct {

	// A description of the runbook.
	// +optional
	Description *string `json:"description,omitempty"`

	// The job template used when executing runbooks.
	Template corev1.PodTemplateSpec `json:"template"`

	// The number of times a runbook should retry if it fails.
	// +kubebuilder:default=0
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=10
	// +optional
	Retries *int32 `json:"retries,omitempty"`

	// How long the runbook may take before it is failed.
	// +optional
	Timeout *metav1.Duration `json:"timeout,omitempty"`

	// The parameters passed to the runbook. They will all be exposed as env variables
	// converted to all caps and prefixed with "PARAM_".
	// +kubebuilder:validation:MaxItems=50
	// +listType=map
	// +listMapKey=name
	Parameters []RunbookParameter `json:"parameters,omitempty"`

	// The secrets to pass to the runbook. These are references to k8s secrets and will be
	// mapped to env variables during the execution. The name will be converted to all caps
	// and prefixed with "SEC_".
	// +kubebuilder:validation:MaxItems=50
	// +listType=map
	// +listMapKey=name
	Secrets []RunbookSecret `json:"secrets,omitempty"`
}

// RunbookStatus defines the observed state of Runbook.
type RunbookStatus struct {
	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the Runbook resource.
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
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Runbook is the Schema for the runbooks API
type Runbook struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of Runbook
	// +required
	Spec RunbookSpec `json:"spec"`

	// status defines the observed state of Runbook
	// +optional
	Status RunbookStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// RunbookList contains a list of Runbook
type RunbookList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Runbook `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Runbook{}, &RunbookList{})
		return nil
	})
}
