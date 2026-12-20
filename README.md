# webroute

**webroute** resolves public HTTP routes from service labels, environment variables and mounted configs.

Providers:

- [agentgateway](https://github.com/agentgateway/agentgateway)
- [ingress-gen](https://github.com/swarm-deploy/ingress-gen)
- [nginx-proxy](https://github.com/nginx-proxy/nginx-proxy)
- [Pomerium](https://www.pomerium.com/)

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
