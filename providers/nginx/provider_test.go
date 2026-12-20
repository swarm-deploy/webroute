package nginx

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/swarm-deploy/webroute/api"
)

type testService []api.ServiceConfig

func (s testService) Configs() []api.ServiceConfig          { return s }
func (testService) Environment() (map[string]string, error) { return map[string]string{}, nil }
func (testService) Labels() map[string]string               { return nil }

type config struct{ name, body string }

func (c config) Path() string { return c.name }
func (c config) Read(_ context.Context, w io.Writer) error {
	_, err := io.WriteString(w, c.body)
	return err
}

func TestNginxRoutes(t *testing.T) {
	const server = `server {
 server_name app.example.org;
 location = /v1 { if ($deny) { return 403; } proxy_pass "http://pool/api/"; }
 location ^~ /assets/ { rewrite ^/assets/old /new permanent; proxy_pass https://cdn:9000; }
 location /legacy { return 302 /; }
 location /dynamic { proxy_pass http://$backend; }
 location ~ /regex { proxy_pass http://unexpected; }
 }`
	const pool = `upstream pool {
 zone pool 64k;
 server web_api:8000 resolve;
 server web_backup:8001 backup;
 }
 upstream unused { server unrelated; }`
	for _, tc := range []struct {
		name string
		svc  testService
	}{
		{"generated fragment", testService{config{"/input/nginx.generated.conf", server + pool}}},
		{"relative glob and literal includes", testService{
			config{"/etc/nginx/nginx.conf", `events {} http { include mime.types; include conf.d/*.conf; include /pools; }`},
			config{"/etc/nginx/conf.d/public.conf", server},
			config{"/pools", pool},
			config{"/unused.conf", server},
		}},
		{"default conf.d", testService{config{"/etc/nginx/conf.d/default.conf", pool + server}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewNginxProvider().Resolve(t.Context(), tc.svc)
			require.NoError(t, err)
			apiFrom := api.Address{Domain: "app.example.org", Address: "app.example.org/v1"}
			require.Equal(t, []api.WebRoute{
				{Provider: api.ProviderNameNginx, From: apiFrom,
					To: &api.Address{Domain: "web_api", Port: "8000", Address: "web_api:8000"}},
				{Provider: api.ProviderNameNginx, From: apiFrom,
					To: &api.Address{Domain: "web_backup", Port: "8001", Address: "web_backup:8001"}},
				{Provider: api.ProviderNameNginx, From: api.Address{Domain: "app.example.org", Address: "app.example.org/assets/"},
					To: &api.Address{Domain: "cdn", Port: "9000", Address: "cdn:9000"}},
			}, got)
		})
	}
}

func TestIncludesStayWithinProvidedConfigs(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "local.conf")
	require.NoError(t, os.WriteFile(file, []byte("server { location / { proxy_pass http://host; } }"), 0600))
	for _, pattern := range []string{file, filepath.Join(dir, "*.conf")} {
		svc := testService{config{"nginx.conf", "http { include " + pattern + "; }"}}
		got, err := NewNginxProvider().Resolve(t.Context(), svc)
		require.NoError(t, err)
		require.Empty(t, got)
	}
}

func TestNginxConfigErrors(t *testing.T) {
	for _, body := range []string{"http { server {", "include nginx.conf;", "include invalid[;"} {
		got, err := NewNginxProvider().Resolve(t.Context(), testService{config{"nginx.conf", body}})
		require.Error(t, err)
		require.Empty(t, got)
	}
}

func TestServerNames(t *testing.T) {
	got, err := NewNginxProvider().Resolve(t.Context(), testService{config{"nginx.conf", `http {
 server { server_name a.test *.b.test; location / { proxy_pass http://backend; } }
 server { server_name _; location / { proxy_pass http://fallback; } }
 }`}})
	require.NoError(t, err)
	require.Len(t, got, 3)
	require.Equal(t, "a.test/", got[0].From.Address)
	require.Equal(t, "*.b.test/", got[1].From.Address)
	require.Empty(t, got[2].From)
	require.Equal(t, "fallback", got[2].To.Domain)
}

func TestUnreachableProxyPass(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"server redirect", "return 301 https://example.org; location / { proxy_pass http://unused; }"},
		{"location redirect", "location / { proxy_pass http://unused; return 302 /new; }"},
		{"rewrite redirect", "location / { rewrite ^ /new permanent; proxy_pass http://unused; }"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NewNginxProvider().Resolve(t.Context(), testService{
				config{"nginx.conf", "http { server { " + tc.body + " } }"},
			})
			require.NoError(t, err)
			require.Empty(t, got)
		})
	}
}

func TestParseErrorOmitsConfigContents(t *testing.T) {
	got, err := NewNginxProvider().Resolve(t.Context(), testService{
		config{"nginx.conf", "http { include private-marker[; }"},
	})
	require.Error(t, err)
	require.NotContains(t, err.Error(), "private-marker")
	require.Empty(t, got)
}
