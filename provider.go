package webroute

import (
	"github.com/swarm-deploy/webroute/api"
	"github.com/swarm-deploy/webroute/providers/agentgateway"
	"github.com/swarm-deploy/webroute/providers/ingressgen"
	"github.com/swarm-deploy/webroute/providers/nginx"
	"github.com/swarm-deploy/webroute/providers/nginxproxy"
	"github.com/swarm-deploy/webroute/providers/pomerium"
	"github.com/swarm-deploy/webroute/providers/traefik"
)

func Providers() []api.Provider {
	return []api.Provider{
		nginx.NewNginxProvider(),
		nginxproxy.NewNginxProxyProvider(),
		pomerium.NewPomeriumProvider(),
		agentgateway.NewAgentgatewayProvider(),
		ingressgen.NewIngressGenProvider(),
		traefik.NewTraefikProvider(),
	}
}
