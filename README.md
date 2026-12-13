# Adytum

Application Go monolithique moderne offrant une interface **Web HTML/HTMX (Tailwind CSS)**, avec persistance **PostgreSQL** ou **SQLite** et synchronisation bidirectionnelle automatique Last-Write-Wins (LWW).

---

## 🏛 Architecture & Structure du Code

L'application respecte les principes du **Domain-Driven Design (DDD)** et de l'**Architecture Hexagonale (Ports & Adapters)** :

- `cmd/web` : Point d'entrée de l'application Web.
- `internal/core/` : Modules métier cœurs :
  - `agenda/` : Blocks de temps, événements et affectation de personnes.
  - `documents/` : Documents, variants d'images, galeries photos, pistes audio & albums de musique, pièces jointes.
  - `knowledge/` : Fiches de connaissances, spécifications, cours, hiérarchie de chapitres, révisions & flashcards.
  - `practical/` : Gestion des courses (articles, sessions de courses actives & archivées).
  - `projects/` : Projets et tâches associées.
  - `sync/` : Moteur de synchronisation bidirectionnelle LWW entre instances SQLite/PostgreSQL.
- `internal/shared/` : Composants et modules partagés :
  - `classification/` : Métadonnées génériques (Types, Catégories, Tags, Champs personnalisés de catégorie).
  - `contacts/` : Carnet de contacts : Personnes et Organisations (entreprises, équipes, groupes).
  - `postgres/` & `sqlite/` : Adaptateurs de persistance SQL.
- `internal/app/` : Bootstrap de l'application web HTTP, routage et orchestration.
- `internal/view/` : Rendu des templates HTML.
- `web/templates/` & `web/static/` : Views HTML/HTMX et fichiers statiques.
- `docs/` : Documentation d'architecture et diagrammes UML/PlantUML.

---

## 🎯 Navigation & Modules Fonctionnels

L'application Web est structurée autour de 4 piliers principaux :

| Pilier | Domaine | Fonctionnalités |
|---|---|---|
| **Organisation** | Agenda, Projets, Tâches, Personnes | Inscription d'événements, gestion de projets, suivi des tâches et annuaire des personnes. |
| **Connaissances** | Fiches & Révisions | Base de connaissances (articles, cours, chapitres) et fiches de révision / flashcards. |
| **Pratique** | Courses & Achats | Catalogue d'articles, liste de courses active (cochage en direct) et historique des sessions. |
| **Paramètres** | Métadonnées & Sync | Configuration des types, catégories, tags génériques et état de la synchronisation. |

---

## 🚀 Démarrage Rapide

### 1. Configuration Locale

Créer le fichier d'environnement local :

```bash
cp .env.example .env
```

### 2. Base de Données PostgreSQL (Podman / Docker)

Lancer PostgreSQL en local :

```bash
./scripts/start-postgres.sh
```

### 3. Lancer l'Application Web

```bash
go run ./cmd/web
```

Puis ouvrir dans un navigateur : [http://localhost:8080](http://localhost:8080)

---

## ⚙️ Configuration & Variables d'Environnement

L'application charge le fichier `.env.dev` via `godotenv`. Les variables de processus ont la priorité sur les fichiers `.env.dev`.

| Variable | Valeur par défaut | Description |
|---|---|---|
| `ADYTUM_ADDR` | `:8080` | Adresse d'écoute du serveur Web |
| `POSTGRES_HOST` | `localhost` | Hôte de la base de données PostgreSQL |
| `POSTGRES_PORT` | `5432` | Port PostgreSQL |
| `POSTGRES_USER` | `adytum` | Utilisateur PostgreSQL |
| `POSTGRES_PASSWORD` | `adytum` | Mot de passe PostgreSQL |
| `POSTGRES_DB` | `adytum` | Nom de la base de données PostgreSQL |
| `POSTGRES_SSLMODE` | `disable` | Mode SSL pour la connexion PostgreSQL |
| `DATABASE_URL` | *(Optionnel)* | DSN PostgreSQL complet (écrase les variables individuelles) |

---

## 🧪 Tests & Validation

Exécuter la suite de tests unitaires et d'intégration :

```bash
./scripts/test.sh
```

Pour la couverture sans rapport de couverture HTML :

```bash
./scripts/test.sh --no-cover
```

---

## 📚 Documentation & Diagrammes UML

Les diagrammes de classes et entités-associations à jour se trouvent dans le répertoire `docs/diagrams/` :
- [class.puml](file:///data/devsecops/repository/build/Bruno/apps/adytum/docs/diagrams/class.puml) : Diagramme de classes des entités du domaine DDD.
- [entites.puml](file:///data/devsecops/repository/build/Bruno/apps/adytum/docs/diagrams/entites.puml) : Diagramme Entité-Association (Schéma de Base de Données).
