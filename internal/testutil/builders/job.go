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
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

const defaultJobName = "test-job"

var JobFailed = batchv1.JobCondition{
	Status: corev1.ConditionTrue,
	Type:   batchv1.JobFailed,
	Reason: "TestFailure",
}

var JobSucceeded = batchv1.JobCondition{
	Status: corev1.ConditionTrue,
	Type:   batchv1.JobComplete,
	Reason: "TestSuccess",
}

type JobBuilder struct {
	obj *batchv1.Job

	containers []corev1.Container
}

func NewJobBuilder() *JobBuilder {
	container := NewContainerBuilder().Build()

	return &JobBuilder{
		obj: &batchv1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:      defaultJobName,
				Namespace: defaultNamespace,
			},
			Spec: batchv1.JobSpec{
				Template: corev1.PodTemplateSpec{
					Spec: corev1.PodSpec{
						RestartPolicy: "Never",
						Containers: []corev1.Container{
							container,
						},
					},
				},
			},
		},
	}
}

// WithName sets the name of the job
func (b *JobBuilder) WithName(name string) *JobBuilder {
	b.obj.Name = name
	return b
}

// WithNamespace sets the namespace for the job
func (b *JobBuilder) WithNamespace(namespace string) *JobBuilder {
	b.obj.Namespace = namespace
	return b
}

// WithContainer sets a container for the job. It overrides the default container.
// If called multiple times, all containers will be added.
func (b *JobBuilder) WithContainer(container corev1.Container) *JobBuilder {
	b.containers = append(b.containers, *container.DeepCopy())
	return b
}

// WithCondition sets a conditions for the job. If called multiple times, all conditions will be added.
func (b *JobBuilder) WithCondition(condition batchv1.JobCondition) *JobBuilder {
	b.obj.Status.Conditions = append(b.obj.Status.Conditions, *condition.DeepCopy())

	return b
}

// SetSucceeded sets the JobCompleted condition representing a successful job. It does
// not change any other conditions.
func (b *JobBuilder) SetSucceeded() *JobBuilder {
	b.WithCondition(JobSucceeded)
	return b
}

// SetFailed sets the JobFailed condition representing a failed job. It does
// not change any other conditions.
func (b *JobBuilder) SetFailed() *JobBuilder {
	b.WithCondition(JobFailed)
	return b
}

// WithUID sets the UID for the job
func (b *JobBuilder) WithUID(uid string) *JobBuilder {
	b.obj.UID = types.UID(uid)
	return b
}

// Build returns a deep copy of the job
func (b *JobBuilder) Build() *batchv1.Job {
	if b.containers != nil {
		b.obj.Spec.Template.Spec.Containers = b.containers
	}

	return b.obj.DeepCopy()
}
