# Adytum

Base de projet Go hybride avec rendu HTML via HTMX, une interface Tailwind et persistance PostgreSQL.

## Arborescence

- `cmd/web` : point d'entrée de l'application web
- `internal/app` : bootstrap HTTP, routes et orchestration
- `internal/config` : chargement de la configuration d'environnement
- `internal/domain` : entités métier et interfaces de repository (`task.go`, `person.go`)
- `internal/database` : implémentations PostgreSQL des repositories (`client.go`, `task_db.go`, `person_db.go`)
- `internal/services` : couche service orchestrant la logique métier (`task_service.go`, `person_service.go`)
- `internal/view` : chargement des templates et chemins utiles
- `web/templates` : templates HTML
- `web/static` : assets statiques éventuels
- `db/migrations` : schéma SQL de référence
- `scripts` : scripts de lancement locaux, dont PostgreSQL avec Podman

## Démarrage rapide

1. Créer le fichier de configuration locale :

```bash
cp .env.example .env
# Éditez .env si vous souhaitez changer les valeurs par défaut
```

2. Lancer PostgreSQL avec Podman :

```bash
./scripts/start-postgres.sh
# Le script lit automatiquement .env si présent
```

3. Démarrer l'application :

```bash
go run ./cmd/web
# L'application charge .env automatiquement en développement
```

4. Ouvrir :

```text
http://localhost:8080
```

## Gestion de la configuration

L'application utilise le package `godotenv` pour charger `.env` en développement.

| Priorité | Contexte |
|----------|----------|
| **Variables d'environnement du processus** | Production (ne sont jamais écrasées) |
| **Fichier `.env`** | Développement local |
| **Valeurs par défaut du code** | Repli final |

### Variables disponibles

| Variable | Défaut | Description |
|----------|--------|-------------|
| `ADYTUM_ADDR` | `:8080` | Adresse d'écoute HTTP |
| `POSTGRES_HOST` | `localhost` | Hôte PostgreSQL |
| `POSTGRES_PORT` | `5432` | Port PostgreSQL |
| `POSTGRES_USER` | `adytum` | Utilisateur PostgreSQL |
| `POSTGRES_PASSWORD` | `adytum` | Mot de passe PostgreSQL |
| `POSTGRES_DB` | `adytum` | Base de données PostgreSQL |
| `POSTGRES_SSLMODE` | `disable` | Mode SSL PostgreSQL |
| `DATABASE_URL` | *(construit depuis les vars ci-dessus)* | DSN complet – écrase les vars individuelles si défini |

> En production, positionnez directement ces variables dans votre environnement d'exécution (systemd, Kubernetes, etc.) sans fournir de fichier `.env`.

## Notes

L’interface utilise Tailwind via le CDN dans `web/templates/layout.html`, donc aucun pipeline front n’est requis pour démarrer le projet.

Le schéma des tables `tasks` et `persons` est créé automatiquement au démarrage. Le fichier `db/migrations/001_init.sql` sert de référence conventionnelle et peut être repris par un outil de migration si vous en ajoutez un plus tard.

