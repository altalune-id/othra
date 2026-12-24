package health

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/altalune-id/othra/httpclient"
)

const probeTimeout = 3 * time.Second

// NewHealthzCmd probes /healthz on the server listening at addr, for a container healthcheck.
func NewHealthzCmd(addr func(*cobra.Command) string) *cobra.Command {
	return &cobra.Command{
		Use:     "healthz",
		Short:   "Exit 0 when the server on this host answers /healthz",
		GroupID: "meta",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			url := probeURL(addr(cmd))
			req, err := http.NewRequestWithContext(cmd.Context(), http.MethodGet, url, http.NoBody)
			if err != nil {
				return fmt.Errorf("healthz: %w", err)
			}
			client := httpclient.New(httpclient.WithAllowPrivateHosts(true), httpclient.WithTimeout(probeTimeout),
				httpclient.WithOtel(false))
			res, err := client.Do(req)
			if err != nil {
				return fmt.Errorf("healthz: %w", err)
			}
			_ = res.Body.Close()
			if res.StatusCode != http.StatusOK {
				return fmt.Errorf("healthz: %s answered %d", url, res.StatusCode)
			}
			cmd.Printf("ok %s\n", url)
			return nil
		},
	}
}

// NOTE: always the loopback listener, never http.baseURL, so a proxy or DNS outage does not mark a healthy server down.
func probeURL(addr string) string {
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		port = strings.TrimPrefix(addr, ":")
	}
	return "http://127.0.0.1:" + port + "/healthz"
}
