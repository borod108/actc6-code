package metrics

import (
	"context"

	corev1 "k8s.io/api/core/v1"
)

// ExposeMetricsPort creates a service to expose metrics
func ExposeMetricsPort(ctx context.Context, port int32) (*corev1.Service, error) {
	// Stub implementation
	return nil, nil
}
