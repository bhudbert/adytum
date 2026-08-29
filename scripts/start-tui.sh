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

# Vérifier si l'application TUI est compilée, sinon la compiler
if [[ ! -x "${ROOT_DIR}/bin/adytum-tui" ]]; then
  echo "=> Binaire TUI introuvable. Compilation en cours..."
  "${SCRIPT_DIR}/build.sh"
fi

cd "$ROOT_DIR"
exec ./bin/adytum-tui
