package email

import (
	"bytes"
	"html/template"
	"time"
)

// MagicLinkEmailData contains data for rendering magic link email template
type MagicLinkEmailData struct {
	RecipientEmail string
	RecipientName  string
	MagicLinkURL   string
	ExpiresAt      time.Time
	DeviceName     string
	IPAddress      string
}

// magicLinkTemplate is the HTML template for magic link emails
const magicLinkTemplate = `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Sign in to OneOps</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 600px;
            margin: 0 auto;
            padding: 20px;
            background-color: #f4f4f4;
        }
        .container {
            background-color: #ffffff;
            border-radius: 8px;
            padding: 40px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
        }
        .header {
            text-align: center;
            margin-bottom: 30px;
        }
        .logo {
            font-size: 32px;
            font-weight: bold;
            color: #0066cc;
        }
        h1 {
            color: #333;
            font-size: 24px;
            margin-bottom: 20px;
        }
        .button {
            display: inline-block;
            padding: 14px 28px;
            background-color: #0066cc;
            color: #ffffff !important;
            text-decoration: none;
            border-radius: 6px;
            font-weight: 600;
            margin: 20px 0;
        }
        .button:hover {
            background-color: #0052a3;
        }
        .info-box {
            background-color: #f8f9fa;
            border-left: 4px solid #0066cc;
            padding: 15px;
            margin: 20px 0;
        }
        .footer {
            margin-top: 30px;
            padding-top: 20px;
            border-top: 1px solid #e0e0e0;
            font-size: 12px;
            color: #666;
            text-align: center;
        }
        .warning {
            color: #d32f2f;
            font-weight: 600;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <div class="logo">OneOps</div>
        </div>

        <h1>Sign in to OneOps</h1>

        <p>Hi {{.RecipientName}},</p>

        <p>You requested to sign in to your OneOps account. Click the button below to complete your sign-in:</p>

        <div style="text-align: center;">
            <a href="{{.MagicLinkURL}}" class="button">Sign In to OneOps</a>
        </div>

        <div class="info-box">
            <p><strong>Security Information:</strong></p>
            <ul style="margin: 10px 0; padding-left: 20px;">
                <li>This link will expire in <strong>15 minutes</strong> (at {{.ExpiresAt.Format "3:04 PM MST"}})</li>
                <li>This link can only be used <strong>once</strong></li>
                <li>Request initiated from: <strong>{{.DeviceName}}</strong></li>
                {{if .IPAddress}}<li>IP Address: <strong>{{.IPAddress}}</strong></li>{{end}}
            </ul>
        </div>

        <p class="warning">⚠️ If you didn't request this sign-in link, please ignore this email or contact support if you're concerned about your account security.</p>

        <p>Alternatively, you can copy and paste this link into your browser:</p>
        <p style="word-break: break-all; font-size: 12px; color: #666;">{{.MagicLinkURL}}</p>

        <div class="footer">
            <p>This is an automated email from OneOps. Please do not reply to this email.</p>
            <p>&copy; {{.ExpiresAt.Year}} OneOps. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
`

// RenderMagicLinkEmail renders the magic link email template
func RenderMagicLinkEmail(data MagicLinkEmailData) (string, error) {
	tmpl, err := template.New("magic_link").Parse(magicLinkTemplate)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}
