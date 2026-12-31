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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"

	admissionv1 "k8s.io/api/admission/v1"
	authenticationv1 "k8s.io/api/authentication/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("RunbookExecution Webhook", func() {
	username := "test-user"
	var (
		obj       *runsmithv1alpha1.RunbookExecution
		oldObj    *runsmithv1alpha1.RunbookExecution
		validator RunbookExecutionValidator
		defaulter RunbookExecutionDefaulter
		scheme    *runtime.Scheme
		reqCtx    context.Context
	)

	runbookNamespace := "runbooks"

	ctxWithuser := func(user authenticationv1.UserInfo) context.Context {
		return admission.NewContextWithRequest(context.Background(), admission.Request{
			AdmissionRequest: admissionv1.AdmissionRequest{
				Operation: admissionv1.Create,
				UserInfo:  user,
				Namespace: runbookNamespace,
			},
		})
	}

	BeforeEach(func() {
		obj = &runsmithv1alpha1.RunbookExecution{}
		oldObj = &runsmithv1alpha1.RunbookExecution{}
		validator = RunbookExecutionValidator{}
		Expect(validator).NotTo(BeNil(), "Expected validator to be initialized")
		defaulter = RunbookExecutionDefaulter{}
		Expect(defaulter).NotTo(BeNil(), "Expected defaulter to be initialized")
		Expect(oldObj).NotTo(BeNil(), "Expected oldObj to be initialized")
		Expect(obj).NotTo(BeNil(), "Expected obj to be initialized")

		scheme = runtime.NewScheme()
		Expect(runsmithv1alpha1.AddToScheme(scheme)).To(Succeed())

		reqCtx = ctxWithuser(authenticationv1.UserInfo{Username: username})
	})

	AfterEach(func() {
		// TODO (user): Add any teardown logic common to all tests
	})

	Context("When creating RunbookExecution under Defaulting Webhook", func() {
		It("applies the username if present", func() {
			defaulter := RunbookExecutionDefaulter{}
			Expect(defaulter.Default(reqCtx, obj)).To(Succeed())
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Username).To(Equal(username))
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Groups).To(BeEmpty())
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.UID).To(BeEmpty())

		})

		It("applies the username and groups if present", func() {
			ctx := ctxWithuser(authenticationv1.UserInfo{
				Username: username,
				Groups:   []string{"engineer"},
			})
			defaulter := RunbookExecutionDefaulter{}
			Expect(defaulter.Default(ctx, obj)).To(Succeed())
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Username).To(Equal(username))
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Groups).To(ConsistOf(
				"engineer",
			))
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.UID).To(BeEmpty())
		})

		It("applies the username and UID if present", func() {
			uid := "abc123"
			ctx := ctxWithuser(authenticationv1.UserInfo{
				Username: username,
				UID:      uid,
			})
			defaulter := RunbookExecutionDefaulter{}
			Expect(defaulter.Default(ctx, obj)).To(Succeed())
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Username).To(Equal(username))
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Groups).To(BeEmpty())
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.UID).To(Equal(uid))
		})

		It("applies the username, groups, and UID if present", func() {
			uid := "abc123"
			ctx := ctxWithuser(authenticationv1.UserInfo{
				Username: username,
				Groups:   []string{"prod", "engineer"},
				UID:      uid,
			})
			defaulter := RunbookExecutionDefaulter{}
			Expect(defaulter.Default(ctx, obj)).To(Succeed())
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Username).To(Equal(username))
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Groups).To(ConsistOf(
				"prod",
				"engineer",
			))
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.UID).To(Equal(uid))
		})

		It("overwrites values present on the object", func() {
			obj.Spec.RunsmithExecutionContext = &runsmithv1alpha1.RunsmithExecutionContext{
				CreatedBy: runsmithv1alpha1.Requester{
					UID:      "olduid",
					Username: "wronguser",
				},
			}
			uid := "abc123"
			ctx := ctxWithuser(authenticationv1.UserInfo{
				Groups: []string{"prod", "engineer"},
				UID:    uid,
			})
			defaulter := RunbookExecutionDefaulter{}
			Expect(defaulter.Default(ctx, obj)).To(Succeed())
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Username).To(BeEmpty())
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.Groups).To(ConsistOf(
				"prod",
				"engineer",
			))
			Expect(obj.Spec.RunsmithExecutionContext.CreatedBy.UID).To(Equal(uid))
		})
	})

	Context("When creating or updating RunbookExecution under Validating Webhook", func() {
		newValidator := func(objs ...client.Object) RunbookExecutionValidator {
			return RunbookExecutionValidator{
				reader: fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build(),
			}
		}

		var runbook *runsmithv1alpha1.Runbook

		runbookName := "rb-test"
		runbookNamespace := "runbooks"

		BeforeEach(func() {
			runbook = &runsmithv1alpha1.Runbook{
				ObjectMeta: metav1.ObjectMeta{
					Name:      runbookName,
					Namespace: runbookNamespace,
				},
				Spec: runsmithv1alpha1.RunbookSpec{},
			}
		})

		It("admits when the runbook exists", func() {
			runbookExecution := &runsmithv1alpha1.RunbookExecution{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "execution",
					Namespace: runbookNamespace,
				},

				Spec: runsmithv1alpha1.RunbookExecutionSpec{
					RunbookName: runbookName,
				},
			}

			validator := newValidator(runbook)

			warnings, err := validator.ValidateCreate(reqCtx, runbookExecution)

			Expect(warnings).To(BeNil())
			Expect(err).ToNot(HaveOccurred())
		})

		It("doesn't admit when the runbook is missing", func() {
			runbookExecution := &runsmithv1alpha1.RunbookExecution{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "execution",
					Namespace: runbookNamespace,
				},

				Spec: runsmithv1alpha1.RunbookExecutionSpec{
					RunbookName: "nonexistent-runbook",
				},
			}

			validator := newValidator(runbook)

			warnings, err := validator.ValidateCreate(reqCtx, runbookExecution)

			Expect(warnings).To(BeNil())

			statusErr, ok := err.(*apierrors.StatusError)
			Expect(ok).To(BeTrue())
			Expect(statusErr.ErrStatus.Details.Causes).To(ConsistOf(
				And(
					HaveField("Type", metav1.CauseTypeFieldValueInvalid),
					HaveField("Field", "spec.runbookName"),
				),
			))
		})

		It("doesn't admit when a required parameter is missing", func() {
			runbook.Spec.Parameters = []runsmithv1alpha1.RunbookParameter{{
				InputMeta: runsmithv1alpha1.InputMeta{
					Name:     runsmithv1alpha1.InputName(runbookName),
					Required: true,
				},
				Type: runsmithv1alpha1.ParameterType("string"),
			},
			}

			runbookExecution := &runsmithv1alpha1.RunbookExecution{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "execution",
					Namespace: runbookNamespace,
				},

				Spec: runsmithv1alpha1.RunbookExecutionSpec{
					RunbookName: runbookName,
				},
			}

			validator := newValidator(runbook)

			warnings, err := validator.ValidateCreate(reqCtx, runbookExecution)

			Expect(warnings).To(BeNil())

			statusErr, ok := err.(*apierrors.StatusError)
			Expect(ok).To(BeTrue())
			Expect(statusErr.ErrStatus.Details.Causes).To(ConsistOf(
				And(
					HaveField("Type", metav1.CauseTypeFieldValueRequired),
					HaveField("Field", "spec.parameters"),
				),
			))
		})

		It("doesn't admit when a required secret is missing", func() {
			runbook.Spec.Secrets = []runsmithv1alpha1.RunbookSecret{{
				InputMeta: runsmithv1alpha1.InputMeta{
					Name:     runsmithv1alpha1.InputName(runbookName),
					Required: true,
				},
			},
			}

			runbookExecution := &runsmithv1alpha1.RunbookExecution{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "execution",
					Namespace: runbookNamespace,
				},

				Spec: runsmithv1alpha1.RunbookExecutionSpec{
					RunbookName: runbookName,
				},
			}

			validator := newValidator(runbook)

			warnings, err := validator.ValidateCreate(reqCtx, runbookExecution)

			Expect(warnings).To(BeNil())

			statusErr, ok := err.(*apierrors.StatusError)
			Expect(ok).To(BeTrue())
			Expect(statusErr.ErrStatus.Details.Causes).To(ConsistOf(
				And(
					HaveField("Type", metav1.CauseTypeFieldValueRequired),
					HaveField("Field", "spec.secrets"),
				),
			))
		})

	})

})
