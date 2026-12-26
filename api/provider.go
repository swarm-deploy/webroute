package api

import (
	"context"
	"io"
)

type ProviderName string

const (
	ProviderNameAgentgateway ProviderName = "agentgateway"
	ProviderNameIngressGen   ProviderName = "ingress-gen"
	ProviderNameNginx        ProviderName = "nginx"
	ProviderNameNginxProxy   ProviderName = "nginx-proxy"
	ProviderNamePomerium     ProviderName = "pomerium"
	ProviderNameTraefik      ProviderName = "traefik"
)

// Provider resolves web routes for a specific reverse proxy.
type Provider interface {
	Resolve(ctx context.Context, service Service) ([]WebRoute, error)
}

type Service interface {
	// Environment get environment variables
	Environment() (map[string]string, error)
	Configs() []ServiceConfig
	// Labels returns service labels (Compose deploy.labels), or nil if unset.
	Labels() map[string]string
}

type ServiceConfig interface {
	Path() string
	Read(ctx context.Context, out io.Writer) error
}
