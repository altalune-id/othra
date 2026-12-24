package boot

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/altalune-id/othra/config"
	"github.com/altalune-id/othra/internal/kernel/db"
	"github.com/altalune-id/othra/internal/kernel/mailqueue"
	"github.com/altalune-id/othra/mailer"
	"github.com/altalune-id/othra/mailer/console"
	"github.com/altalune-id/othra/mailer/resend"
	"github.com/altalune-id/othra/mailer/smtp"
	"github.com/altalune-id/othra/sealer"
)

func buildMailer(cfg config.Config, consoleOut io.Writer) (mailer.Mailer, error) {
	m := cfg.Mail
	var (
		out mailer.Mailer
		err error
	)
	switch m.Driver {
	case "", config.MailDriverConsole:
		out = console.New(m.From, consoleOut)
	case config.MailDriverSMTP:
		out, err = smtp.New(m.From, smtp.Config{
			Host:     m.SMTP.Host,
			Port:     m.SMTP.Port,
			Username: m.SMTP.Username,
			Password: m.SMTP.Password,
			TLS:      string(m.SMTP.TLS),
			Timeout:  m.SMTP.Timeout,
		})
	case config.MailDriverResend:
		out, err = resend.New(m.From, resend.Config{APIKey: m.Resend.APIKey})
	default:
		err = &mailer.InvalidConfigError{Field: "driver", Value: string(m.Driver), Reason: "unknown driver"}
	}
	if err != nil {
		return nil, fmt.Errorf("boot: mail: %w", err)
	}
	return out, nil
}

// SECURITY: only development with the console driver may queue mail unsealed; the console prints it anyway.
func mailAllowPlain(cfg config.Config) bool {
	return cfg.Env == config.EnvDevelopment && cfg.Mail.Driver == config.MailDriverConsole
}

func buildMailQueue(pool db.Pool, cfg config.Config, sl sealer.Sealer) mailqueue.Store {
	return mailqueue.NewStore(pool, cfg.Postgres.Schema, cfg.Postgres.TablePrefix, sl, mailAllowPlain(cfg))
}

func buildMailWorker(svcs *Services, cfg config.MailConfig, log *slog.Logger) *mailqueue.Worker {
	w := mailqueue.NewWorker(svcs.MailQueue, svcs.Mailer, log, mailqueue.WorkerOpts{IdlePoll: cfg.IdlePoll})
	wakeOnEnqueue(svcs.MailQueue, w.Wake)
	return w
}
