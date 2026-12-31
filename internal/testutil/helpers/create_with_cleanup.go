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

package helpers

import (
	"context"
	"fmt"
	"reflect"
	"time"

	. "github.com/onsi/ginkgo/v2" //nolint:staticcheck
	. "github.com/onsi/gomega"    //nolint:staticcheck
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

type CleanupOptions struct {
	RemovableFinalizers []string
	DeleteOptions       []client.DeleteOption
	Timeout             time.Duration
	PollingInterval     time.Duration
}

type CleanupOption func(*CleanupOptions)

// WithCleanupTimeout sets the finalizers to remove when deleting
func WithRemovableFinalizers(finalizers ...string) CleanupOption {
	return func(opts *CleanupOptions) {
		opts.RemovableFinalizers = append(
			opts.RemovableFinalizers, finalizers...,
		)
	}
}

// WithCleanupTimeout sets the options for Delete operations
func WithDeleteOptions(options ...client.DeleteOption) CleanupOption {
	return func(opts *CleanupOptions) {
		opts.DeleteOptions = append(opts.DeleteOptions, options...)
	}
}

// WithCleanupTimeout sets the cleanup timeout
func WithCleanupTimeout(timeout time.Duration) CleanupOption {
	return func(opts *CleanupOptions) {
		opts.Timeout = timeout
	}
}

// WithCleanupTimeout sets the polling interval
func WithPollingInterval(interval time.Duration) CleanupOption {
	return func(opts *CleanupOptions) {
		opts.PollingInterval = interval
	}
}

// CreateWithCleanup creates a resource and ensures that it is
// cleaned up after the test are done with it.
func CreateWithCleanup(
	ctx context.Context,
	k8sClient client.Client,
	obj client.Object,
	options ...CleanupOption,
) {
	GinkgoHelper()

	opts := CleanupOptions{
		Timeout:         10 * time.Second,
		PollingInterval: 100 * time.Millisecond,
		DeleteOptions: []client.DeleteOption{
			client.PropagationPolicy(metav1.DeletePropagationBackground),
		},
	}
	for _, option := range options {
		option(&opts)
	}

	Expect(k8sClient.Create(ctx, obj)).To(Succeed())

	created := obj.DeepCopyObject().(client.Object)
	key := client.ObjectKeyFromObject(created)
	uid := created.GetUID()

	DeferCleanup(func(ctx SpecContext) {
		deleteOpts := (&client.DeleteOptions{}).
			ApplyOptions(opts.DeleteOptions)

		// Preserve preconditions in DeleteOptions while setting UID
		preconditions := &metav1.Preconditions{}

		if deleteOpts.Preconditions != nil {
			preconditions = deleteOpts.Preconditions.DeepCopy()
		}

		preconditions.UID = &uid
		deleteOpts.Preconditions = preconditions

		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, created, deleteOpts))).To(Succeed())

		Eventually(func() error {
			current := reflect.New(
				reflect.TypeOf(created).Elem(),
			).Interface().(client.Object)

			err := k8sClient.Get(ctx, key, current)
			// This means the resource is deleted
			if apierrors.IsNotFound(err) {
				return nil
			}
			if err != nil {
				return err
			}

			// New resource was created
			if current.GetUID() != uid {
				return fmt.Errorf("%T %s was recreated", created, key)
			}

			if len(opts.RemovableFinalizers) > 0 {
				before := current.DeepCopyObject().(client.Object)

				for _, finalizer := range opts.RemovableFinalizers {
					controllerutil.RemoveFinalizer(current, finalizer)
				}

				if len(before.GetFinalizers()) != len(current.GetFinalizers()) {
					patch := client.MergeFromWithOptions(
						before,
						client.MergeFromWithOptimisticLock{},
					)

					if err := k8sClient.Patch(ctx, current, patch); err != nil {
						return client.IgnoreNotFound(err)
					}
				}
			}

			return fmt.Errorf(
				"%T %s still exists, remaining finalizers: %v",
				current, key, current.GetFinalizers(),
			)
		}).
			WithContext(ctx).
			WithTimeout(opts.Timeout).
			WithPolling(opts.PollingInterval).
			Should(Succeed())
	}, NodeTimeout(opts.Timeout+5*time.Second))
}
