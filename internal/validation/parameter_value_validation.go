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
	"fmt"
	"math"
	"regexp"
	"strconv"
	"unicode/utf8"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

// validateParameterValue validates a value against the runbooks declaration for the parameter.
func validateParameterValue(paramDecl *runsmithv1alpha1.RunbookParameter, value string, path *field.Path) field.ErrorList {
	switch paramDecl.Type {
	case "string":
		return validateStringParameterValue(paramDecl, value, path)
	case "int":
		return validateIntParameterValue(paramDecl, value, path)
	case "float":
		return validateFloatParameterValue(paramDecl, value, path)
	case "bool":
		return validateBoolParameterValue(paramDecl, value, path)
	default:
		return field.ErrorList{field.InternalError(path, fmt.Errorf("unknown parameter type %q", paramDecl.Type))}
	}
}

// validateStringParameterValue ensures that the value for a string matches the parameter definitions validation rules.
func validateStringParameterValue(paramDecl *runsmithv1alpha1.RunbookParameter, value string, path *field.Path) field.ErrorList {
	var errs field.ErrorList
	// Needed to handle multi-byte characters
	length := utf8.RuneCountInString(value)

	if paramDecl.MinLength != nil && *paramDecl.MinLength > 0 && length < *paramDecl.MinLength {
		errs = append(errs, field.Invalid(path, value, fmt.Sprintf("parameter %q must be at least %d characters", paramDecl.Name, *paramDecl.MinLength)))
	}

	if paramDecl.MaxLength != nil && *paramDecl.MaxLength > 0 && length > *paramDecl.MaxLength {
		errs = append(errs, field.Invalid(path, value, fmt.Sprintf("parameter %q must not exceed %d characters", paramDecl.Name, *paramDecl.MaxLength)))
	}

	if paramDecl.Regex != nil {
		re, err := regexp.Compile(`^(?:` + *paramDecl.Regex + `)$`)

		if err != nil {
			return append(errs, field.InternalError(path, fmt.Errorf("parameter %q has an invalid regex: %w", paramDecl.Name, err)))
		}

		if !re.MatchString(value) {
			errs = append(errs, field.Invalid(path, value, fmt.Sprintf("parameter %q must match the regex %q", paramDecl.Name, *paramDecl.Regex)))
		}
	}

	return errs
}

// validateIntParameterValue ensures that the value for an int matches the parameter definitions validation rules.
func validateIntParameterValue(paramDecl *runsmithv1alpha1.RunbookParameter, value string, path *field.Path) field.ErrorList {
	var errs field.ErrorList
	intVal, err := strconv.ParseInt(value, 10, 64)

	if err != nil {
		return append(errs, field.Invalid(path, value, fmt.Sprintf("parameter %q must be an int: %v", paramDecl.Name, err)))
	}

	errs = append(errs, checkMin(float64(intVal), value, paramDecl, path)...)
	errs = append(errs, checkMax(float64(intVal), value, paramDecl, path)...)

	return errs
}

// validateFloatParameterValue ensures that the value for a float matches the parameter definitions validation rules.
func validateFloatParameterValue(paramDecl *runsmithv1alpha1.RunbookParameter, value string, path *field.Path) field.ErrorList {
	var errs field.ErrorList
	floatVal, err := strconv.ParseFloat(value, 64)

	if err != nil {
		return append(errs, field.Invalid(path, value, fmt.Sprintf("parameter %q must be a float: %v", paramDecl.Name, err)))
	}

	if math.IsNaN(floatVal) || math.IsInf(floatVal, 0) {
		return append(errs, field.Invalid(path, value, fmt.Sprintf("parameter %q must be a finite number", paramDecl.Name)))
	}

	errs = append(errs, checkMin(floatVal, value, paramDecl, path)...)
	errs = append(errs, checkMax(floatVal, value, paramDecl, path)...)

	return errs
}

// validateBoolParameterValue ensures that the value for a bool matches the parameter definitions validation rules.
func validateBoolParameterValue(paramDecl *runsmithv1alpha1.RunbookParameter, value string, path *field.Path) field.ErrorList {
	var errs field.ErrorList
	_, err := strconv.ParseBool(value)

	if err != nil {
		return append(errs, field.Invalid(path, value, fmt.Sprintf("parameter %q must be a bool: %v", paramDecl.Name, err)))
	}

	return errs
}

// checkMin validates that a value is >= the specified min
func checkMin(value float64, rawValue string, paramDecl *runsmithv1alpha1.RunbookParameter, path *field.Path) field.ErrorList {
	var errs field.ErrorList

	if paramDecl.Min != nil {
		minVal, err := strconv.ParseFloat(*paramDecl.Min, 64)

		if err != nil {
			return append(errs, field.InternalError(path, fmt.Errorf("parameter %q has an invalid min: %w", paramDecl.Name, err)))
		}

		if value < minVal {
			errs = append(errs, field.Invalid(path, rawValue, fmt.Sprintf("parameter %q must be >= %s", paramDecl.Name, *paramDecl.Min)))
		}
	}

	return errs
}

// checkMax validates that a value is <= the specified max
func checkMax(value float64, rawValue string, paramDecl *runsmithv1alpha1.RunbookParameter, path *field.Path) field.ErrorList {
	var errs field.ErrorList

	if paramDecl.Max != nil {
		maxVal, err := strconv.ParseFloat(*paramDecl.Max, 64)

		if err != nil {
			return append(errs, field.InternalError(path, fmt.Errorf("parameter %q has an invalid max: %w", paramDecl.Name, err)))
		}

		if value > maxVal {
			errs = append(errs, field.Invalid(path, rawValue, fmt.Sprintf("parameter %q must be <= %s", paramDecl.Name, *paramDecl.Max)))
		}
	}

	return errs
}
