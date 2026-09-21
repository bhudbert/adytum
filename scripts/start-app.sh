#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
ENV_FILE="${1:-}"

if [[ -z "$ENV_FILE" ]]; then
  echo "=> ERREUR : Aucun fichier d'environnement spécifié." >&2
  echo "=> Usage : $0 <fichier_env>" >&2
  echo "=> Exemple : $0 .env" >&2
  exit 1
fi

if [[ ! "$ENV_FILE" = /* && -f "${ROOT_DIR}/${ENV_FILE}" ]]; then
  ENV_FILE="${ROOT_DIR}/${ENV_FILE}"
elif [[ ! -f "$ENV_FILE" ]]; then
  echo "=> ERREUR : Le fichier d'environnement '$ENV_FILE' est introuvable." >&2
  exit 1
fi

echo "======================================"
echo "=> Démarrage de l'environnement Adytum"
echo "=> Fichier de configuration : $(basename "$ENV_FILE")"
echo "======================================"

# Charger le fichier .env en forçant l'export
echo "=> Chargement des variables d'environnement..."
while IFS= read -r line || [[ -n "$line" ]]; do
  [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
  key="${line%%=*}"
  value="${line#*=}"
  export "$key"="$value"
done < "$ENV_FILE"

DB_DRIVER="${DB_DRIVER:-sqlite}"

if [[ "$DB_DRIVER" == "postgres" ]]; then
  echo "=> Mode PostgreSQL activé."
  echo "=> Démarrage du conteneur PostgreSQL..."
  "${SCRIPT_DIR}/start-postgres.sh" "$ENV_FILE"

  echo "=> Attente de 3 secondes pour l'initialisation de PostgreSQL..."
  sleep 3
else
  echo "=> Mode SQLite activé (DB_DRIVER=$DB_DRIVER)."
  DB_PATH="${DB_PATH:-./data/adytum.db}"
  DB_DIR="$(dirname "$DB_PATH")"
  if [[ "$DB_DIR" != "." && "$DB_DIR" != "/" ]]; then
    mkdir -p "$DB_DIR"
  fi
  echo "=> Fichier SQLite : $DB_PATH"
fi

# Détecter la plateforme courante
if command -v go >/dev/null 2>&1; then
  HOST_OS="$(go env GOOS)"
  HOST_ARCH="$(go env GOARCH)"
else
  HOST_OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
  case "$(uname -m)" in
    x86_64|amd64) HOST_ARCH="amd64" ;;
    aarch64|arm64) HOST_ARCH="arm64" ;;
    armv7*|armhf) HOST_ARCH="arm" ;;
    i386|i686) HOST_ARCH="386" ;;
    *) HOST_ARCH="$(uname -m)" ;;
  esac
fi
PLATFORM="${HOST_OS}-${HOST_ARCH}"

BIN_PATH="${ROOT_DIR}/bin/adytum-${PLATFORM}"
NEED_BUILD=false
if [[ ! -x "$BIN_PATH" ]]; then
  echo "=> Binaire introuvable pour ${PLATFORM}. Lancement du build..."
  NEED_BUILD=true
elif command -v go >/dev/null 2>&1 && [[ -n "$(find "${ROOT_DIR}/internal" "${ROOT_DIR}/cmd" -name "*.go" -newer "$BIN_PATH" 2>/dev/null | head -n 1)" ]]; then
  echo "=> Code source plus récent que le binaire (${PLATFORM}). Recompilation..."
  NEED_BUILD=true
fi

if [[ "$NEED_BUILD" == "true" ]]; then
  "${SCRIPT_DIR}/build.sh"
fi

# Lancer l'application en remplaçant le processus courant (exec)
echo "=> Démarrage du serveur Adytum (${BIN_PATH})..."
cd "$ROOT_DIR"
exec "$BIN_PATH"
