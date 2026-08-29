#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
ENV_FILE="${1:-${ROOT_DIR}/.env}"

# Charger le fichier .env si présent
if [[ -f "$ENV_FILE" ]]; then
  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
    key="${line%%=*}"
    value="${line#*=}"
    export "$key"="$value"
  done < "$ENV_FILE"
fi

export DB_DRIVER="${DB_DRIVER:-sqlite}"
export DB_PATH="${DB_PATH:-./data/adytum.db}"

# Créer le répertoire de données si nécessaire
DB_DIR="$(dirname "$DB_PATH")"
if [[ "$DB_DIR" != "." && "$DB_DIR" != "/" ]]; then
  mkdir -p "$DB_DIR"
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

BIN_PATH="${ROOT_DIR}/bin/adytum-tui-${PLATFORM}"
if [[ ! -x "$BIN_PATH" ]]; then
  echo "=> Binaire TUI introuvable pour ${PLATFORM}. Compilation..."
  "${SCRIPT_DIR}/build.sh"
fi

cd "$ROOT_DIR"
exec "$BIN_PATH"
