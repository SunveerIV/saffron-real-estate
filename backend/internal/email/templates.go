package email

import (
	"bytes"
	"embed"
	"html/template"
)

//go:embed templates/*.html
var templateFiles embed.FS

var templates = template.Must(
	template.ParseFS(templateFiles, "templates/*.html"),
)

type MagicLinkData struct {
	URL               string
	ExpirationMinutes int
}

func RenderMagicLink(data MagicLinkData) (string, error) {
	var body bytes.Buffer

	err := templates.ExecuteTemplate(
		&body,
		"magic-link.html",
		data,
	)

	if err != nil {
		return "", err
	}

	return body.String(), nil
}
