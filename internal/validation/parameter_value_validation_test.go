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

var _ = Describe("checkMax", func() {
	var paramDecl *runsmithv1alpha1.RunbookParameter

	Context("when the max is valid", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Max: new("15"),
			}
		})

		It("fails validation when the number is above the max", func() {
			value := "16"
			floatVal := 16

			errs := checkMax(float64(floatVal), value, paramDecl, nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})

		It("succeeds validation when the number is equal to the max", func() {
			value := "15"
			floatVal := 15

			errs := checkMax(float64(floatVal), value, paramDecl, nil)

			Expect(errs).To(BeEmpty())
		})

		It("succeeds validation when the number is less than the max", func() {
			value := "14"
			floatVal := 14

			errs := checkMax(float64(floatVal), value, paramDecl, nil)

			Expect(errs).To(BeEmpty())
		})
	})

	Context("when the max is invalid", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Max: new("Not a number"),
			}
		})

		It("fails validation", func() {
			value := "16"
			floatVal := 16

			errs := checkMax(float64(floatVal), value, paramDecl, nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInternal),
			))
		})
	})
})

var _ = Describe("checkMin", func() {
	var paramDecl *runsmithv1alpha1.RunbookParameter

	Context("when the min is valid", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Min: new("15"),
			}
		})

		It("fails validation when the number is below the min", func() {
			value := "14"
			floatVal := 14

			errs := checkMin(float64(floatVal), value, paramDecl, nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})

		It("succeeds validation when the number is equal to the min", func() {
			value := "15"
			floatVal := 15

			errs := checkMin(float64(floatVal), value, paramDecl, nil)

			Expect(errs).To(BeEmpty())
		})

		It("succeeds validation when the number is greater than the min", func() {
			value := "16"
			floatVal := 16

			errs := checkMin(float64(floatVal), value, paramDecl, nil)

			Expect(errs).To(BeEmpty())
		})
	})

	Context("when the min is invalid", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Min: new("Not a number"),
			}
		})

		It("fails validation", func() {
			value := "16"
			floatVal := 16

			errs := checkMin(float64(floatVal), value, paramDecl, nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInternal),
			))
		})
	})
})

var _ = Describe("validateBoolParameterValue", func() {
	var paramDecl *runsmithv1alpha1.RunbookParameter

	BeforeEach(func() {
		paramDecl = &runsmithv1alpha1.RunbookParameter{
			Type: "bool",
		}
	})

	DescribeTable("valid boolean strings", func(value string) {
		Expect(validateBoolParameterValue(paramDecl, value, nil)).To(BeEmpty())
	},
		Entry("lowercase true", "true"),
		Entry("title case True", "True"),
		Entry("uppercase TRUE", "TRUE"),
		Entry("1", "1"),
		Entry("lowercase false", "false"),
		Entry("title case False", "False"),
		Entry("uppercase FALSE", "FALSE"),
		Entry("0", "0"),
	)

	DescribeTable("invalid boolean strings", func(value string) {
		Expect(validateBoolParameterValue(paramDecl, value, nil)).To(ConsistOf(
			HaveField("Type", field.ErrorTypeInvalid),
		))
	},
		Entry("A random word", "pizza"),
		Entry("Numbers", "5432"),
	)
})

var _ = Describe("validateFloatParameterValue", func() {
	var paramDecl *runsmithv1alpha1.RunbookParameter

	Context("with min and max set", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Min: new("7.6"),
				Max: new("15.32"),
			}
		})

		It("should reject a value below the min", func() {
			errs := validateFloatParameterValue(paramDecl, "7.5", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})

		It("should reject a value above the max", func() {
			errs := validateFloatParameterValue(paramDecl, "15.33", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})

		It("should not reject a value in the range", func() {
			errs := validateFloatParameterValue(paramDecl, "10", nil)

			Expect(errs).To(BeEmpty())
		})
	})

	Context("with invalid min and max", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Min: new("min"),
				Max: new("max"),
			}
		})

		It("should give errors for both", func() {
			errs := validateFloatParameterValue(paramDecl, "10", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInternal),
				HaveField("Type", field.ErrorTypeInternal),
			))
		})
	})

	Context("with NaN", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Min: new("min"),
				Max: new("max"),
			}
		})

		It("should give an error", func() {
			errs := validateFloatParameterValue(paramDecl, "NaN", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})
	})
})

var _ = Describe("validateIntParameterValue", func() {
	var paramDecl *runsmithv1alpha1.RunbookParameter

	Context("with min and max set", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Min: new("7"),
				Max: new("15"),
			}
		})

		It("should reject a value below the min", func() {
			errs := validateIntParameterValue(paramDecl, "6", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})

		It("should reject a value above the max", func() {
			errs := validateIntParameterValue(paramDecl, "16", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})

		It("should not reject a value in the range", func() {
			errs := validateIntParameterValue(paramDecl, "10", nil)

			Expect(errs).To(BeEmpty())
		})
	})

	Context("with invalid min and max", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Min: new("min"),
				Max: new("max"),
			}
		})

		It("should give errors for both", func() {
			errs := validateIntParameterValue(paramDecl, "10", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInternal),
				HaveField("Type", field.ErrorTypeInternal),
			))
		})
	})
})

var _ = Describe("validateStringParameterValue", func() {
	var paramDecl *runsmithv1alpha1.RunbookParameter

	Context("with minLength and maxLength set", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				MinLength: new(6),
				MaxLength: new(15),
			}
		})

		It("should reject a value that is too short", func() {
			errs := validateStringParameterValue(paramDecl, "short", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})

		It("should reject a value that is too long", func() {
			errs := validateStringParameterValue(paramDecl, "this-is-too-long", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})

		It("should not reject a value in the range", func() {
			errs := validateStringParameterValue(paramDecl, "just-right", nil)

			Expect(errs).To(BeEmpty())
		})
	})

	Context("with regex set", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Regex: new("[A-Z]([a-zA-Z-]*[a-zA-Z]+)*"),
			}
		})

		It("should reject a value that doesn't match the regex", func() {
			errs := validateStringParameterValue(paramDecl, "This-is-a-test-", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		})

		It("should not reject a value that matches the regex", func() {
			errs := validateStringParameterValue(paramDecl, "A-Valid-Value", nil)

			Expect(errs).To(BeEmpty())
		})
	})

	Context("with an invalid regex", func() {
		BeforeEach(func() {
			paramDecl = &runsmithv1alpha1.RunbookParameter{
				Regex: new("a(b"),
			}
		})

		It("should return an error", func() {
			errs := validateStringParameterValue(paramDecl, "", nil)

			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInternal),
			))
		})
	})
})

var _ = Describe("validateParameterValue", func() {
	DescribeTable("values are properly validated based on type", func(paramType runsmithv1alpha1.ParameterType, value string, expectedErrors bool) {
		param := &runsmithv1alpha1.RunbookParameter{Type: paramType}
		errs := validateParameterValue(param, value, nil)

		if expectedErrors {
			Expect(errs).To(ConsistOf(
				HaveField("Type", field.ErrorTypeInvalid),
			))
		} else {
			Expect(errs).To(BeEmpty())
		}
	},
		Entry("int rejects non-numeric value", runsmithv1alpha1.ParameterType("int"), "abc", true),
		Entry("int rejects a decimal", runsmithv1alpha1.ParameterType("int"), "1.5", true),
		Entry("string accepts a valid value", runsmithv1alpha1.ParameterType("string"), "abc", false),
		Entry("bool rejects a number", runsmithv1alpha1.ParameterType("bool"), "12", true),
		Entry("bool accepts true", runsmithv1alpha1.ParameterType("bool"), "true", false),
		Entry("float rejects a non-numeric value", runsmithv1alpha1.ParameterType("float"), "abc", true),
		Entry("float accepts a decimal", runsmithv1alpha1.ParameterType("float"), "1.5", false),
		Entry("string accepts a string", runsmithv1alpha1.ParameterType("string"), "this is a string", false),
	)
})
