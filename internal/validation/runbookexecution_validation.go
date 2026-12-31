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
	"maps"
	"slices"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

// ValidateExecution checks an execution's inputs against what is defined
// for a runbook.
func ValidateExecution(runbook *runsmithv1alpha1.RunbookSpec, exec *runsmithv1alpha1.RunbookExecutionSpec) field.ErrorList {
	var errs field.ErrorList

	errs = validateExecutionParameters(runbook, exec)
	errs = append(errs, validateExecutionSecrets(runbook, exec)...)

	return errs
}

// validateExecutionParameters checks all of a RunbookExecution's parameters against the runbook.
func validateExecutionParameters(runbook *runsmithv1alpha1.RunbookSpec, exec *runsmithv1alpha1.RunbookExecutionSpec) field.ErrorList {
	var errs field.ErrorList
	path := field.NewPath("spec", "parameters")

	declared := make(map[string]*runsmithv1alpha1.RunbookParameter, len(runbook.Parameters))
	missing := make(map[string]struct{})

	// Iterate over runbook parameters to convert to a map and determine which are required.
	for i := range runbook.Parameters {
		curParam := &runbook.Parameters[i]
		declared[string(curParam.Name)] = curParam

		// Get required parameters
		if curParam.Required && curParam.Default == nil {
			missing[string(curParam.Name)] = struct{}{}
		}
	}

	for i, curInput := range exec.Parameters {
		name := string(curInput.Name)
		decl, ok := declared[name]

		// A parameter was provided in the execution that is missing a definition in the runbook
		if !ok {
			errs = append(errs, field.Invalid(path.Index(i).Child("name"), name, "not a parameter of the runbook"))
			continue
		}
		// Remove the parameter from missing required parameters, if present
		delete(missing, name)
		errs = append(errs, validateParameterValue(decl, curInput.Value, path.Index(i))...)
	}

	// Remaining items in missing are required and not provided
	for _, name := range slices.Sorted(maps.Keys(missing)) {
		errs = append(errs, field.Required(path, fmt.Sprintf("parameter %q is required", name)))
	}
	return errs
}

// validateExecutionSecrets checks all of a RunbookExecution's secrets against the runbook.
func validateExecutionSecrets(runbook *runsmithv1alpha1.RunbookSpec, exec *runsmithv1alpha1.RunbookExecutionSpec) field.ErrorList {
	var errs field.ErrorList
	path := field.NewPath("spec", "secrets")

	declared := make(map[string]*runsmithv1alpha1.RunbookSecret, len(runbook.Secrets))
	missing := make(map[string]struct{})

	// Iterate over runbook secrets to convert to a map and determine which are required.
	for i := range runbook.Secrets {
		curSecret := &runbook.Secrets[i]
		declared[string(curSecret.Name)] = curSecret

		// Get required secrets
		if curSecret.Required && curSecret.Default == nil {
			missing[string(curSecret.Name)] = struct{}{}
		}
	}

	for i, curInput := range exec.Secrets {
		name := string(curInput.Name)
		decl, ok := declared[name]

		// A secret was provided in the execution that is missing a definition in the runbook
		if !ok {
			errs = append(errs, field.Invalid(path.Index(i).Child("name"), name, "not a secret of the runbook"))
			continue
		}
		// Remove the secret from missing required secrets, if present
		delete(missing, name)
		errs = append(errs, validateSecretValue(decl, curInput.Secret, path.Index(i))...)
	}

	// Remaining items in missing are required and not provided
	for _, name := range slices.Sorted(maps.Keys(missing)) {
		errs = append(errs, field.Required(path, fmt.Sprintf("secret %q is required", name)))
	}
	return errs
}
