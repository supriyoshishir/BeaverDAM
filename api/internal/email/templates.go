package email

import (
	"fmt"
	"html"
)

// PasswordReset builds the password-reset email for the given reset link.
func PasswordReset(to, displayName, resetURL string) Message {
	name := displayName
	if name == "" {
		name = "there"
	}
	plain := fmt.Sprintf(
		"Hi %s,\n\nWe received a request to reset your BeaverDAM password. "+
			"Use the link below to choose a new one. This link expires in 1 hour.\n\n%s\n\n"+
			"If you didn't request this, you can safely ignore this email.\n",
		name, resetURL)
	body := fmt.Sprintf(`<p>Hi %s,</p>
<p>We received a request to reset your BeaverDAM password. Click the button below to choose a new one. This link expires in <strong>1 hour</strong>.</p>
<p><a href="%s" style="display:inline-block;padding:10px 18px;background:#2563eb;color:#fff;border-radius:6px;text-decoration:none">Reset password</a></p>
<p>If the button doesn't work, copy and paste this URL:<br><a href="%s">%s</a></p>
<p style="color:#666">If you didn't request this, you can safely ignore this email.</p>`,
		html.EscapeString(name), html.EscapeString(resetURL), html.EscapeString(resetURL), html.EscapeString(resetURL))
	return Message{To: to, ToName: displayName, Subject: "Reset your BeaverDAM password", PlainText: plain, HTMLBody: body}
}

// Invite builds the invitation email a new member receives. The invite link
// lets them set their initial password (same flow as reset).
func Invite(to, inviterName, tenantName, inviteURL string) Message {
	plain := fmt.Sprintf(
		"%s invited you to join the \"%s\" workspace on BeaverDAM.\n\n"+
			"Use the link below to set your password and get started. This link expires in 7 days.\n\n%s\n",
		inviterName, tenantName, inviteURL)
	body := fmt.Sprintf(`<p><strong>%s</strong> invited you to join the <strong>%s</strong> workspace on BeaverDAM.</p>
<p>Click below to set your password and get started. This link expires in <strong>7 days</strong>.</p>
<p><a href="%s" style="display:inline-block;padding:10px 18px;background:#2563eb;color:#fff;border-radius:6px;text-decoration:none">Accept invitation</a></p>
<p>If the button doesn't work, copy and paste this URL:<br><a href="%s">%s</a></p>`,
		html.EscapeString(inviterName), html.EscapeString(tenantName),
		html.EscapeString(inviteURL), html.EscapeString(inviteURL), html.EscapeString(inviteURL))
	return Message{To: to, Subject: fmt.Sprintf("You're invited to %s on BeaverDAM", tenantName), PlainText: plain, HTMLBody: body}
}
