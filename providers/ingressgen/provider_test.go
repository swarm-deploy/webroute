package ingressgen

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/swarm-deploy/webroute/api"
)

type testService struct{}

func (testService) Environment() (map[string]string, error) { return map[string]string{}, nil }
func (testService) Configs() []api.ServiceConfig            { return nil }

type labeledService struct {
	testService
	labels map[string]string
}

func (s labeledService) Labels() map[string]string { return s.labels }

func TestIngressGenProvider_Resolve(t *testing.T) {
	service := labeledService{labels: map[string]string{
		"http.port":                   "8000",
		"http.routes.web.url":         "https://api.example.org/web/",
		"http.routes.web.rewrite":     "/",
		"http.routes.web.certName":    "public",
		"http.routes.status.url":      "https://api.example.org/status",
		"http.routes.status.pathType": "exact",
		"http.routes.status.certName": "public",
		"http.routes.legacy.url":      "http://old.example.org",
		"http.routes.legacy.redirect": "https://api.example.org/web/?source=old",
		"prometheus.port":             "8001",
	}}

	routes, err := NewIngressGenProvider().Resolve(t.Context(), service)
	require.NoError(t, err)
	require.Equal(t, []api.WebRoute{
		{
			Provider: api.ProviderNameIngressGen,
			From:     api.Address{Domain: "old.example.org", Address: "old.example.org/"},
			To:       &api.Address{Domain: "api.example.org", Address: "api.example.org/web/?source=old"},
		},
		{
			Provider: api.ProviderNameIngressGen,
			From:     api.Address{Domain: "api.example.org", Address: "api.example.org/status", Port: "8000"},
		},
		{
			Provider: api.ProviderNameIngressGen,
			From:     api.Address{Domain: "api.example.org", Address: "api.example.org/web/", Port: "8000"},
		},
	}, routes)
}

func TestIngressGenProvider_RedirectWithoutPort(t *testing.T) {
	service := labeledService{labels: map[string]string{
		"http.routes.old.url":      "https://*.old.example.org",
		"http.routes.old.redirect": "https://example.org",
	}}

	routes, err := NewIngressGenProvider().Resolve(t.Context(), service)
	require.NoError(t, err)
	require.Len(t, routes, 1)
	require.Equal(t, api.Address{Domain: "*.old.example.org", Address: "*.old.example.org/"}, routes[0].From)
	require.Equal(t, &api.Address{Domain: "example.org", Address: "example.org/"}, routes[0].To)
}

func TestIngressGenProvider_NoRoutes(t *testing.T) {
	for _, service := range []api.Service{
		testService{},
		labeledService{},
		labeledService{labels: map[string]string{"http.port": "8080", "org.group": "app"}},
	} {
		routes, err := NewIngressGenProvider().Resolve(t.Context(), service)
		require.NoError(t, err)
		require.Empty(t, routes)
	}
}

func TestIngressGenProvider_InvalidLabels(t *testing.T) {
	for name, labels := range map[string]map[string]string{
		"invalid port":  {"http.port": "65536", "http.routes.web.url": "https://example.org"},
		"missing port":  {"http.routes.web.url": "https://example.org"},
		"invalid URL":   {"http.port": "8000", "http.routes.web.url": "example.org"},
		"unknown field": {"http.routes.web.unknown": "/"},
	} {
		t.Run(name, func(t *testing.T) {
			routes, err := NewIngressGenProvider().Resolve(t.Context(), labeledService{labels: labels})
			require.Error(t, err)
			require.Empty(t, routes)
		})
	}
}
