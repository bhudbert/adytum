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
echo "=> Sauvegarde de la base Adytum"
echo "=> Fichier de configuration : $(basename "$ENV_FILE")"
echo "======================================"

# Charger le fichier .env de manière sécurisée
while IFS= read -r line || [[ -n "$line" ]]; do
  [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
  key="${line%%=*}"
  value="${line#*=}"
  export "$key"="$value"
done < "$ENV_FILE"

# Récupération des variables (avec valeurs par défaut si non définies)
DB_DRIVER="${DB_DRIVER:-postgres}"
DB_PATH="${DB_PATH:-./data/adytum.db}"
CONTAINER_NAME="${CONTAINER_NAME:-adytum-postgres}"
POSTGRES_DB="${POSTGRES_DB:-adytum}"
POSTGRES_USER="${POSTGRES_USER:-adytum}"
APP_ENV="${APP_ENV:-Developpement}"

# Dossier de sauvegarde
BACKUP_DIR="${ROOT_DIR}/backups"
mkdir -p "$BACKUP_DIR"

# Nom du fichier avec Date, Heure et Environnement
DATE_STR="$(date +'%Y-%m-%d_%H-%M-%S')"
# Nettoyer APP_ENV pour éviter les caractères gênants dans le nom de fichier
SAFE_ENV="$(echo "$APP_ENV" | tr '[:upper:]' '[:lower:]' | tr -cd 'a-z0-9_-')"

# ==============================================================================
# Sauvegarde SQLite
# ==============================================================================
if [[ "$DB_DRIVER" == "sqlite" ]]; then
  SOURCE_PATH="${ROOT_DIR}/${DB_PATH#./}"
  if [[ ! -f "$SOURCE_PATH" ]]; then
    echo "=> ERREUR: Fichier SQLite introuvable ($SOURCE_PATH). Impossible de sauvegarder." >&2
    exit 1
  fi
  BACKUP_FILE="${BACKUP_DIR}/adytum_${SAFE_ENV}_${DATE_STR}.db.gz"
  echo "=> Sauvegarde SQLite de $SOURCE_PATH..."
  gzip -c "$SOURCE_PATH" > "$BACKUP_FILE"
  echo "=> Sauvegarde SQLite terminée avec succès !"
  echo "=> Fichier généré : $BACKUP_FILE"
  exit 0
fi

# ==============================================================================
# Sauvegarde PostgreSQL
# ==============================================================================
BACKUP_FILE="${BACKUP_DIR}/adytum_${SAFE_ENV}_${DATE_STR}.sql.gz"

# Vérifier si Podman est installé
if ! command -v podman >/dev/null 2>&1; then
  echo "=> ERREUR: podman n'est pas installé ou n'est pas dans le PATH." >&2
  exit 1
fi

# Vérifier si le conteneur cible existe et est en cours d'exécution
if ! podman container exists "$CONTAINER_NAME"; then
  echo "=> ERREUR: Le conteneur $CONTAINER_NAME n'existe pas. Impossible de sauvegarder." >&2
  exit 1
fi

echo "=> Création du dump SQL via le conteneur $CONTAINER_NAME..."
# On exécute pg_dump dans le conteneur en format texte (SQL standard)
# et on compresse (gzip) le résultat à la volée vers le fichier
podman exec -i "$CONTAINER_NAME" pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" | gzip > "$BACKUP_FILE"

echo "=> Sauvegarde terminée avec succès !"
echo "=> Fichier généré : $BACKUP_FILE"
