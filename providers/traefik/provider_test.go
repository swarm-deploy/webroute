package traefik

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/swarm-deploy/webroute/api"
)

type serviceLabels map[string]string

func (serviceLabels) Environment() (map[string]string, error) { return map[string]string{}, nil }
func (serviceLabels) Configs() []api.ServiceConfig            { return nil }
func (s serviceLabels) Labels() map[string]string             { return s }

func TestResolveHTTPRouters(t *testing.T) {
	labels := serviceLabels{
		"traefik.enable":                   "true",
		"traefik.http.routers.app.rule":    "(Host(`APP.example.org`) || Host(`www.example.org`)) && PathPrefix(`/v1/`)",
		"traefik.http.routers.app.tls":     "true",
		"Traefik.HTTP.Routers.Health.Rule": `Path("/health") && Host("app.example.org")`,
		"traefik.http.routers.copy.rule":   "Host(`app.example.org`) && PathPrefix(`/v1/`)",
		"traefik.http.routers.status.rule": "Host(`status.example.org`) || Host(`web.example.org`) && Path(`/ok`)",
		"traefik.http.routers.broken.rule": "Host(",
		"traefik.tcp.routers.tcp.rule":     "Host(`tcp.example.org`)",
		"traefik.udp.routers.udp.rule":     "Host(`udp.example.org`)",

		"traefik.http.services.api.loadbalancer.server.port": "8080",
	}

	routes, err := NewTraefikProvider().Resolve(t.Context(), labels)
	require.NoError(t, err)
	require.Equal(t, []api.WebRoute{
		{Provider: api.ProviderNameTraefik, From: api.Address{Domain: "app.example.org", Address: "app.example.org/health"}},
		{Provider: api.ProviderNameTraefik, From: api.Address{Domain: "app.example.org", Address: "app.example.org/v1/"}},
		{Provider: api.ProviderNameTraefik, From: api.Address{Domain: "status.example.org", Address: "status.example.org"}},
		{Provider: api.ProviderNameTraefik, From: api.Address{Domain: "web.example.org", Address: "web.example.org/ok"}},
		{Provider: api.ProviderNameTraefik, From: api.Address{Domain: "www.example.org", Address: "www.example.org/v1/"}},
	}, routes)
}

func TestDisabledService(t *testing.T) {
	routes, err := NewTraefikProvider().Resolve(t.Context(), serviceLabels{
		"TRAEFIK.ENABLE":                "False",
		"traefik.http.routers.api.rule": "Host(`api.example.org`)",
	})
	require.NoError(t, err)
	require.Empty(t, routes)
}

func TestSkipUnsupportedRules(t *testing.T) {
	for _, rule := range []string{
		"HostRegexp(`.+`)",
		"Host(`*.example.org`)",
		"Host(`api.example.org`) && PathRegexp(`^/v1`)",
		"Host(`api.example.org`) || !Host(`other.example.org`)",
		"Host(`api.example.org`) && Method(`POST`)",
		"Host(`api.example.org`) && Path(`missing-slash`)",
		"Host(`api.example.org`) && Path(`/v1`) && Path(`/v2`)",
		"Host(`api.example.org@other.example.org`)",
		"PathPrefix(`/v1`)",
		"Host(variable)",
		"Host(`broken.example.org`",
	} {
		t.Run(rule, func(t *testing.T) {
			routes, err := NewTraefikProvider().Resolve(t.Context(), serviceLabels{
				"traefik.http.routers.api.rule": rule,
			})
			require.NoError(t, err)
			require.Empty(t, routes)
		})
	}
}
