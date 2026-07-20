package view

import (
	"fmt"
	"html/template"
	"net/http"
)

type Renderer struct {
	templates *template.Template
}

func NewRenderer() (*Renderer, error) {
	files, err := TemplatesFiles()
	if err != nil {
		return nil, fmt.Errorf("load template files: %w", err)
	}

	tpl, err := template.ParseFiles(files...)
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	return &Renderer{templates: tpl}, nil
}

func (r *Renderer) Render(w http.ResponseWriter, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := r.templates.ExecuteTemplate(w, name, data); err != nil {
		return fmt.Errorf("execute template %q: %w", name, err)
	}
	return nil
}
