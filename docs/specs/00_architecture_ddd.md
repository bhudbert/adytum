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
- **Web & HTMX** (`adapters/in/web`) :
  - Endpoint `GET /identity/organizations/{id}/breadcrumb` (avec alias `/organizations/{id}/breadcrumb` et query param `organization_id`).
  - Composant partiel `web/templates/components/org-breadcrumb.html` affichant séparateurs chevrons et mini-badges typologiques.
  - Rafraîchissement dynamique HTMX sur sélection `<select name="organization_id">` et injection progressive sur les fiches de contacts.

