package app

import (
	"fmt"
	"net/http"
	"strings"

	knowledgeapp "adytum/internal/core/knowledge/application"
	knowledgedomain "adytum/internal/core/knowledge/domain"
	notesapp "adytum/internal/core/notes/application"
	projectsapp "adytum/internal/core/projects/application"
	classificationapp "adytum/internal/shared/classification/application"
	contactsapp "adytum/internal/shared/contacts/application"
	identityapp "adytum/internal/shared/identity/application"
	"adytum/internal/view"
)

const maxSearchItemsPerGroup = 5

type searchResultItem struct {
	Title    string
	Subtitle string
	Badge    string
	URL      string
	UseHTMX  bool
}

type searchResultGroup struct {
	Label string
	Items []searchResultItem
}

type commandPaletteData struct {
	Query      string
	Groups     []searchResultGroup
	TotalCount int
}

func defaultQuickNavGroups() []searchResultGroup {
	return []searchResultGroup{
		{
			Label: "Navigation rapide",
			Items: []searchResultItem{
				{Title: "Tableau de bord", Subtitle: "Vue d'ensemble", Badge: "Page", URL: "/"},
				{Title: "Agenda", Subtitle: "Créneaux & événements", Badge: "Organisation", URL: "/agenda"},
				{Title: "Tâches", Subtitle: "Liste des tâches", Badge: "Organisation", URL: "/tasks"},
				{Title: "Projets", Subtitle: "Suivi des projets", Badge: "Organisation", URL: "/projects"},
				{Title: "Personnes", Subtitle: "Carnet de contacts", Badge: "Organisation", URL: "/persons"},
				{Title: "Organisations", Subtitle: "Structures & membres", Badge: "Organisation", URL: "/identity/organizations"},
				{Title: "Notes", Subtitle: "Bloc-notes & articles", Badge: "Notes", URL: "/notes"},
				{Title: "Connaissances", Subtitle: "Domaines, manuels & fiches de révision", Badge: "Savoirs", URL: "/knowledge/books"},
				{Title: "Courses", Subtitle: "Liste active", Badge: "Pratique", URL: "/practical/shopping"},
				{Title: "Catégories", Subtitle: "Taxonomie hiérarchique", Badge: "Paramètres", URL: "/metadata/categories"},
				{Title: "Types", Subtitle: "Typologie des entités", Badge: "Paramètres", URL: "/metadata/types"},
				{Title: "Tags", Subtitle: "Étiquettes transversales", Badge: "Paramètres", URL: "/metadata/tags"},
				{Title: "Synchronisation", Subtitle: "État & historique", Badge: "Paramètres", URL: "/settings/sync"},
			},
		},
	}
}

func newSearchHandler(
	renderer *view.Renderer,
	knowledgeService *knowledgeapp.KnowledgeService,
	notesService *notesapp.KnowledgeService,
	projectService *projectsapp.ProjectService,
	taskService *projectsapp.TaskService,
	personService *contactsapp.PersonService,
	identityOrgService *identityapp.OrganizationService,
	metadataCategoryService *classificationapp.MetadataCategoryService,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		rawQuery := strings.TrimSpace(r.URL.Query().Get("q"))
		q := strings.ToLower(rawQuery)

		data := commandPaletteData{
			Query: rawQuery,
		}

		if q == "" {
			data.Groups = defaultQuickNavGroups()
			for _, g := range data.Groups {
				data.TotalCount += len(g.Items)
			}
			if err := renderer.Render(w, "command-palette-results", data); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}

		var groups []searchResultGroup

		// 1. Connaissances (Manuels, Chapitres & Pages)
		if knowledgeService != nil {
			if entries, err := knowledgeService.ListFiltered(ctx, knowledgedomain.EntryFilter{}); err == nil {
				var items []searchResultItem
				for _, e := range entries {
					if len(items) >= maxSearchItemsPerGroup {
						break
					}
					if !matchesQuery(q, e.Title, e.Summary, e.ContentMarkdown) {
						continue
					}
					url := ""
					badge := string(e.EntryType)
					if e.EntryType == knowledgedomain.EntryTypeBook {
						url = "/knowledge/books/" + e.ID + "/read"
						badge = "Manuel"
					} else {
						bookID, err := knowledgeService.GetBookIDForEntry(ctx, e.ID)
						if err != nil || bookID == "" {
							continue
						}
						url = "/knowledge/books/" + bookID + "/read/" + e.ID
						if e.EntryType == knowledgedomain.EntryTypeChapter {
							badge = "Chapitre"
						} else {
							badge = "Page"
						}
					}
					subtitle := e.DomainName
					if subtitle == "" {
						subtitle = e.CategoryName
					}
					items = append(items, searchResultItem{
						Title:    e.Title,
						Subtitle: subtitle,
						Badge:    badge,
						URL:      url,
						UseHTMX:  true,
					})
				}
				if len(items) > 0 {
					groups = append(groups, searchResultGroup{Label: "Connaissances", Items: items})
				}
			}
		}

		// 2. Notes
		if notesService != nil {
			if entries, err := notesService.ListEntries(ctx); err == nil {
				var items []searchResultItem
				for _, e := range entries {
					if len(items) >= maxSearchItemsPerGroup {
						break
					}
					if !matchesQuery(q, e.Title, e.Summary, e.ContentMarkdown) {
						continue
					}
					items = append(items, searchResultItem{
						Title:    e.Title,
						Subtitle: e.CategoryName,
						Badge:    "Note",
						URL:      fmt.Sprintf("/notes/%d", e.ID),
					})
				}
				if len(items) > 0 {
					groups = append(groups, searchResultGroup{Label: "Notes", Items: items})
				}
			}
		}

		// 3. Projets
		if projectService != nil {
			if projects, err := projectService.List(ctx); err == nil {
				var items []searchResultItem
				for _, p := range projects {
					if len(items) >= maxSearchItemsPerGroup {
						break
					}
					if !matchesQuery(q, p.Name, p.Description) {
						continue
					}
					items = append(items, searchResultItem{
						Title:    p.Name,
						Subtitle: p.Description,
						Badge:    "Projet",
						URL:      fmt.Sprintf("/projects/%d", p.ID),
					})
				}
				if len(items) > 0 {
					groups = append(groups, searchResultGroup{Label: "Projets", Items: items})
				}
			}
		}

		// 4. Tâches
		if taskService != nil {
			if tasks, err := taskService.List(ctx); err == nil {
				var items []searchResultItem
				for _, t := range tasks {
					if len(items) >= maxSearchItemsPerGroup {
						break
					}
					if !matchesQuery(q, t.Title) {
						continue
					}
					items = append(items, searchResultItem{
						Title: t.Title,
						Badge: "Tâche",
						URL:   fmt.Sprintf("/tasks/%d/edit", t.ID),
					})
				}
				if len(items) > 0 {
					groups = append(groups, searchResultGroup{Label: "Tâches", Items: items})
				}
			}
		}

		// 5. Personnes & Organisations
		var contactItems []searchResultItem
		if personService != nil {
			if persons, err := personService.List(ctx); err == nil {
				for _, p := range persons {
					if len(contactItems) >= maxSearchItemsPerGroup {
						break
					}
					fullName := strings.TrimSpace(p.FirstName + " " + p.LastName)
					if !matchesQuery(q, fullName, p.NickName, p.Email) {
						continue
					}
					contactItems = append(contactItems, searchResultItem{
						Title:    fullName,
						Subtitle: p.Email,
						Badge:    "Personne",
						URL:      fmt.Sprintf("/persons/%d", p.ID),
					})
				}
			}
		}
		if identityOrgService != nil {
			if orgs, err := identityOrgService.List(ctx); err == nil {
				for _, o := range orgs {
					if len(contactItems) >= maxSearchItemsPerGroup {
						break
					}
					if !matchesQuery(q, o.Name, o.Description) {
						continue
					}
					contactItems = append(contactItems, searchResultItem{
						Title:    o.Name,
						Subtitle: o.Description,
						Badge:    "Organisation",
						URL:      "/identity/organizations/" + o.ID,
					})
				}
			}
		}
		if len(contactItems) > 0 {
			groups = append(groups, searchResultGroup{Label: "Personnes & Organisations", Items: contactItems})
		}

		// 6. Catégories
		if metadataCategoryService != nil {
			if cats, err := metadataCategoryService.List(ctx); err == nil {
				var items []searchResultItem
				for _, c := range cats {
					if len(items) >= maxSearchItemsPerGroup {
						break
					}
					if !matchesQuery(q, c.Name, c.Description) {
						continue
					}
					items = append(items, searchResultItem{
						Title:    c.Name,
						Subtitle: c.Description,
						Badge:    "Catégorie",
						URL:      fmt.Sprintf("/metadata/categories/%d/edit", c.ID),
					})
				}
				if len(items) > 0 {
					groups = append(groups, searchResultGroup{Label: "Catégories", Items: items})
				}
			}
		}

		data.Groups = groups
		for _, g := range groups {
			data.TotalCount += len(g.Items)
		}

		if err := renderer.Render(w, "command-palette-results", data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func matchesQuery(lowerQuery string, fields ...string) bool {
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), lowerQuery) {
			return true
		}
	}
	return false
}
