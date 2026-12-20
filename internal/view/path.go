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
		filepath.Join(root, "web", "templates", "partials", "person-detail.html"),
		filepath.Join(root, "web", "templates", "partials", "person-affiliations-fragment.html"),
		filepath.Join(root, "web", "templates", "partials", "organization-list.html"),
		filepath.Join(root, "web", "templates", "partials", "organization-form.html"),
		filepath.Join(root, "web", "templates", "partials", "organization-edit-form.html"),
		filepath.Join(root, "web", "templates", "partials", "organization-detail.html"),
		filepath.Join(root, "web", "templates", "partials", "org-members-fragment.html"),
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
		filepath.Join(root, "web", "templates", "partials", "classification-chain-select.html"),
		filepath.Join(root, "web", "templates", "partials", "category-parent-select.html"),
		filepath.Join(root, "web", "templates", "partials", "type-parent-select.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-list.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-form.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-edit-form.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-detail.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-properties.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-links.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-fields-template.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-markdown-preview.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-sidebar.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-hub.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-domain-form.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-reader.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-toc-manage.html"),
		filepath.Join(root, "web", "templates", "partials", "knowledge-page-edit.html"),
		filepath.Join(root, "web", "templates", "partials", "article-form.html"),
		filepath.Join(root, "web", "templates", "partials", "course-toc-manage.html"),
		filepath.Join(root, "web", "templates", "partials", "course-reader.html"),
		filepath.Join(root, "web", "templates", "partials", "category-fields-manage.html"),
		filepath.Join(root, "web", "templates", "partials", "category-fields-admin.html"),
		filepath.Join(root, "web", "templates", "partials", "category-form-fields.html"),
		filepath.Join(root, "web", "templates", "pages", "settings-sync.html"),
		filepath.Join(root, "web", "templates", "partials", "sync-status-and-logs.html"),
		filepath.Join(root, "web", "templates", "partials", "revision-hub.html"),
		filepath.Join(root, "web", "templates", "partials", "subject-manage.html"),
		filepath.Join(root, "web", "templates", "partials", "card-manage.html"),
		filepath.Join(root, "web", "templates", "partials", "revision-player.html"),
		filepath.Join(root, "web", "templates", "partials", "card-step.html"),
		filepath.Join(root, "web", "templates", "partials", "shopping-active.html"),
		filepath.Join(root, "web", "templates", "partials", "shopping-items-fragment.html"),
		filepath.Join(root, "web", "templates", "partials", "shopping-history.html"),
		filepath.Join(root, "web", "templates", "partials", "shopping-history-detail.html"),
		filepath.Join(root, "web", "templates", "components", "file-uploader.html"),
		filepath.Join(root, "web", "templates", "components", "pdf-viewer.html"),
		filepath.Join(root, "web", "templates", "components", "image-gallery.html"),
		filepath.Join(root, "web", "templates", "components", "image-picker.html"),
		filepath.Join(root, "web", "templates", "components", "audio-clip.html"),
		filepath.Join(root, "web", "templates", "components", "org-breadcrumb.html"),
		filepath.Join(root, "web", "templates", "partials", "documents-pdf-content.html"),
		filepath.Join(root, "web", "templates", "partials", "documents-images-content.html"),
		filepath.Join(root, "web", "templates", "partials", "documents-gallery-detail.html"),
		filepath.Join(root, "web", "templates", "partials", "documents-audio-content.html"),
		filepath.Join(root, "web", "templates", "partials", "sidebar.html"),
		filepath.Join(root, "web", "templates", "partials", "command-palette.html"),
		filepath.Join(root, "web", "templates", "partials", "secondary-nav-music.html"),
		filepath.Join(root, "web", "templates", "partials", "music-topic-detail.html"),
		filepath.Join(root, "web", "templates", "pages", "login.html"),
		filepath.Join(root, "web", "templates", "pages", "unauthorized_device.html"),
	}, nil
}

func StaticDir() (string, error) {
	root, err := ProjectRoot()
	if err != nil {
		return "", err
	}

	return filepath.Join(root, "web", "static"), nil
}
