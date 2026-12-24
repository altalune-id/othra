// Package boot is the composition root: it wires config into the runtime graph.
package boot

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"

	"github.com/altalune-id/othra/apperror"
	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/httpserver"
	"github.com/altalune-id/othra/internal/controlplane"
	"github.com/altalune-id/othra/internal/health"
	"github.com/altalune-id/othra/internal/kernel"
	"github.com/altalune-id/othra/internal/oauth/hosted"
	"github.com/altalune-id/othra/internal/oauth/oidc"
	"github.com/altalune-id/othra/internal/web/layout"
	"github.com/altalune-id/othra/scheduler"
	"github.com/altalune-id/othra/worker"
)

// Boot builds the runtime graph from cfg: telemetry, the DB pool, migrations, and the services.
func Boot(ctx context.Context, cfg config.Config, log *slog.Logger, opts ...Option) (_ *App, err error) {
	o := newOptions()
	for _, opt := range opts {
		opt(o)
	}
	if o.logger != nil {
		log = o.logger
	}
	if err := checkPublicBase(cfg.HTTP); err != nil {
		return nil, err
	}

	tp, mp, shutdown, err := setupTelemetry(ctx, telemetryConfig(cfg.Telemetry), log)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = shutdown(ctx)
		}
	}()

	pool, err := openDB(ctx, cfg, log)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = pool.Close()
		}
	}()

	if cfg.DB.AutoMigrate {
		if err := migrate(ctx, cfg.Postgres); err != nil {
			return nil, err
		}
	}

	if err := guardRLS(ctx, pool, cfg, log); err != nil {
		return nil, err
	}

	k := kernel.Kernel{
		Log:    log,
		Pool:   pool,
		Tracer: tp.Tracer(kernel.Scope),
		Meter:  mp.Meter(kernel.Scope),
		Reporter: apperror.NewReporter(log, cfg.Env.IsProduction(),
			apperror.WithIncidentCounter(newIncidentCounter(mp)),
			apperror.WithContextMeta(requestMeta),
		),
	}
	k.AddCloser(pool)

	nc, nh, err := buildNATS(ctx, &k, cfg, log)
	if err != nil {
		return nil, err
	}
	if nc != nil {
		defer func() {
			if err != nil {
				nc.Close()
			}
		}()
	}

	qclient, err := buildQueueFn(ctx, k, cfg, nc, log)
	if err != nil {
		return nil, err
	}
	k.Queue = qclient

	rdb, rh, err := buildRedis(ctx, &k, cfg, tp, log)
	if err != nil {
		return nil, err
	}
	if rdb != nil {
		defer func() {
			if err != nil {
				_ = rdb.Close()
			}
		}()
	}

	s3c, sh, err := buildS3(ctx, &k, cfg, log)
	if err != nil {
		return nil, err
	}
	if s3c != nil {
		defer func() {
			if err != nil {
				_ = s3c.Close()
			}
		}()
	}

	if k.Storage, err = buildStorageDriver(cfg, s3c); err != nil {
		return nil, err
	}

	svcs := buildServices(k, cfg)
	if svcs.Mailer, err = buildMailer(cfg, o.mailOutput); err != nil {
		return nil, err
	}
	lims, err := buildLimiters(cfg, rdb, log)
	if err != nil {
		return nil, err
	}
	svcs.AuthLimiter, svcs.APILimiter = lims.auth, lims.api
	svcs.Clients.WithFetchLimits(authLimits(cfg, svcs))
	if svcs.Validator, err = controlplane.NewValidator(); err != nil {
		return nil, err
	}
	if err := buildAuthSecrets(cfg, svcs, log); err != nil {
		return nil, err
	}
	if err := firstBoot(ctx, cfg, svcs, log, logsInstallURL(o)); err != nil {
		return nil, err
	}
	if svcs.InstallRequired, err = installRequired(ctx, svcs); err != nil {
		return nil, err
	}
	warnSampleLegal(cfg, log, logsInstallURL(o))
	warnUpstreamSwitches(cfg.Upstreams, log)
	dbHealth := buildDBHealth(k, cfg, log)
	apiHandler := buildAPIHandler(svcs, k.Reporter.Unexpected, cfg.API, cfg.HTTP.BasePath, log)
	apiHandler = guardCredentials(apiHandler, cfg, lims, apiLimitedCode, log)
	crossSite := slices.Concat(hosted.CrossSitePOSTs(cfg.HTTP.BasePath), oidc.CrossSitePOSTs(cfg.HTTP.BasePath))
	crossOrigin, err := buildCrossOrigin(cfg.HTTP.BaseURL, crossSite)
	if err != nil {
		return nil, err
	}
	consoleHandler := buildConsoleHandler(cfg.HTTP.BasePath)
	_, portalAssets := buildPortal(cfg.HTTP.BasePath)
	inProcess := http.NewServeMux()
	consoleRP := buildConsoleRP(cfg, svcs, inProcess)
	issuerPublic, hostedPages := buildIssuerRoutes(cfg, svcs, inProcess, log, k.Reporter.Unexpected)
	if svcs.MCPTokens, err = buildMCPTokens(cfg, svcs, inProcess); err != nil {
		return nil, err
	}
	mcpServer := buildMCPServer(cfg.MCP, svcs, log, mcpPublicHost(cfg.HTTP)...)
	mcpResource, mcpDocs, err := buildMCPResource(cfg, svcs, log)
	if err != nil {
		return nil, err
	}

	sup := worker.New(log)
	sup.Register(httpserver.New(
		httpConfig(cfg.HTTP),
		buildHTTPHandler(httpSurfaces{
			log:        log,
			unexpected: k.Reporter.Unexpected,
			probes:     health.NewWeb(health.NewService(readinessChecks(dbHealth, rh, nh, sh)...)),
			basePath:   cfg.HTTP.BasePath,
			api:        apiHandler,
			console:    consoleHandler,
			portal:     portalAssets,
			mcp:        guardCredentials(buildMCPHandler(mcpServer, svcs, mcpResource, log), cfg, lims, mcpLimitedCode, log),
			mcpDocs:    mcpDocs,
			routes:     buildRoutes(cfg, svcs, consoleRP, log, k.Reporter.Unexpected),
			public:     issuerPublic,
			hosted:     hostedPages,
			images:     hostedImageBases(cfg.Storage),

			installRequired: svcs.InstallRequired,
			session:         buildSessionMiddleware(cfg.HTTP.BasePath, svcs, k.Reporter.Unexpected),
			consoleGate:     buildConsoleGate(cfg, svcs),

			requireAcceptance: cfg.Compliance.RequireAcceptance && svcs.Caps.LocalLogin,
			termsUpdated:      svcs.Legal.TermsUpdatedAt(),
			crossOrigin:       crossOrigin,
		}),
		log,
	))
	sup.Register(dbHealth)
	if rh != nil {
		sup.Register(rh)
	}
	if nh != nil {
		sup.Register(nh)
	}
	if sh != nil {
		sup.Register(sh)
	}
	sup.Register(buildOutboxWorker(svcs, cfg, log))
	sup.Register(buildMailWorker(svcs, cfg.Mail, log))
	sup.Register(svcs.KeyUsage)
	if svcs.TokenUsage != nil {
		sup.Register(svcs.TokenUsage)
	}
	if svcs.ClientUsage != nil {
		sup.Register(svcs.ClientUsage)
	}
	if lims.janitor != nil {
		sup.Register(lims.janitor)
	}

	var runner *scheduler.Runner
	if off := schedulerOff(o, cfg); off == "" {
		if o.schedulerOnly && svcs.Keys != nil {
			svcs.Keys.WithRemoteRotations()
		}
		r, schedErr := buildScheduler(k, cfg, svcs, log)
		if schedErr != nil {
			return nil, schedErr
		}
		runner = r
		sup.Register(runner)
	} else if log != nil {
		log.Info("boot: scheduler disabled by " + off)
	}
	if o.schedulerOnly && runner == nil {
		return nil, fmt.Errorf("boot: scheduler-only requires the scheduler, but it is disabled by %s", schedulerOff(o, cfg))
	}

	var consumer worker.Worker
	if off := consumerOff(o, cfg); off == "" {
		c, cErr := k.Queue.Consumer(ctx, queueHandlers(svcs))
		if cErr != nil {
			return nil, fmt.Errorf("boot: queue consumer: %w", cErr)
		}
		consumer = c
		sup.Register(consumer)
	} else if log != nil {
		log.Info("boot: queue consumer disabled by " + off)
	}
	if o.consumerOnly && consumer == nil {
		return nil, fmt.Errorf("boot: consumer-only requires the queue consumer, but it is disabled by %s", consumerOff(o, cfg))
	}
	if cfg.Queue.Enabled {
		listener, lErr := k.Queue.Listener(ctx, queueListeners(svcs))
		if lErr != nil {
			return nil, fmt.Errorf("boot: queue listener: %w", lErr)
		}
		sup.Register(listener)
	}

	return &App{
		Kernel:            k,
		Services:          svcs,
		Supervisor:        sup,
		MCP:               mcpServer,
		mcpConfig:         cfg.MCP,
		shutdownTelemetry: shutdown,
		consoleSignIn:     layout.Path(cfg.HTTP.BasePath, "/login/oidc"),
		log:               orDiscard(log),
	}, nil
}
