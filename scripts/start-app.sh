#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
# Prendre le premier argument comme fichier d'env, ou utiliser .env par défaut
ENV_FILE="${1:-${ROOT_DIR}/.env}"

echo "======================================"
echo "=> Démarrage de l'environnement Adytum"
echo "=> Fichier de configuration : $(basename "$ENV_FILE")"
echo "======================================"

# Charger le fichier .env en forçant l'export
if [[ -f "$ENV_FILE" ]]; then
  echo "=> Chargement des variables d'environnement..."
  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
    key="${line%%=*}"
    value="${line#*=}"
    export "$key"="$value"
  done < "$ENV_FILE"
else
  echo "=> Aucun fichier de configuration trouvé ($ENV_FILE)."
fi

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

# Vérifier si l'application est compilée, sinon la compiler
if [[ ! -x "${ROOT_DIR}/bin/adytum" ]]; then
  echo "=> Binaire introuvable ou non exécutable. Lancement du build..."
  "${SCRIPT_DIR}/build.sh"
fi

# Lancer l'application en remplaçant le processus courant (exec)
echo "=> Démarrage du serveur Adytum..."
cd "$ROOT_DIR"
exec ./bin/adytum
