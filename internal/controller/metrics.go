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

package controller

import (
	"context"

	runsmithv1alpha1 "github.com/freerangebytes/runsmith/api/v1alpha1"
	"github.com/prometheus/client_golang/prometheus"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/metrics"
)

const (
	metricNamespace = "runsmith"
)

var (
	executionsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: metricNamespace,
			Name:      "executions_total",
			Help:      "Total number of completed runbook executions.",
		},
		[]string{"namespace", "runbook", "result"}, //nolint:goconst
	)

	executionDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: metricNamespace,
			Name:      "execution_duration_seconds",
			Help:      "Duration of runbook executions in seconds.",
			Buckets:   []float64{1, 5, 10, 30, 60, 120, 300, 600, 900, 1800, 3600},
		},
		[]string{"namespace", "runbook"},
	)

	executionFailuresTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: metricNamespace,
			Name:      "execution_failures_total",
			Help:      "Total number of failed runbook executions by reason.",
		},
		[]string{"namespace", "runbook", "reason"},
	)

	executionsCleanedUpTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: metricNamespace,
			Name:      "executions_cleaned_up_total",
			Help:      "Total number of runbook executions deleted by retention policies.",
		},
		[]string{"reason"},
	)
)

func init() {
	metrics.Registry.MustRegister(
		executionsTotal,
		executionDuration,
		executionFailuresTotal,
		executionsCleanedUpTotal,
	)
}

// activeExecutionCollector collects the current number of active runbook executions
type activeExecutionCollector struct {
	reader client.Reader
	desc   *prometheus.Desc
}

func newActiveExecutionCollector(reader client.Reader) *activeExecutionCollector {
	return &activeExecutionCollector{
		reader: reader,
		desc: prometheus.NewDesc(
			"runsmith_executions_active",
			"Current number of active runbook executions.",
			[]string{"namespace", "runbook"},
			nil,
		),
	}
}

// Describe returns the metric descriptors provided by this collector.
func (c *activeExecutionCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.desc
}

// Collect calculates active executions from the current cached state.
func (c *activeExecutionCollector) Collect(ch chan<- prometheus.Metric) {
	var executions runsmithv1alpha1.RunbookExecutionList

	if err := c.reader.List(context.Background(), &executions); err != nil {
		ch <- prometheus.NewInvalidMetric(c.desc, err)
		return
	}

	counts := make(map[client.ObjectKey]float64)

	for i := range executions.Items {
		execution := &executions.Items[i]

		key := client.ObjectKey{
			Namespace: execution.Namespace,
			Name:      execution.Spec.RunbookName,
		}

		if _, exists := counts[key]; !exists {
			counts[key] = 0
		}

		if execution.Status.StartTime != nil &&
			execution.Status.CompletionTime == nil &&
			execution.DeletionTimestamp.IsZero() {
			counts[key]++
		}
	}

	for key, count := range counts {
		ch <- prometheus.MustNewConstMetric(
			c.desc,
			prometheus.GaugeValue,
			count,
			key.Namespace,
			key.Name,
		)
	}
}

// recordExecutionCompletion records metrics for a completed execution.
func recordExecutionCompletion(
	execution *runsmithv1alpha1.RunbookExecution,
	result string,
) {
	namespace := execution.Namespace
	runbook := execution.Spec.RunbookName

	executionsTotal.WithLabelValues(namespace, runbook, result).Inc()

	if execution.Status.StartTime != nil &&
		execution.Status.CompletionTime != nil {
		duration := execution.Status.CompletionTime.Sub(
			execution.Status.StartTime.Time,
		)

		if duration >= 0 {
			executionDuration.WithLabelValues(namespace, runbook).Observe(duration.Seconds())
		}
	}
}

// recordExecutionFailure records metrics for a failed execution.
func recordExecutionFailure(execution *runsmithv1alpha1.RunbookExecution, reason string) {
	recordExecutionCompletion(execution, "failed")

	executionFailuresTotal.WithLabelValues(execution.Namespace, execution.Spec.RunbookName, reason).Inc()
}
