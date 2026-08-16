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

package clientsuite

import (
	"fmt"
	"net"

	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/pkg/transmeta"
	"github.com/kitex-contrib/obs-opentelemetry/tracing"
	consul "github.com/kitex-contrib/registry-consul"
)

// ResolveHostPort resolves a DNS-based service address to an IP endpoint that
// Kitex's direct-access resolver can consume reliably.
func ResolveHostPort(hostPort string) string {
	addr, err := net.ResolveTCPAddr("tcp", hostPort)
	if err != nil {
		panic(fmt.Errorf("resolve RPC service address %q: %w", hostPort, err))
	}
	return addr.String()
}

type CommonGrpcClientSuite struct {
	CurrentServiceName string
	RegistryAddr       string
}

func (s CommonGrpcClientSuite) Options() []client.Option {
	opts := []client.Option{
		client.WithMetaHandler(transmeta.ClientHTTP2Handler),
		//client.WithTransportProtocol(transport.GRPC),
	}
	if s.RegistryAddr != "" {
		r, err := consul.NewConsulResolver(s.RegistryAddr)
		if err != nil {
			panic(err)
		}
		opts = append(opts, client.WithResolver(r))
	}

	opts = append(opts,
		client.WithClientBasicInfo(&rpcinfo.EndpointBasicInfo{
			ServiceName: s.CurrentServiceName,
		}),
		client.WithSuite(tracing.NewClientSuite()),
	)

	return opts
}
