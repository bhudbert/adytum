#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
ENV_FILE="${1:-${ROOT_DIR}/.env}"

echo "======================================"
echo "=> Démarrage d'Adytum avec SQLite"
echo "======================================"

# Charger le fichier .env si présent
if [[ -f "$ENV_FILE" ]]; then
  echo "=> Chargement de la configuration depuis $(basename "$ENV_FILE")..."
  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
    key="${line%%=*}"
    value="${line#*=}"
    export "$key"="$value"
  done < "$ENV_FILE"
fi

# Forcer le driver SQLite
export DB_DRIVER="sqlite"
export DB_PATH="${DB_PATH:-./data/adytum.db}"

# Créer le répertoire de données si nécessaire
DB_DIR="$(dirname "$DB_PATH")"
if [[ "$DB_DIR" != "." && "$DB_DIR" != "/" ]]; then
  mkdir -p "$DB_DIR"
fi

echo "=> Base de données SQLite : $DB_PATH"

# Vérifier si l'application est compilée, sinon la compiler
if [[ ! -x "${ROOT_DIR}/bin/adytum" ]]; then
  echo "=> Binaire introuvable ou non exécutable. Compilation..."
  "${SCRIPT_DIR}/build.sh"
fi

echo "=> Lancement du serveur Adytum..."
cd "$ROOT_DIR"
exec ./bin/adytum
