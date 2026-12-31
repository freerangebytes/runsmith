//go:build e2e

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

package e2e

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	builders "github.com/freerangebytes/runsmith/internal/testutil/builders"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"sigs.k8s.io/controller-runtime/pkg/client"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
)

var _ = Describe("Runbook execution", func() {
	var ns *corev1.Namespace
	var runbook *runsmithv1alpha1.Runbook
	var execution *runsmithv1alpha1.RunbookExecution

	BeforeEach(func(ctx SpecContext) {
		By("creating a test namespace")
		ns = &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				GenerateName: "runsmith-e2e-",
			},
		}

		Expect(k8sClient.Create(ctx, ns)).To(Succeed())

		DeferCleanup(func(ctx SpecContext) {
			Expect(k8sClient.Delete(ctx, ns)).To(Succeed())
		})

		runbook = builders.NewRunbookBuilder().
			WithNamespace(ns.Name).
			WithContainer(corev1.Container{
				Name:            "runbook",
				Image:           "busybox:1.37.0",
				ImagePullPolicy: corev1.PullIfNotPresent,
				Command:         []string{"sh", "-c", "echo 'sample output' > /dev/termination-log"},
			}).
			SetParameters([]runsmithv1alpha1.RunbookParameter{}).
			Build()

		execution = builders.NewRunbookExecutionBuilder().
			WithNamespace(ns.Name).
			WithRunbook(runbook.Name).
			WithUID("").
			SetParameters([]runsmithv1alpha1.RunbookParameterInput{}).
			Build()
	})

	It("should successfully execute a runbook", func(ctx SpecContext) {
		By("creating the runbook")
		Expect(k8sClient.Create(ctx, runbook)).To(Succeed())

		By("waiting for admission to be ready")
		Eventually(func() error {
			return k8sClient.Create(ctx, execution.DeepCopy(), client.DryRunAll)
		}).WithContext(ctx).
			WithTimeout(60 * time.Second).
			WithPolling(time.Second).
			Should(Succeed())

		By("creating the execution")
		Expect(k8sClient.Create(ctx, execution)).To(Succeed())

		By("waiting for the execution to complete")
		updated := &runsmithv1alpha1.RunbookExecution{}
		key := client.ObjectKeyFromObject(execution)

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, key, updated)).To(Succeed())
			g.Expect(updated.Status.CompletionTime).NotTo(BeNil())
		}).WithContext(ctx).
			WithTimeout(90 * time.Second).
			WithPolling(time.Second).
			Should(Succeed())

		By("verifying the execution succeeded")
		Expect(updated.Status.StartTime).NotTo(BeNil())
		Expect(updated.Status.Runbook).NotTo(BeNil())
		Expect(updated.Status.Outputs).To(HaveLen(1))
		Expect(updated.Status.Outputs["runbook"]).To(Equal("sample output\n"))

		Expect(meta.IsStatusConditionTrue(updated.Status.Conditions, "Completed")).To(BeTrue())
		Expect(meta.IsStatusConditionTrue(
			updated.Status.Conditions, "Succeeded")).To(BeTrue(),
			"Condition: %v", updated.Status.Conditions)

		By("verifying the job completed successfully")
		jobs := &batchv1.JobList{}

		Expect(k8sClient.List(ctx, jobs, client.InNamespace(ns.Name))).To(Succeed())
		Expect(jobs.Items).To(HaveLen(1))

		job := &jobs.Items[0]
		Expect(metav1.IsControlledBy(job, execution)).To(BeTrue())
		Expect(job.Status.Succeeded).To(Equal(int32(1)))
	})
})
