package boot

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/httpclient"
	"github.com/altalune-id/othra/internal/kernel/db"
	"github.com/altalune-id/othra/internal/kernel/mailqueue"
	"github.com/altalune-id/othra/internal/kernel/outbox"
	"github.com/altalune-id/othra/internal/kernel/tenant"
	"github.com/altalune-id/othra/internal/org"
	"github.com/altalune-id/othra/internal/testutil/fakes"
	"github.com/altalune-id/othra/internal/webhook"
	"github.com/altalune-id/othra/mailer/console"
	"github.com/altalune-id/othra/sealer"
)

func testUnexpected() apperror.UnexpectedFunc { return apperror.NewReporter(nil, false).Unexpected }

func TestOutboxTenantsEach(t *testing.T) {
	o := &org.Org{ID: uuid.New(), Slug: "acme", Name: "Acme"}
	svc := org.NewService(&fakes.OrgStore{Orgs: []*org.Org{o}}, fakes.Transactor{}, fakes.NoMemberRoles{}, nil, testUnexpected())

	var seen uuid.UUID
	err := outboxTenants{orgs: svc}.Each(context.Background(), func(ctx context.Context, _ string) error {
		tc, ferr := tenant.From(ctx)
		require.NoError(t, ferr)
		seen = tc.OrgID
		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, o.ID, seen)
}

func TestOutboxTenantsListError(t *testing.T) {
	svc := org.NewService(&fakes.OrgStore{Err: errors.New("boom")}, fakes.Transactor{}, fakes.NoMemberRoles{}, nil, testUnexpected())
	err := outboxTenants{orgs: svc}.Each(context.Background(), func(context.Context, string) error { return nil })
	assert.Error(t, err)
}

func TestOutboxTenantsFnError(t *testing.T) {
	o := &org.Org{ID: uuid.New()}
	svc := org.NewService(&fakes.OrgStore{Orgs: []*org.Org{o}}, fakes.Transactor{}, fakes.NoMemberRoles{}, nil, testUnexpected())
	err := outboxTenants{orgs: svc}.Each(context.Background(), func(context.Context, string) error { return errors.New("boom") })
	assert.Error(t, err)
}

func TestBuildOutboxWorker(t *testing.T) {
	svcs := &Services{
		Outbox:       outbox.NewStore(db.Pool{}, "public", ""),
		WebhookStore: webhook.NewStore(db.Pool{}, "public", ""),
		Sealer:       sealer.Disabled(),
		Orgs:         org.NewService(&fakes.OrgStore{}, fakes.Transactor{}, fakes.NoMemberRoles{}, nil, testUnexpected()),
	}
	w := buildOutboxWorker(svcs, config.Config{}, nil)
	require.NotNil(t, w)
	assert.Equal(t, outbox.WorkerName, w.Name())
}

type notifyingOutbox struct {
	outbox.Store
	wake func()
}

func (n *notifyingOutbox) OnEnqueue(fn func()) { n.wake = fn }

type notifyingMailQueue struct {
	mailqueue.Store
	wake func()
}

func (n *notifyingMailQueue) OnEnqueue(fn func()) { n.wake = fn }

func TestBuildWorkersWakeOnEnqueue(t *testing.T) {
	ob, mq := &notifyingOutbox{}, &notifyingMailQueue{}
	svcs := &Services{
		Outbox:       ob,
		MailQueue:    mq,
		Mailer:       console.New("", io.Discard),
		WebhookStore: webhook.NewStore(db.Pool{}, "public", ""),
		Sealer:       sealer.Disabled(),
		Orgs:         org.NewService(&fakes.OrgStore{}, fakes.Transactor{}, fakes.NoMemberRoles{}, nil, testUnexpected()),
	}
	buildOutboxWorker(svcs, config.Config{}, nil)
	buildMailWorker(svcs, config.MailConfig{}, nil)
	assert.NotNil(t, ob.wake, "the outbox store must wake its worker after an enqueue commits")
	assert.NotNil(t, mq.wake, "the mail queue must wake its worker after an enqueue commits")
}

func webhookTestConfig(env config.Env, mode config.Mode, allowPrivate bool) config.Config {
	return config.Config{Env: env, Mode: mode, Outbox: config.OutboxConfig{AllowPrivateHosts: allowPrivate}}
}

func TestWebhookClientDoesNotFollowRedirects(t *testing.T) {
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer redirector.Close()

	client := webhookClient(webhookTestConfig(config.EnvDevelopment, config.ModeSelfhosted, false))
	resp, err := client.Post(redirector.URL, "application/json", strings.NewReader(`{}`))
	require.NoError(t, err)
	_ = resp.Body.Close()

	assert.Equal(t, http.StatusFound, resp.StatusCode)
	assert.Zero(t, hits.Load(), "the redirect target must never be reached")
}

func TestWebhookClientPrivateHosts(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	defer srv.Close()

	for name, tc := range map[string]struct {
		cfg     config.Config
		allowed bool
	}{
		"development selfhosted":         {cfg: webhookTestConfig(config.EnvDevelopment, config.ModeSelfhosted, false), allowed: true},
		"development cloud":              {cfg: webhookTestConfig(config.EnvDevelopment, config.ModeCloud, false), allowed: true},
		"production cloud":               {cfg: webhookTestConfig(config.EnvProduction, config.ModeCloud, false), allowed: false},
		"production selfhosted":          {cfg: webhookTestConfig(config.EnvProduction, config.ModeSelfhosted, false), allowed: false},
		"production selfhosted opted in": {cfg: webhookTestConfig(config.EnvProduction, config.ModeSelfhosted, true), allowed: true},
	} {
		t.Run(name, func(t *testing.T) {
			resp, err := webhookClient(tc.cfg).Post(srv.URL, "application/json", strings.NewReader(`{}`))
			if !tc.allowed {
				require.Error(t, err)
				assert.True(t, httpclient.IsPrivateAddressError(err), "want a dial-time refusal, got %v", err)
				return
			}
			require.NoError(t, err)
			_ = resp.Body.Close()
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})
	}
}
