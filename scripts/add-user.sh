#!/usr/bin/env bash
set -euo pipefail

# ─────────────────────────────────────────────────────────────────────────────
# Adytum – Ajout / mise à jour d'un compte utilisateur (User Account)
#
# Usage :
#   ./scripts/add-user.sh <fichier_env>                       (mode interactif pour l'utilisateur)
#   ./scripts/add-user.sh <fichier_env> "username"
#   ./scripts/add-user.sh <fichier_env> "username" "mot_de_passe"
#   ./scripts/add-user.sh --env <fichier_env> [username] [mot_de_passe]
# ─────────────────────────────────────────────────────────────────────────────

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
ENV_FILE=""

echo "=================================================="
echo "=> Gestion des utilisateurs (Adytum Auth)"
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

# Réassigner les arguments positionnels (nom d'utilisateur, mot de passe)
if [[ ${#POSITIONAL_ARGS[@]} -gt 0 ]]; then
  set -- "${POSITIONAL_ARGS[@]}"
else
  set --
fi

# Validation stricte de la présence du fichier d'environnement
if [[ -z "$ENV_FILE" ]]; then
  echo "=> ERREUR : Aucun fichier d'environnement spécifié." >&2
  echo "=> Usage : $0 <fichier_env> [username] [mot_de_passe]" >&2
  echo "           $0 --env <fichier_env> [username] [mot_de_passe]" >&2
  exit 1
fi

# Normaliser le chemin et vérifier l'existence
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

# 3. Paramètres de l'utilisateur
USERNAME="${1:-}"
PASSWORD="${2:-}"

# Saisie interactive du nom d'utilisateur si non fourni
while [[ -z "$USERNAME" ]]; do
  read -rp "Nom d'utilisateur (ex: bruno, admin) : " USERNAME
  USERNAME="$(echo "$USERNAME" | xargs)"
  if [[ -z "$USERNAME" ]]; then
    echo "=> ERREUR : Le nom d'utilisateur ne peut pas être vide." >&2
  fi
done

# Saisie interactive du mot de passe si non fourni
if [[ -z "$PASSWORD" ]]; then
  while true; do
    read -rsp "Mot de passe pour '$USERNAME' : " PASSWORD
    echo ""
    if [[ -z "$PASSWORD" ]]; then
      echo "=> ERREUR : Le mot de passe ne peut pas être vide." >&2
      continue
    fi

    read -rsp "Confirmer le mot de passe : " PASSWORD_CONFIRM
    echo ""
    if [[ "$PASSWORD" != "$PASSWORD_CONFIRM" ]]; then
      echo "=> ERREUR : Les mots de passe ne correspondent pas. Veuillez réessayer." >&2
      PASSWORD=""
      continue
    fi
    break
  done
fi

# 4. Calcul du hash bcrypt du mot de passe
hash_password() {
  local pass="$1"

  # Priorité 1 : Go natif avec la bibliothèque du projet (golang.org/x/crypto/bcrypt)
  if command -v go >/dev/null 2>&1; then
    local tmp_go
    tmp_go="$(mktemp --suffix=.go)"
    cat << 'GOEOF' > "$tmp_go"
package main
import (
	"fmt"
	"os"
	"golang.org/x/crypto/bcrypt"
)
func main() {
	if len(os.Args) < 2 {
		os.Exit(1)
	}
	h, err := bcrypt.GenerateFromPassword([]byte(os.Args[1]), bcrypt.DefaultCost)
	if err != nil {
		os.Exit(1)
	}
	fmt.Println(string(h))
}
GOEOF
    local hash
    hash="$(go run -C "$ROOT_DIR" "$tmp_go" "$pass" 2>/dev/null)"
    rm -f "$tmp_go"
    if [[ -n "$hash" ]]; then
      echo "$hash"
      return 0
    fi
  fi

  # Priorité 2 : python3 avec module bcrypt
  if command -v python3 >/dev/null 2>&1; then
    local py_hash
    py_hash="$(python3 -c '
import sys, bcrypt
pwd = sys.argv[1].encode("utf-8")
print(bcrypt.hashpw(pwd, bcrypt.gensalt(10)).decode("utf-8"))
' "$pass" 2>/dev/null || true)"
    if [[ -n "$py_hash" ]]; then
      echo "$py_hash"
      return 0
    fi
  fi

  # Priorité 3 : htpasswd
  if command -v htpasswd >/dev/null 2>&1; then
    local ht_hash
    ht_hash="$(htpasswd -nbBC 10 "" "$pass" 2>/dev/null | cut -d: -f2 || true)"
    if [[ -n "$ht_hash" ]]; then
      echo "$ht_hash"
      return 0
    fi
  fi

  # Priorité 4 : mkpasswd
  if command -v mkpasswd >/dev/null 2>&1; then
    local mk_hash
    mk_hash="$(mkpasswd -m bcrypt "$pass" 2>/dev/null || true)"
    if [[ -n "$mk_hash" ]]; then
      echo "$mk_hash"
      return 0
    fi
  fi

  echo "=> ERREUR: Impossible de générer le hash bcrypt (ni go, ni python3-bcrypt, ni htpasswd ne sont disponibles)." >&2
  return 1
}

echo "=> Calcul du hash sécurisé du mot de passe..."
PASSWORD_HASH="$(hash_password "$PASSWORD")"
if [[ -z "$PASSWORD_HASH" ]]; then
  echo "=> ERREUR: Échec de génération du hash." >&2
  exit 1
fi

# 5. Génération de l'UUID pour l'utilisateur
if [[ -f /proc/sys/kernel/random/uuid ]]; then
  USER_ID="$(cat /proc/sys/kernel/random/uuid)"
elif command -v uuidgen >/dev/null 2>&1; then
  USER_ID="$(uuidgen | tr '[:upper:]' '[:lower:]')"
elif command -v openssl >/dev/null 2>&1; then
  USER_ID="$(openssl rand -hex 16)"
else
  USER_ID="usr-$(date +%s%N)"
fi

# 6. Requêtes SQL (Création des tables si absentes + Upsert utilisateur)
SCHEMA_SQL="
CREATE TABLE IF NOT EXISTS user_accounts (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS authorized_devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    device_key_hash TEXT NOT NULL,
    is_trusted BOOLEAN NOT NULL DEFAULT TRUE,
    last_seen_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE IF NOT EXISTS user_sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES user_accounts(id) ON DELETE CASCADE,
    device_id TEXT REFERENCES authorized_devices(id) ON DELETE SET NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON user_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON user_sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_devices_key_hash ON authorized_devices(device_key_hash);
"

INSERT_SQL="INSERT INTO user_accounts (id, username, password_hash, created_at, updated_at) VALUES ('$USER_ID', '$USERNAME', '$PASSWORD_HASH', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) ON CONFLICT (username) DO UPDATE SET password_hash = EXCLUDED.password_hash, updated_at = CURRENT_TIMESTAMP;"

echo "=> Enregistrement en base de données (${DB_DRIVER})..."

if [[ "$DB_DRIVER" == "postgres" ]]; then
  CONTAINER_NAME="${CONTAINER_NAME:-adytum-postgres}"
  POSTGRES_DB="${POSTGRES_DB:-adytum}"
  POSTGRES_USER="${POSTGRES_USER:-adytum}"

  # Tenter via le conteneur Podman si actif
  if command -v podman >/dev/null 2>&1 && podman container exists "$CONTAINER_NAME" 2>/dev/null && [ "$(podman inspect -f '{{.State.Running}}' "$CONTAINER_NAME" 2>/dev/null)" = "true" ]; then
    echo "$SCHEMA_SQL $INSERT_SQL" | podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -q
  elif command -v psql >/dev/null 2>&1 && [[ -n "${DATABASE_URL:-}" ]]; then
    echo "$SCHEMA_SQL $INSERT_SQL" | psql "$DATABASE_URL" -q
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

  if command -v sqlite3 >/dev/null 2>&1; then
    sqlite3 "$DB_PATH" "$SCHEMA_SQL $INSERT_SQL"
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
    go run -C "$ROOT_DIR" "$tmp_sql_go" "$DB_PATH" "$SCHEMA_SQL $INSERT_SQL"
    rm -f "$tmp_sql_go"
  else
    echo "=> ERREUR: ni sqlite3 ni go ne sont disponibles pour insérer dans SQLite." >&2
    exit 1
  fi
fi

echo "=================================================="
echo "✓ Utilisateur enregistré avec succès !"
echo "=================================================="
echo "  Nom d'utilisateur : $USERNAME"
echo "  Base de données   : $DB_DRIVER"
if [[ "$DB_DRIVER" == "postgres" ]]; then
  echo "  Cible PostgreSQL  : ${CONTAINER_NAME} (base: ${POSTGRES_DB})"
else
  echo "  Fichier SQLite    : ${DB_PATH}"
fi
echo "=================================================="
echo ""
echo "=> Pour vous connecter :"
echo ""
echo "1. Côté NAVIGATEUR WEB :"
echo "   - Accédez à la mire de connexion : http://localhost:${ADYTUM_ADDR#*:}/login (ex: :8080, :8082)"
echo "   - Identifiant : $USERNAME"
echo "   - (Assurez-vous que votre navigateur a été préalablement autorisé)"
echo ""
echo "2. Côté TERMINAL / TUI :"
echo "   - Lancez 'go run ./cmd/tui'"
echo "   - Identifiant : $USERNAME"
echo "   - (Assurez-vous que votre terminal dispose de ~/.adytum_device)"
echo ""
