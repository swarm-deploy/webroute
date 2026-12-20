package nginx

import (
	"net/url"
	"strings"

	crossplane "github.com/nginxinc/nginx-go-crossplane"
	"github.com/swarm-deploy/webroute/api"
)

func routes(directives crossplane.Directives) []api.WebRoute {
	var servers []crossplane.Directives
	groups := map[string][]api.Address{}
	for _, d := range directives {
		switch d.Directive {
		case "http":
			return routes(d.Block)
		case "server":
			servers = append(servers, d.Block)
		case "upstream":
			if len(d.Args) == 1 {
				groups[strings.ToLower(d.Args[0])] = members(d.Block)
			}
		}
	}
	var out []api.WebRoute
	for _, server := range servers {
		out = append(out, serverRoutes(server, groups)...)
	}
	return out
}

func serverRoutes(server crossplane.Directives, groups map[string][]api.Address) []api.WebRoute {
	if stopsProxying(server) {
		return nil
	}
	var out []api.WebRoute
	names := serverNames(server)
	for _, loc := range server {
		if loc.Directive != "location" || len(loc.Args) == 0 || stopsProxying(loc.Block) {
			continue
		}
		prefix := loc.Args[len(loc.Args)-1]
		if !strings.HasPrefix(prefix, "/") || strings.HasPrefix(loc.Args[0], "~") {
			continue
		}
		for _, to := range destinations(loc.Block, groups) {
			for _, name := range names {
				from := api.Address{}
				if name != "" {
					from = api.Address{Domain: name, Address: name + prefix}
				}
				out = append(out, api.WebRoute{Provider: api.ProviderNameNginx, From: from, To: &to})
			}
		}
	}
	return out
}

// The rewrite phase runs before proxy_pass, regardless of directive order.
// Conditional returns and partial rewrites still allow requests through.
func stopsProxying(block crossplane.Directives) bool {
	for _, d := range block {
		if d.Directive == "return" {
			return true
		}
		if d.Directive != "rewrite" || len(d.Args) < 2 {
			continue
		}
		switch d.Args[0] {
		case "^", "^/", ".*", "^.*$", "^/.*$":
			last := d.Args[len(d.Args)-1]
			if last == "redirect" || last == "permanent" ||
				strings.HasPrefix(d.Args[1], "http://") || strings.HasPrefix(d.Args[1], "https://") {
				return true
			}
		}
	}
	return false
}

func serverNames(server crossplane.Directives) []string {
	var names []string
	for _, d := range server {
		if d.Directive != "server_name" {
			continue
		}
		for _, name := range d.Args {
			if name != "" && name != "_" && !strings.ContainsAny(name, "$~") {
				names = append(names, strings.ToLower(name))
			}
		}
	}
	// Preserve dependencies of a default server without inventing a public hostname.
	if len(names) == 0 {
		return []string{""}
	}
	return names
}

func members(block crossplane.Directives) []api.Address {
	var out []api.Address
	for _, d := range block {
		if d.Directive != "server" || len(d.Args) == 0 {
			continue
		}
		if addr, ok := target("http://" + d.Args[0]); ok {
			out = append(out, addr)
		}
	}
	return out
}

func destinations(block crossplane.Directives, groups map[string][]api.Address) []api.Address {
	var out []api.Address
	for _, d := range block {
		if d.Directive != "proxy_pass" || len(d.Args) != 1 {
			continue
		}
		addr, ok := target(d.Args[0])
		if !ok {
			continue
		}
		if group, found := groups[addr.Domain]; found && addr.Port == "" {
			out = append(out, group...)
		} else {
			out = append(out, addr)
		}
	}
	return out
}

func target(raw string) (api.Address, bool) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Hostname() == "" ||
		strings.Contains(u.Host, "$") || strings.HasPrefix(u.Host, "unix:") {
		return api.Address{}, false
	}
	return api.Address{Domain: strings.ToLower(u.Hostname()), Port: u.Port(), Address: u.Host}, true
}
