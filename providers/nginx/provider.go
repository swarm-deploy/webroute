// Package nginx extracts static HTTP proxy routes from supplied nginx configs.
package nginx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path"
	"strings"

	crossplane "github.com/nginxinc/nginx-go-crossplane"
	"github.com/swarm-deploy/webroute/api"
)

type NginxProvider struct{}

func NewNginxProvider() *NginxProvider { return &NginxProvider{} }

// Resolve follows includes only within this service's supplied config targets.
func (*NginxProvider) Resolve(ctx context.Context, service api.Service) ([]api.WebRoute, error) {
	files := make(map[string]api.ServiceConfig)
	var main string
	var fragments []string
	for _, cfg := range service.Configs() {
		name := path.Clean(cfg.Path())
		files[name] = cfg
		switch {
		case path.Base(name) == "nginx.conf":
			main = name
		case path.Base(name) == "nginx.generated.conf",
			strings.HasSuffix(name, ".conf") && strings.HasSuffix(path.Dir(name), "/nginx/conf.d"):
			fragments = append(fragments, name)
		}
	}
	if main != "" {
		fragments = []string{main}
	}
	var directives crossplane.Directives
	for _, root := range fragments {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		parsed, err := parse(ctx, root, files)
		if err != nil {
			return nil, err
		}
		directives = append(directives, parsed...)
	}
	return routes(directives), nil
}

func parse(ctx context.Context, root string, files map[string]api.ServiceConfig) (crossplane.Directives, error) {
	payload, err := crossplane.Parse(root, &crossplane.ParseOptions{
		CombineConfigs:            true,
		SkipDirectiveContextCheck: true, // ingress-gen produces an http block fragment.
		Open: func(name string) (io.ReadCloser, error) {
			var buf bytes.Buffer
			// Includes provided by the container image are outside the snapshot.
			if cfg, ok := files[path.Clean(name)]; ok {
				if readErr := cfg.Read(ctx, &buf); readErr != nil {
					return nil, readErr
				}
			}
			return io.NopCloser(&buf), nil
		},
		Glob: func(pattern string) ([]string, error) {
			var matches []string
			for name := range files {
				match, matchErr := path.Match(pattern, name)
				if matchErr != nil {
					return nil, matchErr
				}
				if match {
					matches = append(matches, name)
				}
			}
			return matches, nil
		},
	})
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	// Crossplane errors may contain the original configuration line.
	if err != nil || len(payload.Errors) > 0 {
		return nil, fmt.Errorf("cannot parse nginx config %q", root)
	}
	return payload.Config[0].Parsed, nil
}
