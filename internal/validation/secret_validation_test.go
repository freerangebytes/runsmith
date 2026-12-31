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
	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

var _ = Describe("validateSecretValue", func() {
	var secretDecl *runsmithv1alpha1.RunbookSecret

	DescribeTable("if only allowedValues is set in the runbook", func(secretName string, valid bool) {
		secretDecl = &runsmithv1alpha1.RunbookSecret{
			InputMeta: runsmithv1alpha1.InputMeta{
				Name: runsmithv1alpha1.InputName("sample-secret"),
			},
			Allowed: []runsmithv1alpha1.ResourceName{
				runsmithv1alpha1.ResourceName("test-example-1"),
				runsmithv1alpha1.ResourceName("test-example-2"),
				runsmithv1alpha1.ResourceName("test-example-3"),
			},
		}

		secret := &runsmithv1alpha1.SecretKeyRef{
			Name: runsmithv1alpha1.ResourceName(secretName),
			Key:  "",
		}
		errs := validateSecretValue(secretDecl, *secret, nil)

		if valid {
			Expect(errs).To(BeEmpty())
		} else {
			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		}
	},
		Entry("should be valid when first in the allowed list", "test-example-1", true),
		Entry("should be valid when second in the allowed list", "test-example-2", true),
		Entry("should be valid when third in the allowed list", "test-example-3", true),
		Entry("should be invalid when not in allowed list", "missing", false))

	DescribeTable("if a pattern is set", func(secretName string, valid bool) {
		secretDecl = &runsmithv1alpha1.RunbookSecret{
			InputMeta: runsmithv1alpha1.InputMeta{
				Name: runsmithv1alpha1.InputName("sample-secret"),
			},
			AllowedPattern: new("test/.*"),
		}

		secret := &runsmithv1alpha1.SecretKeyRef{
			Name: runsmithv1alpha1.ResourceName(secretName),
			Key:  "",
		}
		errs := validateSecretValue(secretDecl, *secret, nil)

		if valid {
			Expect(errs).To(BeEmpty())
		} else {
			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		}
	},
		Entry("should be valid if it matches the pattern", "test/example/1", true),
		Entry("should be invalid if the match is in the middle of the string", "prefix/test/example/2", false),
		Entry("should be invalid when the it doesn't match the pattern", "something/different", false))

	DescribeTable("if allowed secrets and a pattern is set", func(secretName string, valid bool) {
		secretDecl = &runsmithv1alpha1.RunbookSecret{
			InputMeta: runsmithv1alpha1.InputMeta{
				Name: runsmithv1alpha1.InputName("sample-secret"),
			},
			AllowedPattern: new("test/.*"),
			Allowed: []runsmithv1alpha1.ResourceName{
				runsmithv1alpha1.ResourceName("test/example/1"),
				runsmithv1alpha1.ResourceName("test-example-2"),
			},
		}

		secret := &runsmithv1alpha1.SecretKeyRef{
			Name: runsmithv1alpha1.ResourceName(secretName),
			Key:  "",
		}
		errs := validateSecretValue(secretDecl, *secret, nil)

		if valid {
			Expect(errs).To(BeEmpty())
		} else {
			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		}
	},
		Entry("should be valid if it matches the pattern and is allowed", "test/example/1", true),
		Entry("should be invalid if allowed but doesn't match the pattern", "test-example-2", false),
		Entry("should be invalid when it matches the pattern btu isn't allowed", "test/example/2", false))

	Context("if an invalid allowedPattern is set", func() {
		It("should fail to validate", func() {
			secretDecl = &runsmithv1alpha1.RunbookSecret{
				InputMeta: runsmithv1alpha1.InputMeta{
					Name: runsmithv1alpha1.InputName("sample-secret"),
				},
				AllowedPattern: new("[()"),
			}

			secret := &runsmithv1alpha1.SecretKeyRef{
				Name: runsmithv1alpha1.ResourceName("test"),
				Key:  "",
			}
			errs := validateSecretValue(secretDecl, *secret, nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInternal),
			))
		})
	})
})
