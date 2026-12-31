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
	"regexp"
	"slices"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

// validateSecretValue validates that the secret matches any validations specified in the runbook.
func validateSecretValue(secretDecl *runsmithv1alpha1.RunbookSecret, secret runsmithv1alpha1.SecretKeyRef, path *field.Path) field.ErrorList {
	var errs field.ErrorList

	if secretDecl.Allowed != nil && !slices.Contains(secretDecl.Allowed, secret.Name) {
		errs = append(errs, field.Invalid(path, secret.Name, fmt.Sprintf("secret %q must be one of %v", secret.Name, secretDecl.Allowed)))
	}

	if secretDecl.AllowedPattern != nil {
		re, err := regexp.Compile(`^(?:` + *secretDecl.AllowedPattern + `)$`)

		if err != nil {
			return append(errs, field.InternalError(path, fmt.Errorf("secret %q has an invalid regex: %w", secretDecl.Name, err)))
		}

		if !re.MatchString(string(secret.Name)) {
			errs = append(errs, field.Invalid(path, secret.Name, fmt.Sprintf("secret %q must match the regex %q", secretDecl.Name, *secretDecl.AllowedPattern)))
		}
	}

	return errs
}
