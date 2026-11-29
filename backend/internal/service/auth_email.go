package service

import (
	"fmt"
	"time"

	"github.com/clt-coding/TeamON/backend/internal/pkg/mailer"
)

// authCodeEmail builds the sign-in code email in Polish (default) or English.
func authCodeEmail(to, code string, ttl time.Duration, language string) mailer.Message {
	minutes := int(ttl.Minutes())

	if language == "en" {
		return mailer.Message{
			To:      to,
			Subject: "Your TeamON code: " + code,
			Text: fmt.Sprintf("Your TeamON code: %s\n\n"+
				"Enter it in TeamON to sign in or create an account. It expires in %d minutes.\n\n"+
				"If you didn't request it, you can ignore this email.", code, minutes),
			HTML: codeHTML("Your TeamON code", code,
				fmt.Sprintf("Enter it in TeamON to sign in or create an account. It expires in %d minutes.", minutes),
				"If you didn't request it, you can ignore this email."),
		}
	}

	return mailer.Message{
		To:      to,
		Subject: "Twój kod TeamON: " + code,
		Text: fmt.Sprintf("Twój kod TeamON: %s\n\n"+
			"Wpisz go w TeamON, żeby się zalogować lub założyć konto. Kod jest ważny przez %d minut.\n\n"+
			"Jeśli to nie Ty prosiłeś o kod, zignoruj tę wiadomość.", code, minutes),
		HTML: codeHTML("Twój kod TeamON", code,
			fmt.Sprintf("Wpisz go w TeamON, żeby się zalogować lub założyć konto. Kod jest ważny przez %d minut.", minutes),
			"Jeśli to nie Ty prosiłeś o kod, zignoruj tę wiadomość."),
	}
}

// codeHTML renders a minimal HTML email. All inputs are fixed strings or
// digits, so nothing needs escaping.
func codeHTML(title, code, body, footer string) string {
	return `<!doctype html><html><body style="font-family:Arial,sans-serif;color:#1a1a2e;">` +
		`<h2 style="margin:0 0 16px;">` + title + `</h2>` +
		`<p style="font-size:32px;font-weight:bold;letter-spacing:8px;margin:0 0 16px;">` + code + `</p>` +
		`<p style="margin:0 0 16px;">` + body + `</p>` +
		`<p style="color:#6b6b80;font-size:12px;margin:0;">` + footer + `</p>` +
		`</body></html>`
}
