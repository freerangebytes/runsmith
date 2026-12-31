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
	"fmt"
	"maps"
	"slices"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/manager"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	"github.com/freerangebytes/runsmith/internal/validation"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

const succeededCondition = "Succeeded"

// RunbookExecutionReconciler reconciles a RunbookExecution object
type RunbookExecutionReconciler struct {
	client.Client
	Scheme *runtime.Scheme

	// APIReader reads directly from the API server, bypassing the cache
	APIReader client.Reader

	Recorder events.EventRecorder

	// Timeout settings
	DefaultTimeout time.Duration
	MaxTimeout     time.Duration

	// History settings
	// The length of time to keep old executions
	ExecutionHistoryTTL time.Duration
	// The number of previous executions of a runbook to keep
	ExecutionHistoryCount int
	// The number of days to keep jobs after they have finished executing
	JobTTL time.Duration

	// The frequency that cleanup should be evaluated for TTL based cleanup
	CleanupInterval time.Duration
}

// +kubebuilder:rbac:groups=runsmith.freerangebytes.com,resources=runbooks,verbs=get
// +kubebuilder:rbac:groups=runsmith.freerangebytes.com,resources=runbookexecutions,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=runsmith.freerangebytes.com,resources=runbookexecutions/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=runsmith.freerangebytes.com,resources=runbookexecutions/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=pods,verbs=list
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// generateJobName determines the name of the job for a RunbookExecution
func generateJobName(execution *runsmithv1alpha1.RunbookExecution) string {
	return fmt.Sprintf("runsmith-%s", execution.UID)
}

type JobStatus string

const (
	JobRunning   JobStatus = "Running"
	JobFailed    JobStatus = "Failed"
	JobSucceeded JobStatus = "Succeeded"
)

func jobStatus(job *batchv1.Job) (JobStatus, *batchv1.JobCondition) {
	for i := range job.Status.Conditions {
		c := &job.Status.Conditions[i]
		if c.Status != corev1.ConditionTrue {
			continue
		}
		if c.Type == batchv1.JobFailed {
			return JobFailed, c
		}
		if c.Type == batchv1.JobComplete {
			return JobSucceeded, c
		}
	}

	return JobRunning, nil
}

// latestPod takes a list of pods and returns the latest pod that matches the specified phase.
func latestPod(pods []corev1.Pod, phase corev1.PodPhase) *corev1.Pod {
	var latest *corev1.Pod

	for i := range pods {
		pod := &pods[i]

		if pod.Status.Phase != phase {
			continue
		}

		if latest == nil || pod.CreationTimestamp.After(latest.CreationTimestamp.Time) {
			latest = pod
		}
	}

	return latest
}

// failExecution records a permanent failure on the RunbookExecution.
func (r *RunbookExecutionReconciler) failExecution(ctx context.Context, execution *runsmithv1alpha1.RunbookExecution, reason, message string) error {
	now := metav1.Now()
	meta.SetStatusCondition(&execution.Status.Conditions, metav1.Condition{
		Type:               succeededCondition,
		Status:             metav1.ConditionFalse,
		Reason:             reason,
		Message:            message,
		ObservedGeneration: execution.Generation,
	})
	execution.Status.CompletionTime = &now

	if err := r.Status().Update(ctx, execution); err != nil {
		return err
	}

	r.Recorder.Eventf(execution, nil, corev1.EventTypeWarning, reason, "ExecutionFailed", "%s", message)
	recordExecutionFailure(execution, reason)

	return nil
}

// getExecution gets the RunbookExecution for a given request.
func (r *RunbookExecutionReconciler) getExecution(ctx context.Context, req ctrl.Request) (*runsmithv1alpha1.RunbookExecution, error) {
	var execution runsmithv1alpha1.RunbookExecution
	if err := r.Get(ctx, req.NamespacedName, &execution); err != nil {
		return nil, fmt.Errorf("getting runbook execution %s: %w", req.NamespacedName, err)
	}

	return &execution, nil
}

// snapshotRunbook gets the Runbook for a given RunbookExecution and adds the Spec to the execution's Status.
func (r *RunbookExecutionReconciler) snapshotRunbook(ctx context.Context, execution *runsmithv1alpha1.RunbookExecution) error {
	var runbook runsmithv1alpha1.Runbook
	key := client.ObjectKey{Namespace: execution.Namespace, Name: execution.Spec.RunbookName}
	// Get the runbook bypassing the cache as it is fetched once and a snapshot is stored
	if err := r.APIReader.Get(ctx, key, &runbook); err != nil {
		return fmt.Errorf("getting runbook %s: %w", key, err)
	}

	execution.Status.Runbook = runbook.Spec.DeepCopy()

	return nil
}

// getJob gets the job for a given RunbookExecution.
func (r *RunbookExecutionReconciler) getJob(ctx context.Context, reader client.Reader, execution *runsmithv1alpha1.RunbookExecution) (*batchv1.Job, error) {
	var job batchv1.Job
	key := client.ObjectKey{
		Namespace: execution.Namespace,
		Name:      generateJobName(execution),
	}

	if err := reader.Get(ctx, key, &job); err != nil {
		return nil, err
	}

	return &job, nil
}

// collectJobOutput returns the output for the job as a map of container names to termination output.
func (r *RunbookExecutionReconciler) collectJobOutput(ctx context.Context, job *batchv1.Job, status JobStatus) (map[string]string, error) {
	outputs := make(map[string]string)

	pods := &corev1.PodList{}
	if err := r.APIReader.List(
		ctx,
		pods,
		client.InNamespace(job.Namespace),
		client.MatchingLabels{
			batchv1.ControllerUidLabel: string(job.UID),
		}); err != nil {
		return nil, err
	}

	phase := corev1.PodSucceeded
	if status == JobFailed {
		phase = corev1.PodFailed
	}

	pod := latestPod(pods.Items, phase)

	if pod == nil {
		return nil, fmt.Errorf("no %s Pod found for Job %s", phase, job.Name)
	}

	for _, container := range pod.Status.ContainerStatuses {
		if terminated := container.State.Terminated; terminated != nil {
			if terminated.Message != "" {
				outputs[container.Name] = terminated.Message
			}
		}
	}

	return outputs, nil
}

// updateExecutionFromJob updates an execution based on the status of a job.
func (r *RunbookExecutionReconciler) updateExecutionFromJob(ctx context.Context, execution *runsmithv1alpha1.RunbookExecution, job *batchv1.Job) error {
	status, condition := jobStatus(job)
	if status == JobRunning {
		return nil
	}

	var action string
	reason := condition.Reason
	message := condition.Message
	eventType := corev1.EventTypeNormal

	if status == JobFailed {
		action = "ExecutionFailed"
		eventType = corev1.EventTypeWarning

		if reason == "" {
			reason = "Failed"
		}

		meta.SetStatusCondition(&execution.Status.Conditions, metav1.Condition{
			Type:    "Completed",
			Status:  metav1.ConditionTrue,
			Reason:  "JobFailed",
			Message: condition.Message,
		})

		meta.SetStatusCondition(&execution.Status.Conditions, metav1.Condition{
			Type:    succeededCondition,
			Status:  metav1.ConditionFalse,
			Reason:  reason,
			Message: condition.Message,
		})
	}

	if status == JobSucceeded {
		reason = "JobCompleted"
		action = "ExecutionSucceeded"
		if message == "" {
			message = fmt.Sprintf("Job %s completed successfully", job.Name)
		}

		meta.SetStatusCondition(&execution.Status.Conditions, metav1.Condition{
			Type:    "Completed",
			Status:  metav1.ConditionTrue,
			Reason:  "JobCompleted",
			Message: condition.Message,
		})

		meta.SetStatusCondition(&execution.Status.Conditions, metav1.Condition{
			Type:    succeededCondition,
			Status:  metav1.ConditionTrue,
			Reason:  "ExecutionSucceeded",
			Message: condition.Message,
		})
	}

	outputs, err := r.collectJobOutput(ctx, job, status)

	if err != nil {
		meta.SetStatusCondition(&execution.Status.Conditions, metav1.Condition{
			Type:    "OutputCollected",
			Status:  metav1.ConditionFalse,
			Reason:  "CollectionFailed",
			Message: err.Error(),
		})
	} else {
		meta.SetStatusCondition(&execution.Status.Conditions, metav1.Condition{
			Type:   "OutputCollected",
			Status: metav1.ConditionTrue,
			Reason: "CollectionSucceeded",
		})
	}

	execution.Status.Outputs = outputs
	execution.Status.CompletionTime = &condition.LastTransitionTime

	if err := r.Status().Update(ctx, execution); err != nil {
		return err
	}

	r.Recorder.Eventf(execution, job, eventType, reason, action, "%s", message)

	if status == JobFailed {
		recordExecutionFailure(execution, "JobFailed")
	} else {
		recordExecutionCompletion(execution, "succeeded")
	}

	return nil
}

// buildEnv creates the env variables to inject based on runbook execution. All parameters are prefixed with `RP_` and
// secrets with `RS_`.
func buildEnv(execution *runsmithv1alpha1.RunbookExecution) []corev1.EnvVar {
	defaultParamMap := make(map[string]corev1.EnvVar)

	if execution.Status.Runbook.Parameters != nil {
		for _, param := range execution.Status.Runbook.Parameters {
			if param.Default != nil {
				defaultParamMap[string(param.Name)] = corev1.EnvVar{
					Name:  "RP_" + string(param.Name),
					Value: *param.Default,
				}
			}
		}
	}

	providedParamVars := make([]corev1.EnvVar, len(execution.Spec.Parameters))

	for i, param := range execution.Spec.Parameters {
		delete(defaultParamMap, string(param.Name))
		providedParamVars[i] = corev1.EnvVar{
			Name:  "RP_" + string(param.Name),
			Value: param.Value,
		}
	}

	defaultSecretMap := make(map[string]corev1.EnvVar)
	if execution.Status.Runbook.Secrets != nil {
		for _, sec := range execution.Status.Runbook.Secrets {
			if sec.Default != nil {
				defaultSecretMap[string(sec.Name)] = corev1.EnvVar{
					Name: "RS_" + string(sec.Name),
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{
								Name: string(sec.Default.Name),
							},
							Key: sec.Default.Key,
						},
					},
				}
			}
		}
	}

	providedSecVars := make([]corev1.EnvVar, len(execution.Spec.Secrets))

	for i, secret := range execution.Spec.Secrets {
		delete(defaultSecretMap, string(secret.Name))
		providedSecVars[i] = corev1.EnvVar{
			Name: "RS_" + string(secret.Name),
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{
						Name: string(secret.Secret.Name),
					},
					Key: secret.Secret.Key,
				},
			},
		}
	}

	return slices.Concat(
		slices.Collect(maps.Values(defaultParamMap)),
		slices.Collect(maps.Values(defaultSecretMap)),
		providedParamVars,
		providedSecVars)
}

// buildJob creates the job to execute for the runbook.
func (r *RunbookExecutionReconciler) buildJob(execution *runsmithv1alpha1.RunbookExecution) (*batchv1.Job, error) {
	runbook := execution.Status.Runbook

	// Copies the template
	podTemplate := *runbook.Template.DeepCopy()

	// RestartPolicy defaults to "always", so set to never if not set.
	if podTemplate.Spec.RestartPolicy == "" {
		podTemplate.Spec.RestartPolicy = corev1.RestartPolicyNever
	}

	env := buildEnv(execution)
	for i := range podTemplate.Spec.Containers {
		podTemplate.Spec.Containers[i].Env = append(podTemplate.Spec.Containers[i].Env, env...)
	}

	backoffLimit := int32(0)
	if runbook.Retries != nil {
		backoffLimit = *runbook.Retries
	}
	deadline := int64(r.effectiveTimeout(runbook).Seconds())

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      generateJobName(execution),
			Namespace: execution.Namespace,
			Annotations: map[string]string{
				"runsmith.freerangebytes.com/runbook":   execution.Spec.RunbookName,
				"runsmith.freerangebytes.com/execution": execution.Name,
			},
		},
		Spec: batchv1.JobSpec{
			Template:              podTemplate,
			BackoffLimit:          &backoffLimit,
			ActiveDeadlineSeconds: &deadline,
		},
	}

	if r.JobTTL > 0 {
		ttl := int32(r.JobTTL.Seconds())
		job.Spec.TTLSecondsAfterFinished = &ttl
	}

	if err := ctrl.SetControllerReference(execution, job, r.Scheme); err != nil {
		return nil, err
	}

	return job, nil
}

// handleMissingJob deals with the logic when a job isn't found. It determines if the cache is stale or there is a different issue.
func (r *RunbookExecutionReconciler) handleMissingJob(ctx context.Context, execution *runsmithv1alpha1.RunbookExecution) error {
	_, liveErr := r.getJob(ctx, r.APIReader, execution)
	if liveErr == nil {
		// The job exists and the cache is stale. Return and wait for the job creation event to
		// trigger reconcile.
		return nil
	}
	if !apierrors.IsNotFound(liveErr) {
		// Received an error other than NotFound. Can't confirm if the cache is stale, so retry.
		return liveErr
	}
	return r.failExecution(ctx, execution, "MissingJob", fmt.Sprintf("job %q was expected but not found", generateJobName(execution)))
}

// startExecution starts the job for the execution and updates the execution accordingly.
func (r *RunbookExecutionReconciler) startExecution(ctx context.Context, execution *runsmithv1alpha1.RunbookExecution) error {
	now := metav1.Now()

	// Set the StartTime before creating the job. This guarantees "at most once" execution.
	execution.Status.StartTime = &now
	if err := r.Status().Update(ctx, execution); err != nil {
		return err
	}
	job, err := r.buildJob(execution)

	if err != nil {
		return err
	}

	if err := r.Create(ctx, job); err != nil {
		return err
	}

	r.Recorder.Eventf(
		execution,
		job,
		corev1.EventTypeNormal,
		"JobCreated",
		"ExecutionStarted",
		"Started execution with job %s",
		job.Name)

	return nil
}

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.25.0/pkg/reconcile
func (r *RunbookExecutionReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	_ = logf.FromContext(ctx)

	execution, err := r.getExecution(ctx, req)
	if err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Execution has finished, perform cleanup
	if execution.Status.CompletionTime != nil {
		return ctrl.Result{}, r.cleanupByCount(ctx, execution.Namespace, execution.Spec.RunbookName)
	}

	// Set the runbook status
	if execution.Status.Runbook == nil {
		err := r.snapshotRunbook(ctx, execution)

		if err != nil {
			if apierrors.IsNotFound(err) {
				return ctrl.Result{}, r.failExecution(ctx, execution, "RunbookNotFound", fmt.Sprintf("runbook %q not found", execution.Spec.RunbookName))
			}

			return ctrl.Result{}, err
		}

		if err := r.Status().Update(ctx, execution); err != nil {
			return ctrl.Result{}, err
		}
		// Status update triggers another reconcile, so return now
		return ctrl.Result{}, nil
	}

	// Validate inputs
	if errors := validation.ValidateExecution(execution.Status.Runbook, &execution.Spec); len(errors) > 0 {
		return ctrl.Result{}, r.failExecution(ctx, execution, "InvalidInput", errors.ToAggregate().Error())
	}

	job, err := r.getJob(ctx, r.Client, execution)

	switch {
	case apierrors.IsNotFound(err):
		if execution.Status.StartTime != nil {
			return ctrl.Result{}, r.handleMissingJob(ctx, execution)
		}

		return ctrl.Result{}, r.startExecution(ctx, execution)

	case err != nil:
		// The lookup failed, return to retry
		return ctrl.Result{}, err
	default:
		if err := r.updateExecutionFromJob(ctx, execution, job); err != nil {
			return ctrl.Result{}, err
		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *RunbookExecutionReconciler) SetupWithManager(mgr ctrl.Manager) error {
	// Lets executions be listed by the runbook they reference.
	if err := mgr.GetFieldIndexer().IndexField(context.Background(),
		&runsmithv1alpha1.RunbookExecution{}, "spec.runbookName", runbookNameIndex); err != nil {
		return err
	}

	// Sets up the ticker to cleanup the old RuntimeExecutions
	if err := mgr.Add(manager.RunnableFunc(func(ctx context.Context) error {
		ticker := time.NewTicker(r.CleanupInterval)
		defer ticker.Stop()
		for {
			r.cleanupByAge(ctx)
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
			}
		}
	})); err != nil {
		return err
	}

	if err := metrics.Registry.Register(newActiveExecutionCollector(mgr.GetCache())); err != nil {
		return err
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&runsmithv1alpha1.RunbookExecution{}).
		Owns(&batchv1.Job{}).
		Named("runbookexecution").
		Complete(r)
}

// effectiveTimeout determines the duration that should be used for a RunbookExecution. This is based off of the Timeout
// specified in the Runbook and the DefaultDuration and MaxDuration specified in the controller.
func (r *RunbookExecutionReconciler) effectiveTimeout(rb *runsmithv1alpha1.RunbookSpec) time.Duration {
	t := r.DefaultTimeout

	if rb.Timeout != nil {
		t = rb.Timeout.Duration
	}
	if t > r.MaxTimeout {
		t = r.MaxTimeout
	}

	return t
}

// runbookNameIndex returns the value an execution is indexed under for th "spec.runbookName" field index.
func runbookNameIndex(o client.Object) []string {
	return []string{o.(*runsmithv1alpha1.RunbookExecution).Spec.RunbookName}
}

// cleanupByCount deletes all runbooks over the configured maximum count. RunbookExecutions are deleted starting
// with the oldest execution.
func (r *RunbookExecutionReconciler) cleanupByCount(ctx context.Context, namespace, runbook string) error {
	if r.ExecutionHistoryCount <= 0 {
		return nil
	}
	var list runsmithv1alpha1.RunbookExecutionList
	if err := r.List(ctx, &list,
		client.InNamespace(namespace),
		client.MatchingFields{"spec.runbookName": runbook},
	); err != nil {
		return err
	}

	var finished []runsmithv1alpha1.RunbookExecution
	for _, e := range list.Items {
		if e.Status.CompletionTime != nil {
			finished = append(finished, e)
		}
	}
	slices.SortFunc(finished, func(a, b runsmithv1alpha1.RunbookExecution) int {
		return b.Status.CompletionTime.Compare(a.Status.CompletionTime.Time)
	})

	for i := r.ExecutionHistoryCount; i < len(finished); i++ {
		if err := r.Delete(ctx, &finished[i]); err != nil {
			if client.IgnoreNotFound(err) != nil {
				return err
			}
			continue
		}
		executionsCleanedUpTotal.WithLabelValues("count").Inc()
	}

	return nil
}

// cleanupByAge deletes all RuntimeExecutions that completed longer ago then the TTL.
func (r *RunbookExecutionReconciler) cleanupByAge(ctx context.Context) {
	if r.ExecutionHistoryTTL <= 0 {
		return
	}
	log := logf.FromContext(ctx)

	var all runsmithv1alpha1.RunbookExecutionList
	if err := r.List(ctx, &all); err != nil {
		log.Error(err, "listing executions for cleanup")
		return
	}
	for i := range all.Items {
		curExecution := &all.Items[i]
		if curExecution.Status.CompletionTime == nil || time.Since(curExecution.Status.CompletionTime.Time) <= r.ExecutionHistoryTTL {
			// Hasn't reached TTL yet
			continue
		}
		if err := r.Delete(ctx, curExecution); err != nil {
			if client.IgnoreNotFound(err) != nil {
				log.Error(err, "deleting expired execution", "namespace", curExecution.Namespace, "name", curExecution.Name)
			}
			continue
		}
		executionsCleanedUpTotal.WithLabelValues("age").Inc()
	}
}
