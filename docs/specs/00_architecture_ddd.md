# Spécification Technique : Architecture Globale Hexagonale & Domain-Driven Design (DDD)

Fiche de référence de l'architecture transversale, des principes DDD et de l'organisation modulaire (`internal/`).

---

## 1. Objectif Architectural et Responsabilités

Adytum est structuré selon les principes de l'**Architecture Hexagonale (Ports & Adaptateurs)** et du **Domain-Driven Design (DDD)**. 

### Principes directeurs :
- **Indépendance du Domaine Métier** : Le cœur de domaine (`domain/`) ne dépend d'aucun framework, pilote de base de données, bibliothèque HTTP ou outil d'interface graphique.
- **Inversion des Dépendances** : Les couches d'infrastructure et d'accès aux données (`adapters/out/`) ainsi que les interfaces utilisateur (`adapters/in/`) dépendent des abstractions et interfaces définies par le domaine ou la couche application.
- **Modularité Étanche** : Le code est partitionné entre domaines métier autonomes (`internal/core/`) et services transversaux partagés (`internal/shared/`).
- **Parité des Adaptateurs Primaires** : Tout cas d'usage exposé via l'interface Web HTMX doit être accessible de manière équivalente depuis l'interface en ligne de commande TUI Bubble Tea.
- **Double Persistance Duale** : Chaque module persisté supporte nativement et conjointement PostgreSQL (serveur Hub) et SQLite (postes nomades Spokes).

---

## 2. Découpage Modulaire des Paquets (`internal/`)

```
internal/
├── core/                               # Domaines Métier Métier Cœurs
│   ├── agenda/                         # Gestion du temps, blocs temporels et plannings
│   ├── documents/                      # Documents binaires (Images, PDF, Audio, Albums)
│   ├── knowledge/                      # Base de connaissances, articles, cours & révisions
│   ├── practical/                      # Vie pratique du quotidien (Courses & Achats)
│   ├── projects/                       # Projets et gestion de tâches
│   └── sync/                           # Moteur de réplication décentralisée Hub & Spoke LWW
│
└── shared/                             # Infrastructure et Domaines Partagés
    ├── auth/                           # Contrôle d'accès machine & sessions éphémères
    ├── classification/                 # Types, Catégories hiérarchiques, Tags & Gabarits dynamiques
    ├── contacts/                       # Carnet d'adresses et personnes
    ├── identity/                       # Gestion hiérarchique des organisations et typologies
    ├── postgres/                       # Initialisation du pool et helpers PostgreSQL
    ├── sqlite/                         # Initialisation, pragmas WAL et helpers SQLite
    └── ui/                             # Thème Lip Gloss, styles ANSI et navigation TUI
```

---

## 3. Organisation Interne d'un Module Hexagonal

Chaque module (qu'il soit dans `internal/core/` ou `internal/shared/`) respecte rigoureusement la décomposition suivante :

```
<module>/
├── domain/                             # 1. CŒUR DU DOMAINE (Entités Pures)
│   ├── *.go                            # Structs, Value Objects, Enums, Méthodes Validate()
│   ├── repository.go                   # Interfaces des contrats de persistance
│   └── *_test.go                       # Tests unitaires purs (sans I/O, mocks ni DB)
│
├── application/                        # 2. COUCHE APPLICATION (Orchestration & Use Cases)
│   ├── service.go                      # Logique applicative, propagation de context.Context
│   └── service_test.go                 # Tests unitaires applicatifs (avec mocks in-memory)
│
└── adapters/                           # 3. PORTS & ADAPTATEURS (Infrastructure & I/O)
    ├── in/                             # Adaptateurs Primaires (Driving / Entrées)
    │   ├── web/                        # Handlers net/http, templates HTML, fragments HTMX
    │   └── tui/                        # Modèles Bubble Tea, Keymaps, composants Lip Gloss
    │
    └── out/                            # Adaptateurs Secondaires (Driven / Sorties)
        ├── postgres/                   # Repositories SQL pgx, Ensure*Schema, requêtes PostgreSQL
        ├── sqlite/                     # Repositories modernc.org/sqlite, requêtes SQLite
        └── storage/                    # (Optionnel) Système de fichiers, API externes, clients HTTP
```

---

## 4. Règles de Flux et Responsabilités des Couches

### 4.1 Couche Domaine (`domain/`)
- **Strictement pure** : N'importe que la bibliothèque standard de Go (`context`, `errors`, `time`, `strings`, `regexp`).
- Porte la vérité métier : les structures d'entités, les invariants, la validation (`Validate() error`) et les erreurs sentinelles (`ErrNotFound`, etc.).
- Définit les interfaces des repositories (contrats de persistance).

### 4.2 Couche Application (`application/`)
- Orchestre les flux métiers et coordonne les entités de domaine avec les repositories.
- Reçoit et transmet systématiquement le `context.Context` pour la gestion des annulations et timeouts.
- Enrichit les erreurs avec le contexte d'exécution (ex. `fmt.Errorf("task service update: %w", err)`).
- Ne dépend ni de `net/http`, ni de `tea.Model`, ni du SQL.

### 4.3 Adaptateurs d'Entrée (`adapters/in/`)
- **Web (`adapters/in/web`)** : Utilise le routeur natif Go (`http.ServeMux`), extrait les paramètres d'URL (`r.PathValue`), analyse les formulaires, orchestre les statuts HTTP (200, 303, 400, 404, 500) et sélectionne les templates de vue.
- **TUI (`adapters/in/tui`)** : Implémente le cycle de vie Bubble Tea (`Init`, `Update`, `View`) et satisfait le contrat unifié du shell Adytum (`SetSize`, `Shortcuts`, `StatusMsg`, `IsTyping`, `Reload`).

### 4.4 Adaptateurs de Sortie (`adapters/out/`)
- Implémente les interfaces de repositories définies par le domaine.
- Mappe les colonnes SQL sur les champs de structures Go (`Scan`).
- Traduit les absences de lignes (`sql.ErrNoRows`) en erreurs typées métier du domaine.
- Fournit une fonction idempotente `Ensure*Schema(ctx, db)` garantissant l'existence des tables et index au démarrage.

---

## 5. Invariants et Conventions Transversales

1. **Règle d'Inversion des Dépendances** :
   - `adapters` dépend de `application` et `domain`.
   - `application` dépend de `domain`.
   - `domain` ne dépend de PERSONNE.

2. **Parité Duale PostgreSQL / SQLite** :
   - Tout module persisté doit fournir ses adaptateurs `adapters/out/postgres` ET `adapters/out/sqlite`.
   - Les tests unitaires de persistance doivent valider les deux moteurs (`go-sqlmock` pour Postgres, `:memory:` pour SQLite).

3. **Validation Précoce** :
   - La validation des données saisies s'exécute en priorité dans les entités de domaine (`domain.Validate()`) avant toute tentative d'écriture en base de données.

---

## 6. Module Identity & Fil d'Ariane Hiérarchique (`OrgBreadcrumb`)

Le module `internal/shared/identity` gère la modélisation organisationnelle hiérarchique et typologique (Société, Filiale, Département, Équipe, Autre) :

- **Domaine** (`domain/organization.go`) :
  - Structure `Organization` avec `parent_id` auto-référencé et champ `Breadcrumb OrgBreadcrumb`.
  - Type `OrgBreadcrumb []OrgBreadcrumbItem` avec méthode utilitaire `.String()` produisant `Racine > Parent > Courant`.
  - Méthode `GetBreadcrumb(ctx context.Context, orgID string) (OrgBreadcrumb, error)` sur `OrganizationRepository`.
- **Persistance** (`adapters/out/postgres` et `adapters/out/sqlite`) :
  - Résolution du chemin hiérarchique ascendant par CTE récursive (`WITH RECURSIVE`) avec exclusion des entités supprimées (`deleted_at IS NULL`) et ordonnancement `ORDER BY depth DESC`.
- **Application** (`application/organization_service.go`) :
  - `GetBreadcrumb(ctx, id)` et `ListOrganizationsForSelect(ctx)` fournissant la hiérarchie complète sous forme textuelle pour les formulaires.
- **Typologie Hiérarchique des Organisations** :
  - Les types d'organisations sont structurés selon des niveaux hiérarchiques formels :
    1. **Niveau 1 (Racine / Sommet)** : **Administration** (`ADMINISTRATION`) et **Entreprise** (`COMPANY` / `ENTREPRISE`) au même niveau hiérarchique.
    2. **Niveau 2** : **Pôle** (`POLE` / rétrocompatibilité `SUBSIDIARY`).
    3. **Niveau 3** : **Service** (`SERVICE` / rétrocompatibilité `DEPARTMENT`).
    4. **Niveau 4** : **Équipe** (`TEAM` / `EQUIPE`).
  - Méthodes du domaine associées : `HierarchicalTypes()`, `HierarchyLevel() int`, `HierarchyLevelName() string`, `DisplayLabel() string`, `BadgeClass() string`.
  - Ordonnancement systématique dans les listes de sélection (`organization-form.html`, `organization-edit-form.html`) et badges visuels distincts dans les tableaux et fiches détaillées.

---

## 7. Vues Listes et Filtrage Dynamique HTMX

Afin de fluidifier la navigation sans rechargement lourd de page, les vues listes intègrent des filtres contextuels sous forme de menus déroulants (`<select>`) communicant via HTMX :

1. **Tâches (`internal/core/projects`)** :
   - **Filtre par Projet** : Menu déroulant intégré dans `web/templates/partials/task-list.html`.
   - **Route** : `GET /tasks?project_id=<id>`.
   - **Comportement HTMX** : Requête partielle `hx-get="/tasks"`, `hx-target="#task-list"`, `hx-swap="outerHTML"`, `hx-push-url="true"`.
   - **Comportement Serveur** : Si `project_id > 0`, appel de `h.tasks.ListByProject(ctx, pid)` ; sinon `h.tasks.List(ctx)`. Détection `isHTMXRequest(r)` pour renvoyer uniquement le fragment `task-list`.

2. **Personnes (`internal/shared/contacts`)** :
   - **Filtre par Organisation** : Menu déroulant intégré dans `web/templates/partials/person-list.html` affichant le fil d'Ariane hiérarchique de chaque organisation (`ListOrganizationsForSelect`).
   - **Route** : `GET /persons?organization_id=<id>`.
   - **Comportement HTMX** : Requête partielle `hx-get="/persons"`, `hx-target="#person-list"`, `hx-swap="outerHTML"`, `hx-push-url="true"`.
   - **Comportement Serveur** : Si `organization_id != ""`, appel de `h.persons.ListByOrganization(ctx, orgID)` ; sinon `h.persons.List(ctx)`. Détection `isHTMXRequest(r)` pour renvoyer le fragment `person-list`.
   - **Allègement de la vue liste** : La colonne de l'adresse postale a été retirée du tableau récapitulatif `person-list.html` au profit d'un affichage aéré (Contact, Organisation avec badge breadcrumb, Coordonnées email/tél, Actions). L'adresse postale complète demeure persistée en base et administrable dans les formulaires d'édition et de création (`person-form.html`, `person-edit-form.html`).

---

## 8. Parcours & Historique Temporel des Affiliations

Afin de retracer fidèlement le parcours d'une personne à travers différentes organisations dans le temps :

- **Modèle relationnel (`person_organizations`)** :
  - Clé primaire textuelle UUID `id TEXT PRIMARY KEY`.
  - Clés étrangères `person_id` (BIGINT/INTEGER) et `organization_id` (TEXT) avec `ON DELETE CASCADE`.
  - Attributs temporels et descriptifs : `role_or_title`, `context_notes`, `start_date`, `end_date`, `is_current`, `deleted_at`.
- **Règles métier & Synchronisation** :
  - `AddAffiliation(ctx, aff, endPrevious)` : si `endPrevious` et `is_current` sont activés, clôture automatiquement la précédente affiliation active (fixe `is_current = false` et `end_date`).
  - Synchronise automatiquement le champ direct `persons.organization_id` avec l'affiliation active courante.
- **Expérience Web & HTMX** :
  - **Fiche Personne (`/persons/{id}`)** : En-tête avec organisation active résolue par fil d'Ariane (`/identity/organizations/{id}/breadcrumb`), timeline chronologique des affiliations (`person-affiliations-fragment.html`), bouton pour clôturer l'affiliation active. Le formulaire d'affiliation est masqué par défaut et accessible via le bouton d'action **"Associer"** dans l'en-tête (aux côtés de "Modifier" et "Supprimer").
  - **Fiche Organisation (`/organizations/{id}`)** : En-tête avec fil d'Ariane hiérarchique récursif, panneau des collaborateurs (`org-members-fragment.html`) avec bascule instantanée HTMX ("Membres actuels" / "Historique complet").
  - **Résolution hiérarchique récursive des membres** : `GetMembersByOrganization` et `ListByOrganization` parcourent récursivement (`WITH RECURSIVE sub_orgs`) l'organisation cible et l'ensemble de ses sous-organisations (arborescence complète). Un badge "🏢 Structure / Équipe" précise le rattachement direct lorsqu'un membre provient d'une sous-organisation.
  - **Formulaire d'association à la demande** : Sur la fiche organisation comme sur la fiche personne, le formulaire d'association n'est plus affiché directement par défaut sur la page, mais accessible via le bouton **"Associer"** situé dans la barre d'actions de l'en-tête (aux côtés des boutons "Modifier" et "Supprimer"), avec bouton d'annulation repliable.

---

## 9. Agenda & Interaction Calendrier (Création par Clic, Quarts d'Heure, Drag & Drop)

- **Composant Calendrier (`timeblock-calendar.html`)** :
  - Intégration FullCalendar v6 avec activation du mode interactif (`editable: true`, `eventResizableFromStart: true`, `selectable: true`).
  - **Granularité horaire** : Grille configurée avec `slotDuration: '00:30:00'` (lignes de 30 minutes) et `slotLabelInterval: '01:00:00'` (étiquettes sur l'axe gauche affichant uniquement les heures pleines), avec `snapDuration: '00:15:00'` pour conserver la précision de saisie et de manipulation par quart d'heure.
  - **Création dynamique par clic / double-clic (`dateClick`)** : Clic sur une cellule vide de la grille pour ouvrir dynamiquement le formulaire pré-rempli via HTMX dans une modale (`#calendar-modal`). L'URL `/agenda/events/new?start=...` (ou `/timeblocks/new?start=...`) transmet la date et l'horaire de début cliqués.
  - **Édition directe par clic sur un créneau (`eventClick`)** : Clic sur un événement pour ouvrir sa modale d'édition (`/timeblocks/{id}/edit`) sans rechargement de page.
  - Déplacement de créneau horaire / changement de date (`eventDrop`) et ajustement direct de la durée (`eventResize`).
  - Tolérance réseau et intégrité UX : réinitialisation automatique de la position du créneau (`info.revert()`) en cas de rejet serveur ou d'incident réseau, avec notification toast d'état.
- **Formulaires & Saisie par quart d'heure (`timeblock-form.html`, `timeblock-edit-form.html`)** :
  - Champs `input[type="datetime-local"]` configurés avec `step="900"` (15 minutes), contraignant la molette et les sélecteurs natifs du navigateur aux quarts d'heure.
  - Largeur calibrée (`max-w-[280px]`) pour s'aligner visuellement sur la largeur du calendrier déroulant natif, avec fond subtil (`bg-slate-50/80`) et déclenchement automatique au clic (`showPicker()`).
  - Bouton "Annuler" adaptatif : ferme proprement la modale si ouvert depuis l'agenda, ou redirige vers `/timeblocks` si affiché en page dédiée.
- **API & Persistance (`internal/core/agenda`)** :
  - **Règles métier & Arrondi (`timeblock_service.go`)** : Fonctions `RoundToQuarter(t)` et `IsQuarterAligned(t)`. Les créneaux horaires réguliers (non-journée entière) sont automatiquement ajustés et alignés sur les tranches de 15 minutes lors de `Create` et `Update`.
  - **Routage & HTMX (`internal/core/agenda/adapters/in/web/handler.go`)** :
    - Route `GET /agenda/events/new` (alias de `/timeblocks/new`) renvoyant le fragment partiel `timeblock-form` sous requête `HX-Request: true`.
    - Détection de la provenance `/agenda` (via en-tête `Referer`) pour rediriger automatiquement (`HX-Redirect: /agenda` ou `303 See Other`) après création, mise à jour ou suppression.
  - Endpoint `POST /api/timeblocks/{id}/move` (et `PATCH /api/timeblocks/{id}`) recevant `{ "start": "...", "end": "...", "allDay": bool }`.

---

## 10. Éditeur WYSIWYG Universel TipTap & Intégration HTMX

L'éditeur riche visuel TipTap 2 est centralisé et généralisé à l'ensemble des formulaires de l'application via un module JavaScript partagé (`web/static/js/editor.js`) :

- **Script partagé & Import modulaire (`web/static/js/editor.js`)** :
  - Inclus une seule fois dans le layout maître `base.html` via `<script type="module" src="/static/js/editor.js"></script>`.
  - Embarque toutes les extensions nécessaires : `StarterKit`, `TextStyle`, `Color`, `CodeBlockLowlight` (`lowlight`), `Table` (`resizable: true`, `TableRow`, `TableHeader`, `TableCell` étendu avec attribut `backgroundColor`), et `tiptap-markdown`.
  - Expose globalement les fonctions d'initialisation : `window.initWysiwygEditor(element)` et `window.autoInitWysiwygEditors(root)`.
- **Détection & Transformation automatique** :
  - Tout élément `<textarea class="wysiwyg-editor">`, `<textarea data-editor>` ou conteneur `[data-wysiwyg-editor]` est automatiquement converti en éditeur TipTap avec barre d'outils responsive (mise en forme, couleurs, blocs de code multi-langages, gestion avancée des tableaux, calculs de formules, bascule source).
  - La valeur initiale du textarea est chargée dans TipTap, et le textarea d'origine est masqué avec conservation de son identifiant et de son attribut `name`.
- **Synchronisation bidirectionnelle & Cycle de vie HTMX** :
  - À chaque frappe (`onUpdate`), la sérialisation Markdown est injectée dans le `<textarea>` sous-jacent et un événement DOM `input` est déclenché.
  - Interception des événements de soumission classique `submit` et HTMX `htmx:configRequest` sur le `<form>` englobant pour garantir une synchronisation préalable au transit réseau (`hx-post` / `hx-put`).
  - Détection automatique sur chargement de page (`DOMContentLoaded`), injection HTMX (`htmx.onLoad`, `htmx:afterSwap`), et destruction propre des instances ProseMirror lors du démontage DOM (`htmx:beforeCleanupElement`).

---

## 11. Composant de Mise en Page Universel 2 Colonnes (`.split-layout-*`)

Afin d'uniformiser l'expérience utilisateur et d'offrir une ergonomie "Master-Detail" cohérente et aérée sur les écrans larges ($x + x + y = 1600\text{px}$), le composant CSS `.split-layout-*` (`web/static/styles.css`) standardise la découpe verticale en 2 colonnes :

- **Architecture visuelle & Proportions** :
  - **Largeur conteneur standardisée (`.default-layout-width`, `.split-layout-width`, `.agenda-layout-width`)** : Largeur maximale portée à $1600\text{px}$ ($100\text{rem}$ / `calc(80rem + 320px)`), standardisée comme largeur de vue par défaut pour l'ensemble du backoffice (Agenda avec vues semaine/mois/jour, Connaissances, Formulaires, Dashboard).
  - **Colonne de gauche / Sidebar (`.split-layout-sidebar`)** : Largeur fixe de $x = 320\text{px}$ (`flex: 0 0 320px`), habillée d'un fond dégradé bleu ciel (`#f0f9ff` vers `#e0f2fe`) avec bordure droite (`#bae6fd`). Elle regroupe les informations génériques, métadonnées, navigation ou profil.
  - **Zone principale droite (`.split-layout-main`)** : Espace étendu prenant le reste de la largeur disponible ($x + y \approx 1280\text{px}$, `flex: 1 1 0%`), avec fond blanc ou neutre, optimisé pour les contenus volumineux et éditeurs.
- **Modes d'utilisation (`.is-form` vs `.is-view`)** :
  - **Mode Formulaire / Édition (`.split-layout-container.is-form`)** : Hauteur fixe calculée `calc(100vh - 8.5rem)` avec zone de saisie principale (éditeur WYSIWYG / Markdown textarea) étirée à 100% sans ascenseur global de page. Appliqué aux formulaires de notes (`knowledge-form.html`, `knowledge-edit-form.html`, alias `.split-form-*`).
  - **Mode Consultation / Visualisation (`.split-layout-container.is-view`)** : Hauteur minimale `min-height: calc(100vh - 8rem)` et ascenseurs indépendants sur chaque volet (`overflow-y: auto`).
- **Cas d'application transversaux** :
  1. **Agenda & Calendrier (`timeblock-calendar.html`)** : Affichage pleine largeur $1600\text{px}$ permettant une visibilité maximale et un confort optimal pour les créneaux horaires en vues Jour, Semaine et Mois.
  2. **Prise de notes & fiches** : Volet gauche pour le titre, statut, catégorie, tags et attributs dynamiques ; volet droit pour l'éditeur plein écran.
  3. **Lecteur de livre / Connaissances (`knowledge-reader.html`)** : Volet gauche pour le livre, titre de chapitre et arborescence du sommaire (TOC cliquable) ; volet droit pour le fil d'Ariane, badges, contenu Markdown stylisé (`.knowledge-content`) et pagination séquentielle.
  4. **Fiche Personne (`person-detail.html`)** : Volet gauche pour l'identité, avatar, coordonnées (email, tél, anniversaire, adresse postale), organisation active et boutons d'action ; volet droit pour la section unique **Parcours** (timeline des affiliations organisationnelles et historique des affectations).

