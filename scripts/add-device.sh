#!/usr/bin/env bash
set -euo pipefail

# ─────────────────────────────────────────────────────────────────────────────
# Adytum – Enrôlement d'une nouvelle machine autorisée (Device Whitelisting)
#
# Usage :
#   ./scripts/add-device.sh <fichier_env>                                (mode interactif pour l'appareil)
#   ./scripts/add-device.sh <fichier_env> "Nom de l'appareil"
#   ./scripts/add-device.sh <fichier_env> "Nom de l'appareil" "clé_secrète_optionnelle"
#   ./scripts/add-device.sh --env <fichier_env> [nom_appareil] [clé]
# ─────────────────────────────────────────────────────────────────────────────

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
ENV_FILE=""

echo "=================================================="
echo "=> Enrôlement d'un nouvel appareil (Adytum Auth)"
echo "=================================================="

# 1. Analyse des arguments (options .env, flags et positionnels)
POSITIONAL_ARGS=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    -e|--env|--env-file)
      ENV_FILE="$2"
      shift 2
      ;;
    --env=*|--env-file=*)
      ENV_FILE="${1#*=}"
      shift
      ;;
    --*)
      # Supporte les syntaxes comme --.env.prod ou --env.prod
      clean="${1#--}"
      if [[ -f "$clean" ]]; then
        ENV_FILE="$clean"
        shift
      elif [[ -f "${ROOT_DIR}/${clean}" ]]; then
        ENV_FILE="${ROOT_DIR}/${clean}"
        shift
      elif [[ -f "${ROOT_DIR}/.${clean}" ]]; then
        ENV_FILE="${ROOT_DIR}/.${clean}"
        shift
      else
        POSITIONAL_ARGS+=("$1")
        shift
      fi
      ;;
    *)
      if [[ -z "$ENV_FILE" && "$1" == *".env"* ]]; then
        ENV_FILE="$1"
        shift
      elif [[ -z "$ENV_FILE" && ${#POSITIONAL_ARGS[@]} -eq 0 ]]; then
        ENV_FILE="$1"
        shift
      else
        POSITIONAL_ARGS+=("$1")
        shift
      fi
      ;;
  esac
done

# Réassigner les arguments positionnels (nom appareil, clé optionnelle)
set -- "${POSITIONAL_ARGS[@]:-}"

# Vérifier qu'un fichier d'environnement a bien été fourni en argument
if [[ -z "$ENV_FILE" ]]; then
  echo "=> ERREUR : Aucun fichier d'environnement spécifié." >&2
  echo "=> Usage : $0 <fichier_env> [nom_appareil] [cle_secrete]" >&2
  echo "=> Exemple : $0 .env \"Mon Appareil\"" >&2
  echo "=>          $0 --env .env.rec" >&2
  exit 1
fi

# Normaliser le chemin du fichier .env et vérifier son existence
if [[ ! "$ENV_FILE" = /* && -f "${ROOT_DIR}/${ENV_FILE}" ]]; then
  ENV_FILE="${ROOT_DIR}/${ENV_FILE}"
elif [[ ! -f "$ENV_FILE" ]]; then
  echo "=> ERREUR : Le fichier d'environnement '$ENV_FILE' est introuvable." >&2
  exit 1
fi

# 2. Chargement des variables du fichier d'environnement
echo "=> Lecture de $(basename "$ENV_FILE") ($ENV_FILE)..."
while IFS= read -r line || [[ -n "$line" ]]; do
  [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
  key="${line%%=*}"
  value="${line#*=}"
  # Supprimer les guillemets et espaces éventuels
  key="$(echo "$key" | xargs)"
  value="${value%\"}"
  value="${value#\"}"
  value="${value%\'}"
  value="${value#\'}"
  export "$key"="$value"
done < "$ENV_FILE"

# Détection intelligente du driver de base de données (comme internal/config/config.go)
if [[ -z "${DB_DRIVER:-}" ]]; then
  if [[ -n "${DATABASE_URL:-}" || -n "${POSTGRES_PORT:-}" || -n "${POSTGRES_HOST:-}" || -n "${POSTGRES_DB:-}" || "${CONTAINER_NAME:-}" =~ postgres ]]; then
    DB_DRIVER="postgres"
  else
    DB_DRIVER="sqlite"
  fi
fi
echo "=> Moteur de base de données : ${DB_DRIVER}"

# 3. Paramètres de l'appareil
DEVICE_NAME="${1:-}"
DEVICE_KEY="${2:-}"

if [[ -z "$DEVICE_NAME" ]]; then
  read -rp "Nom de l'appareil (ex: Clockwork uConsole, Laptop 2) : " DEVICE_NAME
fi

if [[ -z "$DEVICE_NAME" ]]; then
  echo "=> ERREUR: Le nom de l'appareil est requis." >&2
  exit 1
fi

# Générer une clé aléatoire robuste si non fournie
if [[ -z "$DEVICE_KEY" ]]; then
  if command -v openssl >/dev/null 2>&1; then
    DEVICE_KEY="$(openssl rand -hex 24)"
  else
    DEVICE_KEY="$(head -c 32 /dev/urandom | tr -dc 'a-zA-Z0-9' | fold -w 32 | head -n 1)"
  fi
fi

# 4. Génération de l'UUID et du hash SHA-256
if [[ -f /proc/sys/kernel/random/uuid ]]; then
  DEVICE_ID="$(cat /proc/sys/kernel/random/uuid)"
elif command -v uuidgen >/dev/null 2>&1; then
  DEVICE_ID="$(uuidgen | tr '[:upper:]' '[:lower:]')"
elif command -v openssl >/dev/null 2>&1; then
  DEVICE_ID="$(openssl rand -hex 16)"
else
  DEVICE_ID="dev-$(date +%s%N)"
fi

if command -v sha256sum >/dev/null 2>&1; then
  DEVICE_KEY_HASH="$(echo -n "$DEVICE_KEY" | sha256sum | awk '{print $1}')"
elif command -v openssl >/dev/null 2>&1; then
  DEVICE_KEY_HASH="$(echo -n "$DEVICE_KEY" | openssl dgst -sha256 | sed 's/^.* //')"
else
  echo "=> ERREUR: ni sha256sum ni openssl ne sont disponibles pour calculer le hash." >&2
  exit 1
fi

# 5. Requêtes SQL (Création des tables si absentes + Insertion appareil)
SCHEMA_SQL="
CREATE TABLE IF NOT EXISTS authorized_devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    device_key_hash TEXT NOT NULL,
    is_trusted BOOLEAN NOT NULL DEFAULT TRUE,
    last_seen_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_devices_key_hash ON authorized_devices(device_key_hash);
"

SQL_QUERY="INSERT INTO authorized_devices (id, name, device_key_hash, is_trusted, created_at) VALUES ('$DEVICE_ID', '$DEVICE_NAME', '$DEVICE_KEY_HASH', true, CURRENT_TIMESTAMP);"

echo "=> Ajout en base de données (${DB_DRIVER})..."

if [[ "$DB_DRIVER" == "postgres" ]]; then
  CONTAINER_NAME="${CONTAINER_NAME:-adytum-postgres}"
  POSTGRES_DB="${POSTGRES_DB:-adytum}"
  POSTGRES_USER="${POSTGRES_USER:-adytum}"

  # Tenter via le conteneur Podman si actif
  if command -v podman >/dev/null 2>&1 && podman container exists "$CONTAINER_NAME" 2>/dev/null && [ "$(podman inspect -f '{{.State.Running}}' "$CONTAINER_NAME" 2>/dev/null)" = "true" ]; then
    echo "$SCHEMA_SQL $SQL_QUERY" | podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -q
  elif command -v psql >/dev/null 2>&1 && [[ -n "${DATABASE_URL:-}" ]]; then
    echo "$SCHEMA_SQL $SQL_QUERY" | psql "$DATABASE_URL" -q
  else
    echo "=> ERREUR: Impossible de se connecter à PostgreSQL (conteneur $CONTAINER_NAME inactif et DATABASE_URL non joignable)." >&2
    exit 1
  fi
else
  # Mode SQLite
  DB_PATH="${DB_PATH:-./data/adytum.db}"
  if [[ ! "$DB_PATH" = /* ]]; then
    DB_PATH="${ROOT_DIR}/${DB_PATH}"
  fi
  DB_DIR="$(dirname "$DB_PATH")"
  mkdir -p "$DB_DIR"

  SQL_LITE_QUERY="INSERT INTO authorized_devices (id, name, device_key_hash, is_trusted, created_at) VALUES ('$DEVICE_ID', '$DEVICE_NAME', '$DEVICE_KEY_HASH', 1, CURRENT_TIMESTAMP);"

  if command -v sqlite3 >/dev/null 2>&1; then
    sqlite3 "$DB_PATH" "$SCHEMA_SQL $SQL_LITE_QUERY"
  elif command -v go >/dev/null 2>&1; then
    # Repli sur Go si sqlite3 CLI n'est pas présent
    tmp_sql_go="$(mktemp --suffix=.go)"
    cat << 'GOEOF' > "$tmp_sql_go"
package main
import (
	"database/sql"
	_ "modernc.org/sqlite"
	"log"
	"os"
)
func main() {
	db, err := sql.Open("sqlite", os.Args[1])
	if err != nil { log.Fatal(err) }
	defer db.Close()
	if _, err := db.Exec(os.Args[2]); err != nil { log.Fatal(err) }
}
GOEOF
    go run -C "$ROOT_DIR" "$tmp_sql_go" "$DB_PATH" "$SCHEMA_SQL $SQL_LITE_QUERY"
    rm -f "$tmp_sql_go"
  else
    echo "=> ERREUR: ni sqlite3 ni go ne sont disponibles pour insérer dans SQLite." >&2
    exit 1
  fi
fi

echo "=================================================="
echo "✓ Appareil autorisé avec succès !"
echo "=================================================="
echo "  Nom de la machine : $DEVICE_NAME"
echo "  ID en base        : $DEVICE_ID"
echo "  Clé secrète       : $DEVICE_KEY"
echo "  Hash SHA-256      : $DEVICE_KEY_HASH"
echo "  Base de données   : $DB_DRIVER"
if [[ "$DB_DRIVER" == "postgres" ]]; then
  echo "  Cible PostgreSQL  : ${CONTAINER_NAME} (base: ${POSTGRES_DB})"
else
  echo "  Fichier SQLite    : ${DB_PATH}"
fi
echo "=================================================="
echo ""
echo "=> Pour configurer cet appareil :"
echo ""
echo "1. Côté TERMINAL / TUI (uConsole, Laptop) :"
echo "   echo \"$DEVICE_KEY\" > ~/.adytum_device"
echo "   chmod 600 ~/.adytum_device"
echo "   # Ou via variable temporaire : export DEVICE_KEY=\"$DEVICE_KEY\""
echo ""
echo "2. Côté NAVIGATEUR WEB :"
echo "   - Ouvrez directement ce lien d'enrôlement :"
echo "     http://localhost:${ADYTUM_ADDR#*:}/login?device_key=$DEVICE_KEY"
echo "   - Ou saisissez cette clé sur l'écran bloquant 'Machine non reconnue'."
echo ""
