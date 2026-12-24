package admin

import (
	"context"
	"strings"
	"time"

	"github.com/altalune-id/othra/internal/admin/views"
	"github.com/altalune-id/othra/mailer"
)

func supportNotice(orgName, staffEmail, reason string, at time.Time) mailer.Message {
	org := strings.Join(strings.Fields(orgName), " ")
	when := at.UTC().Format("2006-01-02 15:04 UTC")
	var html strings.Builder
	_ = views.SupportHTML(org, staffEmail, reason, when).Render(context.Background(), &html)
	return mailer.Message{
		Subject: views.SupportSubject(org), TextBody: views.SupportText(org, staffEmail, reason, when), HTMLBody: html.String(),
	}
}
