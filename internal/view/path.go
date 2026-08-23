package view

import (
	"fmt"
	"path/filepath"
	"runtime"
)

func ProjectRoot() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("unable to resolve project root")
	}

	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..")), nil
}

func TemplatesFiles() ([]string, error) {
	root, err := ProjectRoot()
	if err != nil {
		return nil, err
	}

	return []string{
		filepath.Join(root, "web", "templates", "layouts", "base.html"),
		filepath.Join(root, "web", "templates", "pages", "home.html"),
		filepath.Join(root, "web", "templates", "partials", "task-list.html"),
		filepath.Join(root, "web", "templates", "partials", "task-form.html"),
		filepath.Join(root, "web", "templates", "partials", "task-edit-form.html"),
		filepath.Join(root, "web", "templates", "partials", "timeblock-calendar.html"),
		filepath.Join(root, "web", "templates", "partials", "timeblock-list.html"),
		filepath.Join(root, "web", "templates", "partials", "timeblock-form.html"),
		filepath.Join(root, "web", "templates", "partials", "timeblock-edit-form.html"),
		filepath.Join(root, "web", "templates", "partials", "person-list.html"),
		filepath.Join(root, "web", "templates", "partials", "person-form.html"),
		filepath.Join(root, "web", "templates", "partials", "person-edit-form.html"),
		filepath.Join(root, "web", "templates", "partials", "project-list.html"),
		filepath.Join(root, "web", "templates", "partials", "project-form.html"),
		filepath.Join(root, "web", "templates", "partials", "project-edit-form.html"),
		filepath.Join(root, "web", "templates", "partials", "metadata-type-list.html"),
		filepath.Join(root, "web", "templates", "partials", "metadata-type-form.html"),
		filepath.Join(root, "web", "templates", "partials", "metadata-type-edit-form.html"),
		filepath.Join(root, "web", "templates", "partials", "metadata-category-list.html"),
		filepath.Join(root, "web", "templates", "partials", "metadata-category-form.html"),
		filepath.Join(root, "web", "templates", "partials", "metadata-category-edit-form.html"),
		filepath.Join(root, "web", "templates", "partials", "metadata-tag-list.html"),
		filepath.Join(root, "web", "templates", "partials", "metadata-tag-form.html"),
		filepath.Join(root, "web", "templates", "partials", "metadata-tag-edit-form.html"),
	}, nil
}

func StaticDir() (string, error) {
	root, err := ProjectRoot()
	if err != nil {
		return "", err
	}

	return filepath.Join(root, "web", "static"), nil
}
