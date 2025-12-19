package main

import (
	"context"
	"fmt"
	"os"
	"time"

	monitoring "cloud.google.com/go/monitoring/apiv3/v2"
	monitoringpb "cloud.google.com/go/monitoring/apiv3/v2/monitoringpb"
	metricpb "google.golang.org/genproto/googleapis/api/metric"
	monitoredres "google.golang.org/genproto/googleapis/api/monitoredres"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MetricExporter struct {
	client     *monitoring.MetricClient
	projectID  string
	metricType string

	// k8s_container labels
	location      string
	clusterName   string
	namespaceName string
	podName       string
	containerName string
}

func NewMetricExporter(ctx context.Context, projectID, metricType string) (*MetricExporter, error) {
	c, err := monitoring.NewMetricClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("monitoring.NewMetricClient: %w", err)
	}

	e := &MetricExporter{
		client:     c,
		projectID:  projectID,
		metricType: metricType,

		location:      mustEnv("GCP_LOCATION"),
		clusterName:   mustEnv("GKE_CLUSTER"),
		namespaceName: mustEnv("POD_NAMESPACE"),
		podName:       mustEnv("POD_NAME"),
		containerName: mustEnv("CONTAINER_NAME"),
	}
	return e, nil
}

func (e *MetricExporter) Close() error {
	return e.client.Close()
}

func (e *MetricExporter) ExportRPSGauge(ctx context.Context, rps float64) error {
	now := time.Now()

	ts := &monitoringpb.TimeSeries{
		Metric: &metricpb.Metric{
			Type: e.metricType,
			Labels: map[string]string{
				"endpoint": "work",
			},
		},
		Resource: &monitoredres.MonitoredResource{
			Type: "k8s_container",
			Labels: map[string]string{
				"project_id":      e.projectID,
				"location":        e.location,
				"cluster_name":    e.clusterName,
				"namespace_name":  e.namespaceName,
				"pod_name":        e.podName,
				"container_name":  e.containerName,
			},
		},
		Points: []*monitoringpb.Point{{
			Interval: &monitoringpb.TimeInterval{
				EndTime: timestamppb.New(now),
			},
			Value: &monitoringpb.TypedValue{
				Value: &monitoringpb.TypedValue_DoubleValue{
					DoubleValue: rps,
				},
			},
		}},
	}

	req := &monitoringpb.CreateTimeSeriesRequest{
		Name:       "projects/" + e.projectID,
		TimeSeries: []*monitoringpb.TimeSeries{ts},
	}

	if err := e.client.CreateTimeSeries(ctx, req); err != nil {
		return fmt.Errorf("CreateTimeSeries: %w", err)
	}
	return nil
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		panic("missing env: " + k)
	}
	return v
}
