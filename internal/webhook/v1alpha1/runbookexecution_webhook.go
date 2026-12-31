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
	"context"

	admissionv1 "k8s.io/api/admission/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation/field"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	"github.com/freerangebytes/runsmith/internal/validation"
)

// nolint:unused
// log is for logging in this package.
var runbookexecutionlog = logf.Log.WithName("runbookexecution-resource")

// SetupRunbookExecutionWebhookWithManager registers the webhook for RunbookExecution in the manager.
func SetupRunbookExecutionWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr, &runsmithv1alpha1.RunbookExecution{}).
		WithValidator(&RunbookExecutionValidator{
			reader: mgr.GetAPIReader(),
		}).
		WithDefaulter(&RunbookExecutionDefaulter{}).
		Complete()
}

// +kubebuilder:webhook:path=/mutate-runsmith-freerangebytes-com-v1alpha1-runbookexecution,mutating=true,failurePolicy=fail,sideEffects=None,groups=runsmith.freerangebytes.com,resources=runbookexecutions,verbs=create;update,versions=v1alpha1,name=mrunbookexecution-v1alpha1.kb.io,admissionReviewVersions=v1

// RunbookExecutionDefaulter struct is responsible for setting default values on the custom resource of the
// Kind RunbookExecution when those are created or updated.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as it is used only for temporary operations and does not need to be deeply copied.
type RunbookExecutionDefaulter struct {
	// TODO(user): Add more fields as needed for defaulting
}

// Default implements admission.Defaulter so a webhook will be registered for the Kind RunbookExecution.
func (d *RunbookExecutionDefaulter) Default(ctx context.Context, obj *runsmithv1alpha1.RunbookExecution) error {
	runbookexecutionlog.Info("Defaulting for RunbookExecution", "name", obj.GetName())
	req, err := admission.RequestFromContext(ctx)
	if err != nil {
		return err
	}

	// Only stamp on create. Spec is immutable after creation (enforced by CEL rule).
	if req.Operation != admissionv1.Create {
		return nil
	}

	obj.Spec.RunsmithExecutionContext = &runsmithv1alpha1.RunsmithExecutionContext{
		CreatedBy: runsmithv1alpha1.Requester{
			Username: req.UserInfo.Username,
			UID:      req.UserInfo.UID,
			Groups:   req.UserInfo.Groups,
		},
	}

	return nil
}

// +kubebuilder:webhook:path=/validate-runsmith-freerangebytes-com-v1alpha1-runbookexecution,mutating=false,failurePolicy=fail,sideEffects=None,groups=runsmith.freerangebytes.com,resources=runbookexecutions,verbs=create,versions=v1alpha1,name=vrunbookexecution-v1alpha1.kb.io,admissionReviewVersions=v1

// RunbookExecutionValidator struct is responsible for validating the RunbookExecution resource
// when it is created, updated, or deleted.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as this struct is used only for temporary operations and does not need to be deeply copied.
type RunbookExecutionValidator struct {
	reader client.Reader
}

// ValidateCreate implements admission.Validator so a webhook will be registered for the type RunbookExecution.
func (v *RunbookExecutionValidator) ValidateCreate(ctx context.Context, obj *runsmithv1alpha1.RunbookExecution) (admission.Warnings, error) {
	runbookexecutionlog.Info("Validation for RunbookExecution upon creation", "name", obj.GetName())
	req, err := admission.RequestFromContext(ctx)
	gk := runsmithv1alpha1.GroupVersion.WithKind("RunbookExecution").GroupKind()

	if err != nil {
		runbookexecutionlog.Error(err, "Failed to get request from context")
		return nil, err
	}

	var runbook runsmithv1alpha1.Runbook
	key := client.ObjectKey{Namespace: req.Namespace, Name: obj.Spec.RunbookName}
	if err := v.reader.Get(ctx, key, &runbook); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, apierrors.NewInvalid(gk, obj.Name, field.ErrorList{field.Invalid(field.NewPath("spec", "runbookName"),
				obj.Spec.RunbookName, "no runbook with this name in the namespace")})
		}
		runbookexecutionlog.Error(err, "Error when getting runbook to validate execution")
		return nil, err
	}

	errs := validation.ValidateExecution(&runbook.Spec, &obj.Spec)

	if len(errs) > 0 {
		return nil, apierrors.NewInvalid(gk, obj.Name, errs)
	}

	return nil, nil
}

// ValidateUpdate implements admission.Validator so a webhook will be registered for the type RunbookExecution.
func (v *RunbookExecutionValidator) ValidateUpdate(_ context.Context, oldObj, newObj *runsmithv1alpha1.RunbookExecution) (admission.Warnings, error) {
	runbookexecutionlog.Info("Validation for RunbookExecution upon update", "name", newObj.GetName())

	// No update valiation as updates are prevented with a CEL rule. Intentionally left empty.

	return nil, nil
}

// ValidateDelete implements admission.Validator so a webhook will be registered for the type RunbookExecution.
func (v *RunbookExecutionValidator) ValidateDelete(_ context.Context, obj *runsmithv1alpha1.RunbookExecution) (admission.Warnings, error) {
	runbookexecutionlog.Info("Validation for RunbookExecution upon deletion", "name", obj.GetName())

	// No deletion validation so intentionally left empty.

	return nil, nil
}
