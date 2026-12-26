# webroute

**webroute** resolves public HTTP routes from service labels, environment variables and mounted configs.

Providers:

- [agentgateway](https://github.com/agentgateway/agentgateway)
- [ingress-gen](https://github.com/swarm-deploy/ingress-gen)
- [nginx](https://nginx.org/)
- [nginx-proxy](https://github.com/nginx-proxy/nginx-proxy)
- [Pomerium](https://www.pomerium.com/)
- [Traefik](https://doc.traefik.io/traefik/reference/routing-configuration/other-providers/swarm/)

## Traefik

The provider reads HTTP router rules from Swarm service labels. For example,
this Compose fragment produces `api.example.org/v1`.

```yaml
deploy:
  labels:
    traefik.http.routers.api.rule: 'Host(`api.example.org`) && PathPrefix(`/v1`)'
    traefik.http.services.api.loadbalancer.server.port: "8080"
```

Use literal `Host` matchers with an optional `Path` or `PathPrefix`. Combine
alternatives with `||` and group them with parentheses. Each distinct host
and path appears once. The result omits the scheme and leaves `From.Port`
empty because the backend port does not identify a public entrypoint.

`traefik.enable=false` disables discovery for the service. A wildcard, regex,
negation or unsupported condition skips the entire rule. Other routers on
the service are still processed.

## ingress-gen

`api.Service.Labels()` returns Swarm service labels (`deploy.labels` in Compose).
Return `nil` for services without labels.

```yaml
deploy:
  labels:
    http.port: "8000"
    http.routes.web.url: https://api.example.org/web/
    http.routes.web.rewrite: /
```

This resolves to `From.Address = "api.example.org/web/"` and `From.Port = "8000"`.
The rewrite only affects the upstream path. Redirects set `To` and leave `From.Port` empty.

## nginx

The nginx provider reads `nginx.conf` and resolves literal and wildcard
`include` directives only against the paths returned by `Service.Configs()`.
Missing includes contribute no routes. Without a main config, it accepts
`nginx.generated.conf` and `/etc/nginx/conf.d/*.conf` fragments.

For example, `location /web/ { proxy_pass http://web_api:8080; }` under
`server_name example.org;` produces a route from `example.org/web/` to
`web_api:8080`. A named upstream produces one route per server.
The provider skips regex locations, dynamic hosts and redirects.
A default server without a public name has an empty `From`.
