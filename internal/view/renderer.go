package view

import (
	"fmt"
	"html/template"
	"net/http"
	"os"
	"strings"

	classificationdomain "adytum/internal/shared/classification/domain"
)

type Renderer struct {
	templates *template.Template
}

func NewRenderer() (*Renderer, error) {
	files, err := TemplatesFiles()
	if err != nil {
		return nil, fmt.Errorf("load template files: %w", err)
	}

	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "Developpement"
	}

	tpl := template.New("").Funcs(template.FuncMap{
		"AppEnv": func() string {
			return appEnv
		},
		"hasPrefix": strings.HasPrefix,
		"containsEntity": func(csv, entity string) bool {
			targetNorm := classificationdomain.NormalizeEntityType(entity)
			for _, item := range strings.Split(csv, ",") {
				if classificationdomain.NormalizeEntityType(item) == targetNorm {
					return true
				}
			}
			return false
		},
		"add": func(a, b int) int {
			return a + b
		},
		"domainIcons": DomainIcons,
		"domainIconSVG": RenderDomainIcon,
	})
	tpl, err = tpl.ParseFiles(files...)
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
