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

package controller

import (
	"context"
	"slices"
	"time"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	builders "github.com/freerangebytes/runsmith/internal/testutil/builders"
	helpers "github.com/freerangebytes/runsmith/internal/testutil/helpers"
	. "github.com/onsi/ginkgo/v2" //nolint:staticcheck
	. "github.com/onsi/gomega"    //nolint:staticcheck
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type fakeClientOption func(*fake.ClientBuilder)

func withObjects(objs ...client.Object) fakeClientOption {
	return func(b *fake.ClientBuilder) {
		b.WithObjects(objs...)
	}
}

func WithInterceptors(funcs interceptor.Funcs) fakeClientOption {
	return func(b *fake.ClientBuilder) {
		b.WithInterceptorFuncs(funcs)
	}
}

func newFakeRunbookExecutionReconciler(opts ...fakeClientOption) *RunbookExecutionReconciler {
	GinkgoHelper()

	scheme := runtime.NewScheme()
	Expect(runsmithv1alpha1.AddToScheme(scheme)).To(Succeed())
	Expect(batchv1.AddToScheme(scheme)).To(Succeed())
	Expect(corev1.AddToScheme(scheme)).To(Succeed())

	builder := fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&runsmithv1alpha1.RunbookExecution{}).
		WithIndex(&runsmithv1alpha1.RunbookExecution{}, "spec.runbookName", runbookNameIndex)

	for _, opt := range opts {
		opt(builder)
	}

	c := builder.Build()

	return &RunbookExecutionReconciler{
		Client:    c,
		APIReader: c,
		Scheme:    scheme,
		Recorder:  events.NewFakeRecorder(100),
	}
}

func newRunbookExecutionReconciler() *RunbookExecutionReconciler {
	return &RunbookExecutionReconciler{
		Client:    k8sClient,
		APIReader: k8sClient,
		Scheme:    k8sClient.Scheme(),
		Recorder:  events.NewFakeRecorder(100),
	}
}

var _ = Describe("generateJobName", func() {
	It("should include the execution UID in the job name", func() {
		uid := types.UID("11111111-2222-3333-4444-555555555555")
		execution := &runsmithv1alpha1.RunbookExecution{
			ObjectMeta: metav1.ObjectMeta{
				UID: uid,
			},
		}

		Expect(generateJobName(execution)).To(ContainSubstring(string(uid)))

	})
})

var _ = Describe("jobStatus", func() {
	newJobCondition := func(status corev1.ConditionStatus, conditionType batchv1.JobConditionType) batchv1.JobCondition {
		return batchv1.JobCondition{
			Type:   conditionType,
			Status: status,
		}
	}

	DescribeTable("properly maps conditions to JobStatus", func(conditions []batchv1.JobCondition, expectedStatus JobStatus) {
		job := batchv1.Job{
			Status: batchv1.JobStatus{
				Conditions: conditions,
			},
		}
		status, _ := jobStatus(&job)
		Expect(status).To(Equal(expectedStatus))
	}, Entry("with  no true status conditions it should return running",
		[]batchv1.JobCondition{
			newJobCondition(corev1.ConditionFalse, batchv1.JobFailed),
			newJobCondition(corev1.ConditionFalse, batchv1.JobComplete),
		},
		JobRunning),
		Entry("ignores true conditions that don't relate to the job state",
			[]batchv1.JobCondition{
				newJobCondition(corev1.ConditionTrue, batchv1.JobControllerName),
			},
			JobRunning),
		Entry("shows the job as failed when the JobFailed condition is true",
			[]batchv1.JobCondition{
				newJobCondition(corev1.ConditionTrue, batchv1.JobFailed),
			},
			JobFailed),
		Entry("shows the job as succeeded when the JobComplete condition is true",
			[]batchv1.JobCondition{
				newJobCondition(corev1.ConditionTrue, batchv1.JobComplete),
			},
			JobSucceeded))

})

var _ = Describe("latestPod", func() {
	DescribeTable("should identify the latest pod", func(pods []corev1.Pod, expectedIndex int) {
		pod := latestPod(pods, corev1.PodSucceeded)

		if expectedIndex < 0 {
			Expect(pod).To(BeNil())
		} else {
			Expect(pod).To(BeIdenticalTo(&pods[expectedIndex]))
		}
	},
		Entry("when none have the correct phase", []corev1.Pod{
			*builders.NewPodBuilder().WithPhase(corev1.PodFailed).WithCreationTimestamp(time.Now()).Build(),
		}, -1),
		Entry("when one pod with the correct phase is present", []corev1.Pod{
			*builders.NewPodBuilder().WithPhase(corev1.PodSucceeded).WithCreationTimestamp(time.Now()).Build(),
		}, 0),
		Entry("when one pod with the correct phase is present", []corev1.Pod{
			*builders.NewPodBuilder().WithPhase(corev1.PodSucceeded).WithCreationTimestamp(time.Now().Add(-30 * time.Minute)).Build(),
			*builders.NewPodBuilder().WithPhase(corev1.PodSucceeded).WithCreationTimestamp(time.Now()).Build(),
			*builders.NewPodBuilder().WithPhase(corev1.PodSucceeded).WithCreationTimestamp(time.Now().Add(-130 * time.Minute)).Build(),
		}, 1))
})

var _ = Describe("failExecution", func() {
	var execution *runsmithv1alpha1.RunbookExecution

	BeforeEach(func() {
		execution = builders.NewRunbookExecutionBuilder().Build()
		helpers.CreateWithCleanup(ctx, k8sClient, execution)
	})

	It("should properly set values", func() {
		reconciler := newRunbookExecutionReconciler()

		reason := "RunbookNotFound"
		message := "The runbook was not found"

		Expect(reconciler.failExecution(ctx, execution, reason, message)).To(Succeed())

		updated := &runsmithv1alpha1.RunbookExecution{}
		Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(execution), updated)).To(Succeed())

		cond := meta.FindStatusCondition(updated.Status.Conditions, "Succeeded")
		Expect(cond).NotTo(BeNil())
		Expect(cond.Reason).To(Equal(reason))
		Expect(cond.Message).To(Equal(message))
		Expect(cond.Status).To(Equal(metav1.ConditionFalse))
	})

})

var _ = Describe("getExecution", func() {
	var execution *runsmithv1alpha1.RunbookExecution
	var reconciler *RunbookExecutionReconciler
	BeforeEach(func() {
		reconciler = newRunbookExecutionReconciler()
		execution = builders.NewRunbookExecutionBuilder().Build()

		helpers.CreateWithCleanup(ctx, k8sClient, execution)
	})

	It("should return a runbook execution when one exists", func() {
		request := ctrl.Request{
			NamespacedName: types.NamespacedName{
				Name:      execution.Name,
				Namespace: execution.Namespace,
			},
		}

		execution, err := reconciler.getExecution(ctx, request)

		Expect(err).NotTo(HaveOccurred())
		Expect(execution).To(Equal(execution))
	})

	It("should error if the execution doesn't exist.", func() {
		request := ctrl.Request{
			NamespacedName: types.NamespacedName{
				Name:      "differentName",
				Namespace: execution.Namespace,
			},
		}

		execution, err := reconciler.getExecution(ctx, request)

		Expect(err).To(HaveOccurred())
		Expect(execution).To(BeNil())
	})
})

var _ = Describe("snapshotRunbook", func() {
	var runbook *runsmithv1alpha1.Runbook
	var execution *runsmithv1alpha1.RunbookExecution
	var reconciler *RunbookExecutionReconciler

	BeforeEach(func() {
		reconciler = newRunbookExecutionReconciler()
		runbook = builders.NewRunbookBuilder().Build()
		execution = builders.NewRunbookExecutionBuilder().Build()

		helpers.CreateWithCleanup(ctx, k8sClient, runbook)
	})

	It("should copy the runbook to the runbook execution", func() {
		Expect(reconciler.snapshotRunbook(ctx, execution)).To(Succeed())

		Expect(execution.Status.Runbook).NotTo(BeNil())
		Expect(execution.Status.Runbook).To(Equal(&runbook.Spec))
	})

	It("should error when the runbook doesn't exist", func() {
		execution.Spec.RunbookName = execution.Spec.RunbookName + "1"
		Expect(reconciler.snapshotRunbook(ctx, execution)).NotTo(Succeed())
	})

})

var _ = Describe("getJob", func() {
	var job *batchv1.Job
	var execution *runsmithv1alpha1.RunbookExecution
	var reconciler *RunbookExecutionReconciler

	BeforeEach(func() {
		reconciler = newRunbookExecutionReconciler()
		execution = builders.NewRunbookExecutionBuilder().Build()
		job = builders.NewJobBuilder().WithName(generateJobName(execution)).Build()

		helpers.CreateWithCleanup(ctx, k8sClient, job)
	})

	It("should return the matching job if it exists", func() {
		returnedJob, err := reconciler.getJob(ctx, k8sClient, execution)

		Expect(err).NotTo(HaveOccurred())

		Expect(returnedJob).To(Equal(job))
	})

	It("should error when no matching job is found", func() {
		execution.UID = types.UID("11111111-2222-3333-6666-555555555555")
		returnedJob, err := reconciler.getJob(ctx, k8sClient, execution)

		Expect(err).To(HaveOccurred())
		Expect(returnedJob).To(BeNil())
	})
})

var _ = Describe("collectJobOutput", func() {
	const jobUID = "abc123"

	DescribeTable("should collect output from containers", func(pods []client.Object, expected map[string]string, expectedErr bool) {
		reconciler := newFakeRunbookExecutionReconciler(withObjects(pods...))
		job := builders.NewJobBuilder().WithUID(jobUID).Build()

		outputs, err := reconciler.collectJobOutput(ctx, job, JobSucceeded)
		if expectedErr {
			Expect(err).To(HaveOccurred())
		} else {
			Expect(err).NotTo(HaveOccurred())
		}

		Expect(outputs).To(Equal(expected))
	}, Entry("with no pods it should return an error", []client.Object{}, nil, true),
		Entry("with a pod that has no terminated messages it should output no output",
			[]client.Object{
				builders.NewPodBuilder().
					WithLabel(batchv1.ControllerUidLabel, jobUID).
					WithPhase(corev1.PodSucceeded).
					WithCreationTimestamp(time.Now()).
					Build(),
			},
			map[string]string{},
			false),
		Entry("with output for a single container, it should be returned",
			[]client.Object{
				builders.NewPodBuilder().
					WithLabel(batchv1.ControllerUidLabel, jobUID).
					WithPhase(corev1.PodSucceeded).
					WithCreationTimestamp(time.Now()).
					WithTerminationMessage("test-container", "test output message").
					Build(),
			},
			map[string]string{
				"test-container": "test output message",
			},
			false),
		Entry("with output for multiple containers, they should all be returned",
			[]client.Object{
				builders.NewPodBuilder().
					WithLabel(batchv1.ControllerUidLabel, jobUID).
					WithContainer(builders.NewContainerBuilder().WithName("test-container-1").Build()).
					WithContainer(builders.NewContainerBuilder().WithName("test-container-2").Build()).
					WithPhase(corev1.PodSucceeded).
					WithCreationTimestamp(time.Now()).
					WithTerminationMessage("test-container-1", "test output message").
					WithTerminationMessage("test-container-2", "different output").
					Build(),
			},
			map[string]string{
				"test-container-1": "test output message",
				"test-container-2": "different output",
			},
			false))
})

// TODO: Update to hande job output
var _ = Describe("updateExecutionFromJob", func() {
	const jobUID = "abc123"
	var job *batchv1.Job
	var execution *runsmithv1alpha1.RunbookExecution
	var reconciler *RunbookExecutionReconciler

	BeforeEach(func() {
		reconciler = newRunbookExecutionReconciler()
		execution = builders.NewRunbookExecutionBuilder().Build()
		pod := builders.NewPodBuilder().
			WithLabel(batchv1.ControllerUidLabel, jobUID).
			WithCreationTimestamp(time.Now()).
			WithTerminationMessage("test-container", "some output").
			WithPhase(corev1.PodSucceeded).
			Build()

		status := pod.Status

		helpers.CreateWithCleanup(ctx, k8sClient, execution)
		helpers.CreateWithCleanup(ctx, k8sClient, pod)

		pod.Status = status
		Expect(k8sClient.Status().Update(ctx, pod)).To(Succeed())
	})

	It("should return nothing if the job is running", func() {
		job = builders.NewJobBuilder().WithUID(jobUID).WithName(generateJobName(execution)).Build()
		Expect(reconciler.updateExecutionFromJob(ctx, execution, job)).To(Succeed())

		Expect(execution.Status.Conditions).To(BeEmpty())
	})

	It("should update the execution to have succeeded if the job finished successfully", func() {
		job = builders.NewJobBuilder().WithUID(jobUID).WithName(generateJobName(execution)).SetSucceeded().Build()
		Expect(reconciler.updateExecutionFromJob(ctx, execution, job)).To(Succeed())

		Expect(execution.Status.Outputs).To(HaveLen(1))

		Expect(execution.Status.Conditions).NotTo(BeEmpty())
		succeededCondition := meta.FindStatusCondition(execution.Status.Conditions, "Succeeded")
		completedCondition := meta.FindStatusCondition(execution.Status.Conditions, "Completed")

		Expect(succeededCondition).NotTo(BeNil())
		Expect(succeededCondition.Status).To(Equal(metav1.ConditionTrue))
		Expect(succeededCondition.Reason).To(Equal("ExecutionSucceeded"))
		Expect(succeededCondition.Message).NotTo(BeNil())

		Expect(completedCondition).NotTo(BeNil())
		Expect(completedCondition.Status).To(Equal(metav1.ConditionTrue))
		Expect(completedCondition.Reason).To(Equal("JobCompleted"))
		Expect(succeededCondition.Message).NotTo(BeNil())
	})

	It("should update the execution to have failed if the job finished as failed", func() {
		job = builders.NewJobBuilder().WithUID(jobUID).WithName(generateJobName(execution)).SetFailed().Build()
		Expect(reconciler.updateExecutionFromJob(ctx, execution, job)).To(Succeed())

		Expect(execution.Status.Outputs).To(BeEmpty())

		Expect(execution.Status.Conditions).NotTo(BeEmpty())
		succeededCondition := meta.FindStatusCondition(execution.Status.Conditions, "Succeeded")
		completedCondition := meta.FindStatusCondition(execution.Status.Conditions, "Completed")

		Expect(succeededCondition).NotTo(BeNil())
		Expect(succeededCondition.Status).To(Equal(metav1.ConditionFalse))
		Expect(succeededCondition.Reason).NotTo(BeNil())
		Expect(succeededCondition.Message).NotTo(BeNil())

		Expect(completedCondition).NotTo(BeNil())
		Expect(completedCondition.Status).To(Equal(metav1.ConditionTrue))
		Expect(completedCondition.Reason).To(Equal("JobFailed"))
		Expect(succeededCondition.Message).NotTo(BeNil())
	})

})

var _ = Describe("buildEnv", func() {
	type parameterFunc func() runsmithv1alpha1.RunbookParameterInput
	type secretFunc func() runsmithv1alpha1.RunbookSecretInput

	parameters := func(parameters ...parameterFunc) []runsmithv1alpha1.RunbookParameterInput {
		params := make([]runsmithv1alpha1.RunbookParameterInput, len(parameters))
		for i, param := range parameters {
			params[i] = param()

		}

		return params
	}

	p := func(name string, value string) parameterFunc {
		return func() runsmithv1alpha1.RunbookParameterInput {
			return runsmithv1alpha1.RunbookParameterInput{
				Name:  runsmithv1alpha1.InputName(name),
				Value: value,
			}
		}
	}

	secrets := func(secrets ...secretFunc) []runsmithv1alpha1.RunbookSecretInput {
		secs := make([]runsmithv1alpha1.RunbookSecretInput, len(secrets))
		for i, sec := range secrets {
			secs[i] = sec()

		}

		return secs
	}

	s := func(name string, secretName string, secretKey string) secretFunc {
		return func() runsmithv1alpha1.RunbookSecretInput {
			return runsmithv1alpha1.RunbookSecretInput{
				Name: runsmithv1alpha1.InputName(name),
				Secret: runsmithv1alpha1.SecretKeyRef{
					Name: runsmithv1alpha1.ResourceName(secretName),
					Key:  secretKey,
				},
			}
		}
	}

	defaultParam := func(name string, defaultVal string) runsmithv1alpha1.RunbookParameter {
		return runsmithv1alpha1.RunbookParameter{
			InputMeta: runsmithv1alpha1.InputMeta{
				Name: runsmithv1alpha1.InputName(name),
			},
			Default: &defaultVal,
		}

	}

	defaultSecret := func(name string, secretName string, secretKey string) runsmithv1alpha1.RunbookSecret {
		return runsmithv1alpha1.RunbookSecret{
			InputMeta: runsmithv1alpha1.InputMeta{
				Name: runsmithv1alpha1.InputName(name),
			},
			Default: &runsmithv1alpha1.SecretKeyRef{
				Name: runsmithv1alpha1.ResourceName(secretName),
				Key:  secretKey,
			},
		}
	}

	envVarVal := func(name string, value string) corev1.EnvVar {
		return corev1.EnvVar{
			Name:  name,
			Value: value,
		}
	}

	envVarFrom := func(name string, nameRef string, keyRef string) corev1.EnvVar {
		return corev1.EnvVar{
			Name: name,
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: nameRef,
					},
					Key: keyRef,
				},
			},
		}
	}

	envVars := func(vars ...corev1.EnvVar) []corev1.EnvVar {
		result := make([]corev1.EnvVar, len(vars))
		copy(result, vars)

		return result
	}

	DescribeTable("properly builds env variables when", func(r *runsmithv1alpha1.Runbook, parameters []runsmithv1alpha1.RunbookParameterInput, secrets []runsmithv1alpha1.RunbookSecretInput, expected []corev1.EnvVar) {
		var runbook = r
		if runbook == nil {
			runbook = builders.NewRunbookBuilder().Build()
		}
		executionBuilder := builders.NewRunbookExecutionBuilder().
			WithRunbookSpec(runbook.Spec).
			SetParameters([]runsmithv1alpha1.RunbookParameterInput{}).
			SetSecrets([]runsmithv1alpha1.RunbookSecretInput{})
		paramInput := make(map[string]string)
		secretInput := make(map[string]runsmithv1alpha1.SecretKeyRef)

		for _, param := range parameters {
			executionBuilder.WithParameter(string(param.Name), param.Value)
			paramInput[string(param.Name)] = param.Value
		}

		for _, secret := range secrets {
			executionBuilder.WithSecret(string(secret.Name), string(secret.Secret.Name), secret.Secret.Key)
			secretInput[string(secret.Name)] = secret.Secret
		}

		execution := executionBuilder.Build()

		envVars := buildEnv(execution)
		Expect(envVars).To(Equal(expected))
	},
		Entry("has one parameter",
			nil,
			parameters(p("example", "test")),
			[]runsmithv1alpha1.RunbookSecretInput{},
			envVars(envVarVal("RP_example", "test"))),
		Entry("has one secret",
			nil,
			[]runsmithv1alpha1.RunbookParameterInput{},
			secrets(s("sec1", "database", "password")),
			envVars(envVarFrom("RS_sec1", "database", "password"))),
		Entry("has a parameter and a secret",
			nil,
			parameters(p("param1", "test")),
			secrets(s("sec1", "database", "password")),
			envVars(envVarVal("RP_param1", "test"), envVarFrom("RS_sec1", "database", "password"))),
		Entry("has multiple parameters and secrets",
			nil,
			parameters(p("username", "test"), p("url", "example.com")),
			secrets(s("database", "database", "password"), s("signing", "signing", "key")),
			envVars(
				envVarVal("RP_username", "test"),
				envVarVal("RP_url", "example.com"),
				envVarFrom("RS_database", "database", "password"),
				envVarFrom("RS_signing", "signing", "key"))),
		Entry("defaults with no other values are handled",
			builders.NewRunbookBuilder().
				WithParameter(defaultParam("username", "original")).
				WithSecret(defaultSecret("database", "something", "else")).
				Build(),
			[]runsmithv1alpha1.RunbookParameterInput{},
			[]runsmithv1alpha1.RunbookSecretInput{},
			envVars(
				envVarVal("RP_username", "original"),
				envVarFrom("RS_database", "something", "else"))),
		Entry("defaults and parameters are merged",
			builders.NewRunbookBuilder().
				WithParameter(defaultParam("host", "example.com")).
				WithSecret(defaultSecret("signing", "signing", "key")).
				Build(),
			parameters(p("username", "test")),
			secrets(s("database", "database", "password")),
			envVars(
				envVarVal("RP_host", "example.com"),
				envVarFrom("RS_signing", "signing", "key"),
				envVarVal("RP_username", "test"),
				envVarFrom("RS_database", "database", "password"))),
		Entry("defaults that are overwritten are handled",
			builders.NewRunbookBuilder().
				WithParameter(defaultParam("username", "original")).
				WithSecret(defaultSecret("database", "something", "else")).
				Build(),
			parameters(p("username", "test")),
			secrets(s("database", "database", "password")),
			envVars(
				envVarVal("RP_username", "test"),
				envVarFrom("RS_database", "database", "password"))),
	)
})

var _ = Describe("buildJob", func() {
	var podTemplate *corev1.PodTemplateSpec
	var execution *runsmithv1alpha1.RunbookExecution
	var reconciler *RunbookExecutionReconciler

	buildJob := func() *batchv1.Job {
		GinkgoHelper()

		job, err := reconciler.buildJob(execution)

		Expect(err).NotTo(HaveOccurred())
		Expect(job).NotTo(BeNil())

		By("setting the job metadata")
		Expect(job.Name).To(Equal(generateJobName(execution)))
		Expect(job.Namespace).To(Equal(execution.Namespace))
		Expect(job.Annotations).To(HaveKeyWithValue(
			"runsmith.freerangebytes.com/runbook",
			execution.Spec.RunbookName))
		Expect(job.Annotations).To(HaveKeyWithValue(
			"runsmith.freerangebytes.com/execution",
			execution.Name,
		))

		By("setting the execution as the controller")
		Expect(metav1.IsControlledBy(job, execution)).To(BeTrue())

		return job
	}

	BeforeEach(func() {
		reconciler = newRunbookExecutionReconciler()

		podTemplate = builders.NewPodBuilder().BuildTemplate()
		runbook := builders.NewRunbookBuilder().WithPod(*podTemplate).Build()

		execution = builders.NewRunbookExecutionBuilder().WithRunbookSpec(runbook.Spec).Build()
	})

	It("should build a job from the execution", func() {
		job := buildJob()

		By("setting the job execution parameters")
		Expect(job.Spec.BackoffLimit).To(HaveValue(Equal(int32(0))))
		Expect(job.Spec.ActiveDeadlineSeconds).To(HaveValue(Equal(
			int64(reconciler.effectiveTimeout(execution.Status.Runbook).Seconds()),
		)))
		Expect(job.Spec.TTLSecondsAfterFinished).To(BeNil())

		By("configuring the pod template")
		pod := job.Spec.Template.Spec
		Expect(pod.RestartPolicy).To(Equal(corev1.RestartPolicyNever))
		Expect(pod.Containers).To(HaveLen(len(podTemplate.Spec.Containers)))
		Expect(pod.Containers[0].Env).To(Equal(buildEnv(execution)))
	})

	It("should have no env variables when no parameters are set", func() {
		execution.Spec.Parameters = []runsmithv1alpha1.RunbookParameterInput{}
		execution.Spec.Secrets = []runsmithv1alpha1.RunbookSecretInput{}

		job := buildJob()
		Expect(job.Spec.Template.Spec.Containers[0].Env).To(BeEmpty())
	})

	It("should set backoffLimit if retries is set", func() {
		retries := new(int32(5))
		execution.Status.Runbook.Retries = retries

		job := buildJob()
		Expect(job.Spec.BackoffLimit).To(HaveValue(Equal(*retries)))
	})

	It("should set TTLSecondsAfterFinished if JobTTL is set", func() {
		reconciler.JobTTL = 300 * time.Second

		job := buildJob()
		Expect(*job.Spec.TTLSecondsAfterFinished).To(HaveValue(Equal(int32(300))))
	})

	It("should keep existing container envvars", func() {
		container := builders.NewContainerBuilder().WithEnvVar(corev1.EnvVar{
			Name:  "HOST",
			Value: "example.com",
		}).Build()
		execution.Status.Runbook.Template.Spec.Containers[0] = container

		expectedEnv := slices.Concat(container.Env, buildEnv(execution))

		job := buildJob()
		Expect(job.Spec.Template.Spec.Containers[0].Env).To(Equal(expectedEnv))
	})
})

var _ = Describe("handleMissingJob", func() {
	var execution *runsmithv1alpha1.RunbookExecution
	var original *runsmithv1alpha1.RunbookExecution
	var reconciler *RunbookExecutionReconciler

	BeforeEach(func() {
		execution = builders.NewRunbookExecutionBuilder().Build()
		original = execution.DeepCopy()
		reconciler = newFakeRunbookExecutionReconciler(withObjects(execution))
	})

	It("should do nothing when the job is stale", func() {
		job := builders.NewJobBuilder().
			WithName(generateJobName(execution)).
			Build()

		reconciler.APIReader = fake.NewClientBuilder().
			WithScheme(reconciler.Scheme).
			WithObjects(job).
			Build()

		Expect(reconciler.handleMissingJob(ctx, execution)).To(Succeed())
		Expect(execution.Status).To(Equal(original.Status))
	})

	It("should propagate errors without failing the execution", func() {
		expectedErr := apierrors.NewServiceUnavailable("API server unavailable")

		reconciler.APIReader = fake.NewClientBuilder().
			WithScheme(reconciler.Scheme).
			WithInterceptorFuncs(interceptor.Funcs{
				Get: func(ctx context.Context, client client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
					return expectedErr
				},
			}).
			Build()

		Expect(reconciler.handleMissingJob(ctx, execution)).NotTo(Succeed())
		Expect(execution.Status).To(Equal(original.Status))
	})

	It("should properly record a missing job", func() {
		Expect(reconciler.handleMissingJob(ctx, execution)).To(Succeed())

		updated := &runsmithv1alpha1.RunbookExecution{}
		Expect(reconciler.Client.Get(ctx, client.ObjectKeyFromObject(execution), updated)).To(Succeed())

		cond := meta.FindStatusCondition(updated.Status.Conditions, "Succeeded")
		Expect(cond).NotTo(BeNil())
		Expect(cond.Reason).To(Equal("MissingJob"))
		Expect(cond.Status).To(Equal(metav1.ConditionFalse))
	})
})

var _ = Describe("startExecution", func() {
	var execution *runsmithv1alpha1.RunbookExecution
	var original *runsmithv1alpha1.RunbookExecution
	var reconciler *RunbookExecutionReconciler

	BeforeEach(func() {
		runbook := builders.NewRunbookBuilder().Build()
		execution = builders.NewRunbookExecutionBuilder().WithRunbookSpec(runbook.Spec).Build()
	})

	Context("when an error occurs", func() {
		BeforeEach(func() {
			reconciler = newFakeRunbookExecutionReconciler(withObjects(execution))
			original = execution.DeepCopy()
		})

		It("should return an error if setting the start time fails", func() {
			reconciler.Client = interceptor.NewClient(
				reconciler.Client.(client.WithWatch),
				interceptor.Funcs{
					SubResourceUpdate: func(ctx context.Context, client client.Client, subResourceName string, obj client.Object, opts ...client.SubResourceUpdateOption) error {
						return apierrors.NewServiceUnavailable("API server unavailable")
					},
				},
			)

			err := reconciler.startExecution(ctx, execution)
			Expect(apierrors.IsServiceUnavailable(err)).To(BeTrue())

			updated := &runsmithv1alpha1.RunbookExecution{}
			Expect(reconciler.Get(ctx, client.ObjectKeyFromObject(execution), updated)).To(Succeed())
			Expect(updated).To(Equal(original))
		})

		It("should return an error if buildJob fails", func() {
			reconciler.Scheme = runtime.NewScheme()

			err := reconciler.startExecution(ctx, execution)
			Expect(runtime.IsNotRegisteredError(err)).To(BeTrue())

			By("persisting the start time")
			updated := &runsmithv1alpha1.RunbookExecution{}
			Expect(reconciler.Client.Get(ctx, client.ObjectKeyFromObject(execution), updated)).To(Succeed())
			Expect(updated.Status.StartTime).NotTo(BeNil())

			By("not creating a job")
			jobs := &batchv1.JobList{}
			Expect(reconciler.Client.List(ctx, jobs)).To(Succeed())
			Expect(jobs.Items).To(BeEmpty())

		})
	})

	Context("when the execution starts successfully", func() {
		BeforeEach(func() {
			reconciler = newRunbookExecutionReconciler()
			snapshot := execution.Status.Runbook
			helpers.CreateWithCleanup(ctx, reconciler.Client, execution)

			execution.Status.Runbook = snapshot
			Expect(reconciler.Status().Update(ctx, execution)).To(Succeed())
		})

		It("should set the start time and create a job", func() {
			Expect(reconciler.startExecution(ctx, execution)).To(Succeed())

			By("persisting the start time")
			updated := &runsmithv1alpha1.RunbookExecution{}
			Expect(reconciler.Get(ctx, client.ObjectKeyFromObject(execution), updated)).To(Succeed())
			Expect(updated.Status.StartTime).NotTo(BeNil())

			By("creating a job")
			jobs := &batchv1.JobList{}
			Expect(reconciler.Client.List(ctx, jobs)).To(Succeed())
			Expect(jobs.Items).NotTo(BeEmpty())
			Expect(jobs.Items[0].Name).To(Equal(generateJobName(updated)))

		})
	})
})

var _ = Describe("RunbookExecution Controller", func() {
	Context("When reconciling a resource", func() {
		var runbook *runsmithv1alpha1.Runbook
		var execution *runsmithv1alpha1.RunbookExecution
		var reconciler *RunbookExecutionReconciler
		var req ctrl.Request

		BeforeEach(func() {
			runbook = builders.NewRunbookBuilder().Build()
			execution = builders.NewRunbookExecutionBuilder().
				WithRunbookSpec(runbook.Spec).
				Build()

			req = ctrl.Request{
				NamespacedName: client.ObjectKeyFromObject(execution),
			}
		})

		Context("when the execution lookup fails", func() {
			BeforeEach(func() {
				reconciler = newFakeRunbookExecutionReconciler(withObjects(execution))
				req = ctrl.Request{
					NamespacedName: types.NamespacedName{
						Namespace: execution.Namespace,
						Name:      "nonexistent",
					},
				}
			})

			It("it should exit with no error if the execution isn't found", func() {
				_, err := reconciler.Reconcile(ctx, req)
				Expect(err).NotTo(HaveOccurred())

				jobs := &batchv1.JobList{}
				Expect(reconciler.Client.List(ctx, jobs)).To(Succeed())
				Expect(jobs.Items).To(BeEmpty())
			})
		})

		Context("when the execution has completed", func() {
			BeforeEach(func() {
				oldTime := metav1.NewTime(time.Now().Add(-1 * time.Minute))
				execution.Status.CompletionTime = &oldTime

				oldExecution := builders.NewRunbookExecutionBuilder().
					WithName("old-execution").
					WithCompletionTime(-5 * time.Hour).
					Build()

				reconciler = newFakeRunbookExecutionReconciler(withObjects(execution, oldExecution))
				reconciler.ExecutionHistoryCount = 1
			})

			It("should return and perform a cleanup", func() {
				_, err := reconciler.Reconcile(ctx, req)
				Expect(err).NotTo(HaveOccurred())

				By("keeping only the most recently completed execution")
				executions := &runsmithv1alpha1.RunbookExecutionList{}
				Expect(reconciler.Client.List(ctx, executions)).To(Succeed())
				Expect(executions.Items).To(HaveLen(1))
				Expect(executions.Items[0].Name).To(Equal(execution.Name))
			})
		})

		Context("when the runbook fails to be snapshotted", func() {
			BeforeEach(func() {
				execution.Status.Runbook = nil
				reconciler = newFakeRunbookExecutionReconciler(withObjects(execution))
			})

			It("should not error when the runbook doesn't exist", func() {
				_, err := reconciler.Reconcile(ctx, req)
				Expect(err).NotTo(HaveOccurred())

				updated := &runsmithv1alpha1.RunbookExecution{}
				Expect(reconciler.Client.Get(ctx, client.ObjectKeyFromObject(execution), updated)).To(Succeed())

				cond := meta.FindStatusCondition(updated.Status.Conditions, "Succeeded")
				Expect(cond).NotTo(BeNil())
				Expect(cond.Reason).To(Equal("RunbookNotFound"))
				Expect(cond.Status).To(Equal(metav1.ConditionFalse))
			})

			It("errors when an unexpected error occurs", func() {
				expectedErr := apierrors.NewServiceUnavailable("API server unavailable")
				reconciler = newFakeRunbookExecutionReconciler(
					withObjects(execution),
					WithInterceptors(interceptor.Funcs{
						Get: func(ctx context.Context, c client.WithWatch,
							key client.ObjectKey, obj client.Object,
							opts ...client.GetOption) error {
							if _, ok := obj.(*runsmithv1alpha1.Runbook); ok {
								return expectedErr
							}
							return c.Get(ctx, key, obj, opts...)
						},
					}))

				_, err := reconciler.Reconcile(ctx, req)
				Expect(err).To(MatchError(expectedErr))
			})
		})

		Context("when the execution has invalid inputs", func() {
			BeforeEach(func() {
				execution.Spec.Parameters = append(execution.Spec.Parameters, runsmithv1alpha1.RunbookParameterInput{
					Name:  builders.DefaultRunbookIntParameterName,
					Value: "NaN",
				})

				reconciler = newFakeRunbookExecutionReconciler(withObjects(execution))
			})

			It("should fail the execution", func() {
				_, err := reconciler.Reconcile(ctx, req)
				Expect(err).To(Succeed())

				updated := &runsmithv1alpha1.RunbookExecution{}
				Expect(reconciler.Client.Get(ctx, client.ObjectKeyFromObject(execution), updated)).To(Succeed())

				cond := meta.FindStatusCondition(updated.Status.Conditions, "Succeeded")
				Expect(cond).NotTo(BeNil())
				Expect(cond.Reason).To(Equal("InvalidInput"))
				Expect(cond.Status).To(Equal(metav1.ConditionFalse))

				jobs := &batchv1.JobList{}
				Expect(reconciler.Client.List(ctx, jobs)).To(Succeed())
				Expect(jobs.Items).To(BeEmpty())

			})
		})

		Context("when no job exists for the execution", func() {
			BeforeEach(func() {
				reconciler = newFakeRunbookExecutionReconciler(withObjects(execution))
			})

			It("should start the job when the start time is missing", func() {
				_, err := reconciler.Reconcile(ctx, req)
				Expect(err).To(Succeed())

				jobs := &batchv1.JobList{}
				Expect(reconciler.Client.List(ctx, jobs)).To(Succeed())
				Expect(jobs.Items).To(HaveLen(1))
			})

			It("should not start the job when the start time is set", func() {
				executionStartTime := metav1.NewTime(time.Now().Add(-5 * time.Minute))
				execution.Status.StartTime = &executionStartTime
				Expect(reconciler.Status().Update(ctx, execution)).To(Succeed())

				_, err := reconciler.Reconcile(ctx, req)

				Expect(err).To(Succeed())

				jobs := &batchv1.JobList{}
				Expect(reconciler.Client.List(ctx, jobs)).To(Succeed())
				Expect(jobs.Items).To(BeEmpty())

				updated := &runsmithv1alpha1.RunbookExecution{}
				Expect(reconciler.Client.Get(ctx, client.ObjectKeyFromObject(execution), updated)).To(Succeed())

				cond := meta.FindStatusCondition(updated.Status.Conditions, "Succeeded")
				Expect(cond).NotTo(BeNil())
				Expect(cond.Reason).To(Equal("MissingJob"))
				Expect(cond.Status).To(Equal(metav1.ConditionFalse))
			})

			It("should error if the job lookup errors", func() {
				expectedErr := apierrors.NewServiceUnavailable("API server unavailable")
				reconciler = newFakeRunbookExecutionReconciler(
					withObjects(execution), WithInterceptors(interceptor.Funcs{
						Get: func(ctx context.Context, c client.WithWatch,
							key client.ObjectKey, obj client.Object,
							opts ...client.GetOption) error {
							if _, ok := obj.(*batchv1.Job); ok {
								return expectedErr
							}
							return c.Get(ctx, key, obj, opts...)
						},
					}))

				_, err := reconciler.Reconcile(ctx, req)

				Expect(err).To(MatchError(expectedErr))

				jobs := &batchv1.JobList{}
				Expect(reconciler.Client.List(ctx, jobs)).To(Succeed())
				Expect(jobs.Items).To(BeEmpty())
			})
		})

		Context("when a job exists for the execution", func() {
			var job *batchv1.Job

			BeforeEach(func() {
				job = builders.NewJobBuilder().
					WithName(generateJobName(execution)).
					SetSucceeded().
					Build()

				reconciler = newFakeRunbookExecutionReconciler(withObjects(execution, job))
			})

			It("should update the execution status", func() {
				_, err := reconciler.Reconcile(ctx, req)

				Expect(err).To(Succeed())

				updated := &runsmithv1alpha1.RunbookExecution{}
				Expect(reconciler.Client.Get(ctx, client.ObjectKeyFromObject(execution), updated)).To(Succeed())

				cond := meta.FindStatusCondition(updated.Status.Conditions, "Succeeded")
				Expect(cond).NotTo(BeNil())
				Expect(cond.Reason).To(Equal("ExecutionSucceeded"))
				Expect(cond.Status).To(Equal(metav1.ConditionTrue))
			})
		})
	})

	Context("effectiveTimeout", func() {
		reconciler := &RunbookExecutionReconciler{
			DefaultTimeout: 30 * time.Minute,
			MaxTimeout:     4 * time.Hour,
		}

		It("should use the default duration if none is specified", func() {
			runbook := &runsmithv1alpha1.Runbook{}

			duration := reconciler.effectiveTimeout(&runbook.Spec)
			Expect(duration).To(Equal(30 * time.Minute))

		})

		It("should use the runbooks duration if shorter then max", func() {
			runbook := &runsmithv1alpha1.Runbook{
				Spec: runsmithv1alpha1.RunbookSpec{
					Timeout: &metav1.Duration{Duration: 5 * time.Minute},
				},
			}

			duration := reconciler.effectiveTimeout(&runbook.Spec)
			Expect(duration).To(Equal(5 * time.Minute))
		})

		It("should clamp the timeout if above the maximum", func() {
			runbook := &runsmithv1alpha1.Runbook{
				Spec: runsmithv1alpha1.RunbookSpec{
					Timeout: &metav1.Duration{Duration: 5 * time.Hour},
				},
			}

			duration := reconciler.effectiveTimeout(&runbook.Spec)
			Expect(duration).To(Equal(4 * time.Hour))
		})

	})
})

var _ = Describe("cleanupByAge", func() {
	ctx := context.Background()

	DescribeTable("cleanup executions by age", func(ttl time.Duration, ages map[string]*time.Duration, expected []string) {
		objs := make([]client.Object, 0, len(ages))
		for name, age := range ages {
			executionBuilder := *builders.NewRunbookExecutionBuilder().
				WithName(name)

			if age != nil {
				executionBuilder.WithCompletionTime(*age)
			}

			objs = append(objs, executionBuilder.Build())
		}

		reconciler := newFakeRunbookExecutionReconciler(withObjects(objs...))
		reconciler.ExecutionHistoryTTL = ttl
		reconciler.cleanupByAge(ctx)

		var remaining runsmithv1alpha1.RunbookExecutionList
		Expect(reconciler.Client.List(ctx, &remaining)).To(Succeed())

		names := make([]string, 0, len(remaining.Items))
		for _, execution := range remaining.Items {
			names = append(names, execution.Name)
		}

		Expect(names).To(ConsistOf(expected))
	},
		Entry("no execution", time.Hour, nil, []string{}),
		Entry("should not touch running jobs", time.Hour,
			map[string]*time.Duration{"Running": nil, "ThirtyMinutesAgo": new(-30 * time.Minute)},
			[]string{"Running", "ThirtyMinutesAgo"}),
		Entry("should cleanup no executions when none are older than the TTL", time.Hour,
			map[string]*time.Duration{"TenMinutesAgo": new(-10 * time.Minute), "ThirtyMinutesAgo": new(-30 * time.Minute)},
			[]string{"ThirtyMinutesAgo", "TenMinutesAgo"}),
		Entry("should cleanup executions older than the TTL", time.Hour,
			map[string]*time.Duration{"TenMinutesAgo": new(-10 * time.Minute), "SeventyMinutesAgo": new(-70 * time.Minute), "TwoHoursAgo": new(-2 * time.Hour)},
			[]string{"TenMinutesAgo"}),
		Entry("should cleanup no executions if the TTL is 0", time.Duration(0),
			map[string]*time.Duration{"TenMinutesAgo": new(-10 * time.Minute), "SeventyMinutesAgo": new(-70 * time.Minute), "TwoHoursAgo": new(-2 * time.Hour)},
			[]string{"TenMinutesAgo", "SeventyMinutesAgo", "TwoHoursAgo"}),
	)
})

var _ = Describe("cleanupByCount", func() {
	ctx := context.Background()

	DescribeTable("cleanup executions by count", func(count int, ages map[string]*time.Duration, expected []string) {
		objs := make([]client.Object, 0, len(ages))
		const namespace = "default"
		const runbook = "testrunbook"
		for name, age := range ages {
			executionBuilder := *builders.NewRunbookExecutionBuilder().
				WithName(name).
				WithNamespace(namespace).
				WithRunbook(runbook)

			if age != nil {
				executionBuilder.WithCompletionTime(*age)
			}

			objs = append(objs, executionBuilder.Build())
		}

		reconciler := newFakeRunbookExecutionReconciler(withObjects(objs...))
		reconciler.ExecutionHistoryCount = count
		Expect(reconciler.cleanupByCount(ctx, namespace, runbook)).To(Succeed())

		var remaining runsmithv1alpha1.RunbookExecutionList
		Expect(reconciler.Client.List(ctx, &remaining)).To(Succeed())

		names := make([]string, 0, len(remaining.Items))
		for _, execution := range remaining.Items {
			names = append(names, execution.Name)
		}

		Expect(names).To(ConsistOf(expected))
	},
		Entry("no execution", 2, nil, []string{}),
		Entry("should not count running executions", 2,
			map[string]*time.Duration{"Running": nil, "SeventyMinutesAgo": new(-70 * time.Minute), "TwoHoursAgo": new(-2 * time.Hour)},
			[]string{"Running", "SeventyMinutesAgo", "TwoHoursAgo"}),
		Entry("should cleanup no executions when there are below the count", 3,
			map[string]*time.Duration{"TenMinutesAgo": new(-10 * time.Minute), "ThirtyMinutesAgo": new(-30 * time.Minute)},
			[]string{"ThirtyMinutesAgo", "TenMinutesAgo"}),
		Entry("should cleanup executions more than the count", 2,
			map[string]*time.Duration{"TenMinutesAgo": new(-10 * time.Minute), "SeventyMinutesAgo": new(-70 * time.Minute), "TwoHoursAgo": new(-2 * time.Hour)},
			[]string{"TenMinutesAgo", "SeventyMinutesAgo"}),
		Entry("should cleanup no executions if the count is 0", 0,
			map[string]*time.Duration{"TenMinutesAgo": new(-10 * time.Minute), "SeventyMinutesAgo": new(-70 * time.Minute), "TwoHoursAgo": new(-2 * time.Hour)},
			[]string{"TenMinutesAgo", "SeventyMinutesAgo", "TwoHoursAgo"}),
	)

	It("should not mix executions from runbooks", func() {
		objs := make([]client.Object, 0, 3)
		const namespace = "default"
		const runbook = "testrunbook"
		objs = append(objs, builders.NewRunbookExecutionBuilder().WithName("thirtyminutesago").WithRunbook("testrunbook").WithCompletionTime(-30*time.Minute).Build())
		objs = append(objs, builders.NewRunbookExecutionBuilder().WithName("seventyminutesago").WithRunbook("testrunbook").WithCompletionTime(-70*time.Minute).Build())
		objs = append(objs, builders.NewRunbookExecutionBuilder().WithName("ninetyminutesago").WithRunbook("different").WithCompletionTime(-90*time.Minute).Build())

		reconciler := newFakeRunbookExecutionReconciler(withObjects(objs...))
		reconciler.ExecutionHistoryCount = 1
		Expect(reconciler.cleanupByCount(ctx, namespace, runbook)).To(Succeed())

		var remaining runsmithv1alpha1.RunbookExecutionList
		Expect(reconciler.Client.List(ctx, &remaining)).To(Succeed())

		names := make([]string, 0, len(remaining.Items))
		for _, execution := range remaining.Items {
			names = append(names, execution.Name)
		}

		Expect(names).To(ConsistOf("thirtyminutesago", "ninetyminutesago"))
	})
})
