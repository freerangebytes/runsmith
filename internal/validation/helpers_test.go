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

import runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"

type parameterBuilder struct {
	p runsmithv1alpha1.RunbookParameter
}

func runbookParameter(name runsmithv1alpha1.InputName, paramType runsmithv1alpha1.ParameterType) *parameterBuilder {
	return &parameterBuilder{
		p: runsmithv1alpha1.RunbookParameter{
			InputMeta: runsmithv1alpha1.InputMeta{Name: name},
			Type:      paramType,
		},
	}
}

func (b *parameterBuilder) required() *parameterBuilder { b.p.Required = true; return b }
func (b *parameterBuilder) withDefault(value string) *parameterBuilder {
	b.p.Default = &value
	return b
}
func (b *parameterBuilder) withMin(min string) *parameterBuilder     { b.p.Min = &min; return b }
func (b *parameterBuilder) build() runsmithv1alpha1.RunbookParameter { return b.p }

func (b *parameterBuilder) withMinLength(minLength int) *parameterBuilder {
	b.p.MinLength = &minLength
	return b
}

func (b *parameterBuilder) withMaxLength(maxLength int) *parameterBuilder {
	b.p.MaxLength = &maxLength
	return b
}

type secretBuilder struct {
	s runsmithv1alpha1.RunbookSecret
}

func runbookSecret(name runsmithv1alpha1.InputName) *secretBuilder {
	return &secretBuilder{s: runsmithv1alpha1.RunbookSecret{
		InputMeta: runsmithv1alpha1.InputMeta{Name: name},
	}}
}

func (b *secretBuilder) required() *secretBuilder { b.s.Required = true; return b }
func (b *secretBuilder) withDefault(name string, key string) *secretBuilder {
	b.s.Default = &runsmithv1alpha1.SecretKeyRef{
		Name: runsmithv1alpha1.ResourceName(name),
		Key:  key,
	}
	return b
}

func (b *secretBuilder) build() runsmithv1alpha1.RunbookSecret { return b.s }
