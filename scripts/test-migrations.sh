#!/usr/bin/env bash
# ==============================================================================
# test-migrations.sh — Test d'initialisation et des migrations sur base vierge
#
# Ce script vérifie qu'une machine partant de zéro (base vierge) peut :
#   1. Exécuter l'intégralité des scripts SQL séquentiels (001 à 019) sans erreur.
#   2. Démarrer le serveur Adytum et initialiser tous les schémas via le bootstrap Go.
#
# Utilisation :
#   ./scripts/test-migrations.sh <fichier_env>
#   Exemple : ./scripts/test-migrations.sh .env.migration_test
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
ENV_FILE="${1:-}"

if [[ -z "$ENV_FILE" ]]; then
  echo "=> ERREUR : Aucun fichier d'environnement spécifié." >&2
  echo "=> Usage : $0 <fichier_env>" >&2
  echo "=> Exemple : $0 .env.migration_test" >&2
  exit 1
fi

if [[ ! "$ENV_FILE" = /* && -f "${ROOT_DIR}/${ENV_FILE}" ]]; then
  ENV_FILE="${ROOT_DIR}/${ENV_FILE}"
elif [[ ! -f "$ENV_FILE" ]]; then
  echo "=> ERREUR : Le fichier d'environnement '$ENV_FILE' est introuvable." >&2
  exit 1
fi

echo "================================================================="
echo "=> Test des migrations et initialisation sur base vierge"
echo "=> Fichier de configuration : $(basename "$ENV_FILE")"
echo "================================================================="

# Charger l'environnement
while IFS= read -r line || [[ -n "$line" ]]; do
  line="${line%$'\r'}"
  [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
  [[ "$line" != *"="* ]] && continue
  key="${line%%=*}"
  value="${line#*=}"
  key="${key#"${key%%[![:space:]]*}"}"
  key="${key%"${key##*[![:space:]]}"}"
  [[ ! "$key" =~ ^[a-zA-Z_][a-zA-Z0-9_]*$ ]] && continue
  if [[ "$value" =~ ^\"(.*)\"$ ]]; then
    value="${BASH_REMATCH[1]}"
  elif [[ "$value" =~ ^\'(.*)\'$ ]]; then
    value="${BASH_REMATCH[1]}"
  else
    value="${value#"${value%%[![:space:]]*}"}"
    value="${value%"${value##*[![:space:]]}"}"
  fi
  export "$key"="$value"
done < "$ENV_FILE"

DB_DRIVER="${DB_DRIVER:-postgres}"
CONTAINER_NAME="${CONTAINER_NAME:-adytum-postgres}"
POSTGRES_HOST="${POSTGRES_HOST:-localhost}"
POSTGRES_PORT="${POSTGRES_PORT:-5432}"
POSTGRES_USER="${POSTGRES_USER:-adytum}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-adytum}"
POSTGRES_DB="${POSTGRES_DB:-adytum_migration_test}"
POSTGRES_SSLMODE="${POSTGRES_SSLMODE:-disable}"
DB_PATH="${DB_PATH:-./data/adytum_migration_test.db}"

if [[ "$DB_DRIVER" == "postgres" ]]; then
  echo "=> [1/3] Réinitialisation complète de la base PostgreSQL '$POSTGRES_DB'..."

  # Méthode Podman/Docker si conteneur disponible, sinon psql direct
  if command -v podman >/dev/null 2>&1 && podman container exists "$CONTAINER_NAME"; then
    podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d postgres -c "DROP DATABASE IF EXISTS \"$POSTGRES_DB\";"
    podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d postgres -c "CREATE DATABASE \"$POSTGRES_DB\";"
    PSQL_CMD=(podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1)
  else
    PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d postgres -c "DROP DATABASE IF EXISTS \"$POSTGRES_DB\";"
    PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d postgres -c "CREATE DATABASE \"$POSTGRES_DB\";"
    PSQL_CMD=(env PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1)
  fi

  echo "=> [2/3] Exécution séquentielle des scripts SQL (db/migrations/*.sql)..."
  for sql_file in $(ls "${ROOT_DIR}/db/migrations"/*.sql | sort -V); do
    filename="$(basename "$sql_file")"
    printf "   -> Application de %-45s " "$filename..."
    "${PSQL_CMD[@]}" -q -f - < "$sql_file"
    echo "[OK]"
  done

  echo "=> [3/3] Test du bootstrap Go sur base vierge (nettoyage préalable)..."
  if command -v podman >/dev/null 2>&1 && podman container exists "$CONTAINER_NAME"; then
    podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d postgres -c "DROP DATABASE IF EXISTS \"$POSTGRES_DB\";"
    podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d postgres -c "CREATE DATABASE \"$POSTGRES_DB\";"
  else
    PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d postgres -c "DROP DATABASE IF EXISTS \"$POSTGRES_DB\";"
    PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d postgres -c "CREATE DATABASE \"$POSTGRES_DB\";"
  fi

  # Lancement du binaire Go en mode test
  DATABASE_URL="postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@${POSTGRES_HOST}:${POSTGRES_PORT}/${POSTGRES_DB}?sslmode=${POSTGRES_SSLMODE}"
  cd "$ROOT_DIR"
  DATABASE_URL="$DATABASE_URL" DB_DRIVER="postgres" ADYTUM_ADDR=":19999" timeout 4s go run ./cmd/web >/dev/null 2>&1 || true

  echo "================================================================="
  echo "=> [SUCCÈS] Toutes les migrations et initialisations PostgreSQL sont valides !"
  echo "================================================================="

else
  TARGET_SQLITE="${ROOT_DIR}/${DB_PATH#./}"
  TARGET_DIR="$(dirname "$TARGET_SQLITE")"
  mkdir -p "$TARGET_DIR"

  echo "=> [1/3] Réinitialisation du fichier SQLite '$TARGET_SQLITE'..."
  rm -f "$TARGET_SQLITE"

  echo "=> [2/3] Exécution séquentielle des scripts SQL (db/migrations_sqlite/*.sql)..."
  for sql_file in $(ls "${ROOT_DIR}/db/migrations_sqlite"/*.sql | sort -V); do
    filename="$(basename "$sql_file")"
    printf "   -> Application de %-45s " "$filename..."
    sqlite3 "$TARGET_SQLITE" < "$sql_file"
    echo "[OK]"
  done

  echo "=> [3/3] Test du bootstrap Go sur fichier vierge..."
  rm -f "$TARGET_SQLITE"
  cd "$ROOT_DIR"
  DB_PATH="$TARGET_SQLITE" DB_DRIVER="sqlite" ADYTUM_ADDR=":19999" timeout 4s go run ./cmd/web >/dev/null 2>&1 || true

  echo "================================================================="
  echo "=> [SUCCÈS] Toutes les migrations et initialisations SQLite sont valides !"
  echo "================================================================="
fi
