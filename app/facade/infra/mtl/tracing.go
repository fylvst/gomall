// Copyright 2024 CloudWeGo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mtl

import (
	"context"
	"net/url"
	"os"

	"github.com/cloudwego/biz-demo/gomall/app/facade/utils"

	"github.com/cloudwego/hertz/pkg/route"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

var TracerProvider *tracesdk.TracerProvider

func InitTracing() route.CtxCallback {
	// Resolve OTLP endpoint:
	//   - K8s:  OTEL_EXPORTER_OTLP_ENDPOINT=http://jaeger:4317
	//   - Local: defaults to localhost:4317
	endpoint := "localhost:4317"
	if ep := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"); ep != "" {
		if u, err := url.Parse(ep); err == nil && u.Host != "" {
			endpoint = u.Host
		}
	}

	exporter, err := otlptracegrpc.New(context.Background(),
		otlptracegrpc.WithEndpoint(endpoint),
	)
	if err != nil {
		panic(err)
	}
	sampler := tracesdk.ParentBased(tracesdk.TraceIDRatioBased(0.1))

	processor := tracesdk.NewBatchSpanProcessor(exporter)
	res, err := resource.New(context.Background(), resource.WithAttributes(semconv.ServiceNameKey.String(utils.ServiceName)))
	if err != nil {
		res = resource.Default()
	}

	// 2. 在 NewTracerProvider 中注入 WithSampler
	TracerProvider = tracesdk.NewTracerProvider(
		tracesdk.WithSpanProcessor(processor),
		tracesdk.WithResource(res),
		tracesdk.WithSampler(sampler), // 加上这一行
	)

	otel.SetTracerProvider(TracerProvider)
	return route.CtxCallback(func(ctx context.Context) {
		exporter.Shutdown(ctx) //nolint:errcheck
	})
}
