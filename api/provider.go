package api

import (
	"context"
	"io"
)

type ProviderName string

const (
	ProviderNameAgentgateway ProviderName = "agentgateway"
	ProviderNameIngressGen   ProviderName = "ingress-gen"
	ProviderNameNginxProxy   ProviderName = "nginx-proxy"
	ProviderNamePomerium     ProviderName = "pomerium"
)

// Provider resolves web routes for a specific reverse proxy.
type Provider interface {
	Resolve(ctx context.Context, service Service) ([]WebRoute, error)
}

type Service interface {
	// Environment get environment variables
	Environment() (map[string]string, error)
	Configs() []ServiceConfig
}

// LabeledService exposes optional service labels (Compose deploy.labels).
type LabeledService interface {
	Service
	Labels() map[string]string
}

type ServiceConfig interface {
	Path() string
	Read(ctx context.Context, out io.Writer) error
}
