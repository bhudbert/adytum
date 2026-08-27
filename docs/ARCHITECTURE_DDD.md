# Architecture DDD cible (`internal/`)

Ce document fixe l'arborescence cible demandee.

## Structure

- `core/`
  - `agenda/`
    - `domain/`
    - `application/`
    - `adapters/in/web/`
    - `adapters/in/api/`
    - `adapters/in/cli/`
    - `adapters/out/postgres/`
  - `projects/`
    - `domain/`
    - `application/`
    - `adapters/in/web/`
    - `adapters/in/api/`
    - `adapters/in/cli/`
    - `adapters/out/postgres/`

- `shared/`
  - `classification/`
    - `domain/`
    - `application/`
    - `adapters/in/web/`
    - `adapters/in/api/`
    - `adapters/in/cli/`
    - `adapters/out/postgres/`
  - `identity/`
    - `domain/`
    - `application/`
    - `adapters/in/web/`
    - `adapters/in/api/`
    - `adapters/in/cli/`
    - `adapters/out/postgres/`

## Regles de responsabilites

- `domain/`: entites, value objects, interfaces de repository, regles metier.
- `application/`: use-cases, orchestration, policies applicatives.
- `adapters/in/web/`: handlers HTTP pages/HTMX.
- `adapters/in/api/`: endpoints JSON (reserve pour plus tard).
- `adapters/in/cli/`: commandes terminal (reserve pour plus tard).
- `adapters/out/postgres/`: implementation SQL concrete des repositories.

## Migration progressive proposee

1. Deplacer le domaine `projects` + `tasks` vers `core/projects/domain`.
2. Deplacer `metadata*` vers `shared/classification/domain`.
3. Deplacer `person` vers `shared/identity/domain`.
4. Deplacer les services vers `application/` de chaque module.
5. Deplacer les repositories SQL vers `adapters/out/postgres/`.
6. Extraire les handlers de `internal/app/app.go` vers `adapters/in/web/`.

Pendant la migration, conserver des couches de compatibilite pour garder la compilation verte.

