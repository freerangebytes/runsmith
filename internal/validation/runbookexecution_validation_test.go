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

package validation

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/util/validation/field"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
)

var _ = Describe("validateExecutionParameters", func() {
	var runbook *runsmithv1alpha1.Runbook
	Context("with required parameters and secrets", func() {
		BeforeEach(func() {
			runbook = &runsmithv1alpha1.Runbook{
				Spec: runsmithv1alpha1.RunbookSpec{
					Parameters: []runsmithv1alpha1.RunbookParameter{
						runbookParameter("required", "int").required().build(),
					},
					Secrets: []runsmithv1alpha1.RunbookSecret{
						runbookSecret("required").required().build(),
					},
				},
			}
		})

		It("should validate when both are provided", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Parameters: []runsmithv1alpha1.RunbookParameterInput{
					{
						Name:  "required",
						Value: "10",
					},
				},
				Secrets: []runsmithv1alpha1.RunbookSecretInput{
					{
						Name: "required",
						Secret: runsmithv1alpha1.SecretKeyRef{
							Name: "some/secret",
							Key:  "key",
						},
					},
				},
			}

			validationResult := ValidateExecution(&runbook.Spec, execution)

			Expect(validationResult).To(BeEmpty())
		})

		It("should fail when a required secret is missing", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Parameters: []runsmithv1alpha1.RunbookParameterInput{
					{
						Name:  "required",
						Value: "10",
					},
				},
			}

			validationResult := ValidateExecution(&runbook.Spec, execution)

			Expect(validationResult).To(ConsistOf(
				HaveField("Type", field.ErrorTypeRequired),
			))
		})

		It("should fail when a required parameter is missing", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Secrets: []runsmithv1alpha1.RunbookSecretInput{
					{
						Name: "required",
						Secret: runsmithv1alpha1.SecretKeyRef{
							Name: "some/secret",
							Key:  "key",
						},
					},
				},
			}

			validationResult := ValidateExecution(&runbook.Spec, execution)

			Expect(validationResult).To(ConsistOf(
				HaveField("Type", field.ErrorTypeRequired),
			))
		})
	})
})

var _ = Describe("validateExecutionParameters", func() {
	var runbook *runsmithv1alpha1.Runbook
	Context("with required parameters", func() {
		BeforeEach(func() {
			runbook = &runsmithv1alpha1.Runbook{
				Spec: runsmithv1alpha1.RunbookSpec{
					Parameters: []runsmithv1alpha1.RunbookParameter{
						runbookParameter("string-input-req", "string").required().withMaxLength(15).build(),
						runbookParameter("int-input-req", "int").required().withMin("5").build(),
						runbookParameter("string-input-req-default", "string").required().withDefault("default-value").withMinLength(8).build(),
						runbookParameter("bool-input-req", "bool").build(),
					},
				},
			}
		})

		It("should validate with only required parameters", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Parameters: []runsmithv1alpha1.RunbookParameterInput{
					{
						Name:  "string-input-req",
						Value: "a string",
					},
					{
						Name:  "int-input-req",
						Value: "8",
					},
				},
			}

			validationResult := validateExecutionParameters(&runbook.Spec, execution)

			Expect(validationResult).To(BeEmpty())
		})

		It("should validate when required parameters with defaults are overwritten", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Parameters: []runsmithv1alpha1.RunbookParameterInput{
					{
						Name:  "string-input-req",
						Value: "a string",
					},
					{
						Name:  "int-input-req",
						Value: "8",
					},
					{
						Name:  "string-input-req-default",
						Value: "this is an override",
					},
				},
			}

			validationResult := validateExecutionParameters(&runbook.Spec, execution)

			Expect(validationResult).To(BeEmpty())
		})

		It("should validate when required parameters and optional parameters are provided", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Parameters: []runsmithv1alpha1.RunbookParameterInput{
					{
						Name:  "string-input-req",
						Value: "a string",
					},
					{
						Name:  "int-input-req",
						Value: "8",
					},
					{
						Name:  "bool-input-req",
						Value: "true",
					},
				},
			}

			validationResult := validateExecutionParameters(&runbook.Spec, execution)

			Expect(validationResult).To(BeEmpty())
		})

		It("should fail when a required parameter is missing", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Parameters: []runsmithv1alpha1.RunbookParameterInput{
					{
						Name:  "string-input-req",
						Value: "a string",
					},
				},
			}

			validationResult := validateExecutionParameters(&runbook.Spec, execution)

			Expect(validationResult).To(ConsistOf(
				HaveField("Type", field.ErrorTypeRequired),
			))
		})
	})

	Context("with extra parameters", func() {
		BeforeEach(func() {
			runbook = &runsmithv1alpha1.Runbook{
				Spec: runsmithv1alpha1.RunbookSpec{
					Parameters: []runsmithv1alpha1.RunbookParameter{
						runbookParameter("string-input-req-default", "string").required().withDefault("default-value").withMinLength(8).build(),
						runbookParameter("bool-input-req", "bool").build(),
					},
				},
			}
		})

		It("should fail saying there is an unrecognized parameter", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Parameters: []runsmithv1alpha1.RunbookParameterInput{
					{
						Name:  "string-input-req",
						Value: "a string",
					},
				},
			}

			validationResult := validateExecutionParameters(&runbook.Spec, execution)

			Expect(validationResult).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})
	})
})

var _ = Describe("validateExecutionSecrets", func() {
	var runbook *runsmithv1alpha1.Runbook
	Context("with required secrets", func() {
		BeforeEach(func() {
			runbook = &runsmithv1alpha1.Runbook{
				Spec: runsmithv1alpha1.RunbookSpec{
					Secrets: []runsmithv1alpha1.RunbookSecret{
						runbookSecret("secret-required").required().build(),
						runbookSecret("secret-required-with-default").required().withDefault("default", "default").build(),
						runbookSecret("not-required").build(),
					},
				},
			}
		})

		It("should validate with only required secrets", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Secrets: []runsmithv1alpha1.RunbookSecretInput{
					{
						Name: "secret-required",
						Secret: runsmithv1alpha1.SecretKeyRef{
							Name: "test/secret",
							Key:  "secret-key",
						},
					},
				},
			}

			validationResult := validateExecutionSecrets(&runbook.Spec, execution)

			Expect(validationResult).To(BeEmpty())
		})

		It("should validate when required secrets with defaults are overwritten", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Secrets: []runsmithv1alpha1.RunbookSecretInput{
					{
						Name: "secret-required",
						Secret: runsmithv1alpha1.SecretKeyRef{
							Name: "test/secret",
							Key:  "secret-key",
						},
					},
					{
						Name: "secret-required-with-default",
						Secret: runsmithv1alpha1.SecretKeyRef{
							Name: "test/secret",
							Key:  "secret-key",
						},
					},
				},
			}

			validationResult := validateExecutionSecrets(&runbook.Spec, execution)

			Expect(validationResult).To(BeEmpty())
		})

		It("should validate when required secrets and optional parameters are provided", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Secrets: []runsmithv1alpha1.RunbookSecretInput{
					{
						Name: "secret-required",
						Secret: runsmithv1alpha1.SecretKeyRef{
							Name: "test/secret",
							Key:  "secret-key",
						},
					},
					{
						Name: "secret-required-with-default",
						Secret: runsmithv1alpha1.SecretKeyRef{
							Name: "test/secret",
							Key:  "secret-key",
						},
					},
					{
						Name: "not-required",
						Secret: runsmithv1alpha1.SecretKeyRef{
							Name: "test/secret",
							Key:  "secret-key",
						},
					},
				},
			}

			validationResult := validateExecutionSecrets(&runbook.Spec, execution)

			Expect(validationResult).To(BeEmpty())
		})

		It("should fail when a required secret is missing", func() {
			execution := &runsmithv1alpha1.RunbookExecutionSpec{
				Secrets: []runsmithv1alpha1.RunbookSecretInput{
					{
						Name: "not-required",
						Secret: runsmithv1alpha1.SecretKeyRef{
							Name: "test/secret",
							Key:  "secret-key",
						},
					},
				},
			}

			validationResult := validateExecutionSecrets(&runbook.Spec, execution)

			Expect(validationResult).To(ConsistOf(
				HaveField("Type", field.ErrorTypeRequired),
			))
		})

		Context("with extra secret", func() {
			BeforeEach(func() {
				runbook = &runsmithv1alpha1.Runbook{
					Spec: runsmithv1alpha1.RunbookSpec{
						Secrets: []runsmithv1alpha1.RunbookSecret{
							runbookSecret("secret-required").required().build(),
							runbookSecret("not-required").build(),
						},
					},
				}
			})

			It("should fail saying there is an unrecognized secret", func() {
				execution := &runsmithv1alpha1.RunbookExecutionSpec{
					Secrets: []runsmithv1alpha1.RunbookSecretInput{
						{
							Name: "unknown-secret",
							Secret: runsmithv1alpha1.SecretKeyRef{
								Name: "test/secret",
								Key:  "secret-key",
							},
						},
					},
				}

				validationResult := validateExecutionSecrets(&runbook.Spec, execution)

				Expect(validationResult).To(ConsistOf(
					HaveField("Type", field.ErrorTypeRequired),
					HaveField("Type", field.ErrorTypeInvalid),
				))
			})
		})

	})
})
