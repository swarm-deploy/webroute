package traefik

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/swarm-deploy/webroute/api"
)

// TraefikProvider resolves static HTTP router rules on a Swarm service.
type TraefikProvider struct{}

func NewTraefikProvider() *TraefikProvider {
	return &TraefikProvider{}
}

var (
	ruleLabel = regexp.MustCompile("(?i)^traefik[.]http[.]routers[.][^.]+[.]rule$")
	hostname  = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?([.][a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$")
)

func (*TraefikProvider) Resolve(_ context.Context, service api.Service) ([]api.WebRoute, error) {
	addresses := make(map[string]api.Address)
	for key, value := range service.Labels() {
		if strings.EqualFold(key, "traefik.enable") && strings.EqualFold(strings.TrimSpace(value), "false") {
			return nil, nil
		}
		if !ruleLabel.MatchString(key) {
			continue
		}

		// Traefik uses Go string literals and boolean operators. Parse only the
		// supported expression shapes, never evaluate a label as code.
		expr, err := parser.ParseExpr(value)
		if err != nil {
			continue
		}
		var from []api.Address
		if collect(expr, "", &from) {
			for _, address := range from {
				addresses[address.Address] = address
			}
		}
	}

	routes := make([]api.WebRoute, 0, len(addresses))
	for _, key := range slices.Sorted(maps.Keys(addresses)) {
		routes = append(routes, api.WebRoute{Provider: api.ProviderNameTraefik, From: addresses[key]})
	}
	return routes, nil
}

// Reject the whole router if a branch cannot be represented. Dropping an
// unsupported condition from an AND would advertise a broader route.
func collect(expr ast.Expr, path string, out *[]api.Address) bool {
	if node, binary := ast.Unparen(expr).(*ast.BinaryExpr); binary {
		if node.Op == token.LOR {
			return collect(node.X, path, out) && collect(node.Y, path, out)
		}
		if node.Op != token.LAND || path != "" {
			return false
		}
		if prefix, ok := matchPath(node.Y); ok {
			return collect(node.X, prefix, out)
		}
		prefix, ok := matchPath(node.X)
		return ok && collect(node.Y, prefix, out)
	}

	name, host := matcher(expr)
	host = strings.ToLower(host)
	if name != "Host" || !hostname.MatchString(host) {
		return false
	}
	*out = append(*out, api.Address{Domain: host, Address: host + path})
	return true
}

func matchPath(expr ast.Expr) (string, bool) {
	name, path := matcher(expr)
	if (name != "Path" && name != "PathPrefix") || !strings.HasPrefix(path, "/") ||
		strings.ContainsAny(path, "?#\\ \t\r\n") {
		return "", false
	}
	_, err := url.ParseRequestURI(path)
	return path, err == nil
}

func matcher(expr ast.Expr) (string, string) {
	call, ok := ast.Unparen(expr).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return "", ""
	}
	name, ok := call.Fun.(*ast.Ident)
	if !ok {
		return "", ""
	}
	arg, ok := call.Args[0].(*ast.BasicLit)
	if !ok || arg.Kind != token.STRING {
		return "", ""
	}
	value, err := strconv.Unquote(arg.Value)
	if err != nil {
		return "", ""
	}
	return name.Name, value
}
