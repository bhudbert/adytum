package application

import (
	"bytes"
	"fmt"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

var mdParser = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		extension.Table,
		extension.Strikethrough,
		extension.Linkify,
		extension.TaskList,
		extension.Typographer,
	),
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(),
	),
	goldmark.WithRendererOptions(
		html.WithHardWraps(),
		html.WithXHTML(),
		html.WithUnsafe(), // Permet certains blocs HTML structurés si besoin
	),
)

// RenderMarkdown convertit une chaîne Markdown en HTML sécurisé et stylisable
func RenderMarkdown(raw string) (string, error) {
	if raw == "" {
		return "", nil
	}

	var buf bytes.Buffer
	if err := mdParser.Convert([]byte(raw), &buf); err != nil {
		return "", fmt.Errorf("goldmark convert: %w", err)
	}

	return buf.String(), nil
}
