package ingressgen

import (
	"context"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/swarm-deploy/ingress-gen/pkg/httproutes"
	"github.com/swarm-deploy/webroute/api"
)

// IngressGenProvider resolves ingress-gen routes from service labels.
type IngressGenProvider struct{}

func NewIngressGenProvider() *IngressGenProvider {
	return &IngressGenProvider{}
}

func (*IngressGenProvider) Resolve(_ context.Context, service api.Service) ([]api.WebRoute, error) {
	labeled, ok := service.(api.LabeledService)
	if !ok {
		return nil, nil
	}

	backend, err := httproutes.ParseLabels(labeled.Labels())
	if err != nil {
		return nil, fmt.Errorf("parse ingress-gen labels: %w", err)
	}
	if len(backend.Routes) == 0 {
		return nil, nil
	}
	if err = httproutes.Validate(httproutes.Services{"service": backend}); err != nil {
		return nil, fmt.Errorf("validate ingress-gen routes: %w", err)
	}

	routes := make([]api.WebRoute, 0, len(backend.Routes))
	for _, id := range slices.Sorted(maps.Keys(backend.Routes)) {
		route := backend.Routes[id]
		from, parseErr := address(route.URL)
		if parseErr != nil {
			return nil, parseErr
		}

		result := api.WebRoute{Provider: api.ProviderNameIngressGen, From: from}
		if route.Redirect == "" {
			result.From.Port = strconv.Itoa(backend.Port)
		} else {
			to, redirectErr := address(route.Redirect)
			if redirectErr != nil {
				return nil, redirectErr
			}
			result.To = &to
		}
		routes = append(routes, result)
	}

	return routes, nil
}

func address(raw string) (api.Address, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return api.Address{}, fmt.Errorf("parse ingress-gen URL: %w", err)
	}

	host := strings.ToLower(u.Hostname())
	return api.Address{Domain: host, Address: host + u.RequestURI()}, nil
}
