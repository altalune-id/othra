package boot

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/httpclient"
	"github.com/altalune-id/othra/internal/kernel/outbox"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/webhook"
)

const webhookDeliveryTimeout = 10 * time.Second

func buildOutboxWorker(svcs *Services, cfg config.Config, log *slog.Logger) *outbox.Worker {
	deliverer := webhook.NewDeliverer(svcs.WebhookStore, svcs.Sealer, webhookClient(cfg), log)
	w := outbox.NewWorker(svcs.Outbox, deliverer, outboxTenants{orgs: svcs.Orgs}, log, outbox.WorkerOpts{IdlePoll: cfg.Outbox.IdlePoll})
	wakeOnEnqueue(svcs.Outbox, w.Wake)
	return w
}

// SECURITY: a redirect or a private address would let any org read internal services through the stored delivery response.
func webhookClient(cfg config.Config) *http.Client {
	return httpclient.New(
		httpclient.WithTimeout(webhookDeliveryTimeout), httpclient.WithoutRedirects(),
		httpclient.WithAllowPrivateHosts(cfg.Outbox.AllowPrivateHosts || !cfg.Env.IsProduction()),
	)
}

type enqueueNotifier interface{ OnEnqueue(fn func()) }

func wakeOnEnqueue(store any, wake func()) {
	if n, ok := store.(enqueueNotifier); ok {
		n.OnEnqueue(wake)
	}
}

type outboxTenants struct{ orgs *org.Service }

func (t outboxTenants) Each(ctx context.Context, fn func(context.Context, string) error) error {
	ids, err := t.orgs.IDs(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err := fn(tenant.Into(ctx, tenant.Context{OrgID: id}), id.String()); err != nil {
			return err
		}
	}
	return nil
}
