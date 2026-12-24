package health

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runHealthz(t *testing.T, addr string) (string, error) {
	t.Helper()
	cmd := NewHealthzCmd(func(*cobra.Command) string { return addr })
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(nil)
	cmd.SilenceUsage = true
	cmd.SetContext(t.Context())
	err := cmd.Execute()
	return out.String(), err
}

func TestHealthzCmd(t *testing.T) {
	status := http.StatusOK
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(status)
	}))
	addr := srv.Listener.Addr().String()

	out, err := runHealthz(t, addr)
	require.NoError(t, err)
	assert.Equal(t, "/healthz", path)
	assert.Contains(t, out, "ok http://"+addr+"/healthz")

	status = http.StatusServiceUnavailable
	_, err = runHealthz(t, addr)
	require.ErrorContains(t, err, "answered 503")

	srv.Close()
	_, err = runHealthz(t, addr)
	require.Error(t, err, "a stopped server is unhealthy")

	_, err = runHealthz(t, ":not a port")
	require.Error(t, err)
}

func TestProbeURL(t *testing.T) {
	for addr, want := range map[string]string{
		":8080":            "http://127.0.0.1:8080/healthz",
		"0.0.0.0:9000":     "http://127.0.0.1:9000/healthz",
		"[::]:9000":        "http://127.0.0.1:9000/healthz",
		"example.com:8443": "http://127.0.0.1:8443/healthz",
		"8080":             "http://127.0.0.1:8080/healthz",
	} {
		assert.Equal(t, want, probeURL(addr), addr)
	}
}
