package cli_test

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHealthz(t *testing.T) {
	status := http.StatusOK
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	require.NoError(t, err)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("OTHRA_HTTP_ADDR", "0.0.0.0:"+port)
	t.Setenv("OTHRA_HTTP_BASE_URL", "https://elsewhere.invalid")

	out, err := runRoot(t, nil, "healthz")
	require.NoError(t, err)
	assert.Equal(t, "/healthz", path)
	assert.Contains(t, out.String(), "ok")

	status = http.StatusServiceUnavailable
	_, err = runRoot(t, nil, "healthz")
	require.ErrorContains(t, err, "503")

	srv.Close()
	_, err = runRoot(t, nil, "healthz")
	require.ErrorContains(t, err, "healthz")
}
