#!/usr/bin/env bash
# ==============================================================================
# restore-db.sh — Restauration de la base de données Adytum (PostgreSQL / SQLite)
#
# Utilisation :
#   ./scripts/restore-db.sh <fichier_env> [fichier_backup] [options]
#   ./scripts/restore-db.sh --env <fichier_env> [fichier_backup] [options]
#
# Exemples :
#   1. Restaurer la sauvegarde la plus récente avec confirmation interactive :
#        ./scripts/restore-db.sh .env
#
#   2. Restaurer un fichier spécifique :
#        ./scripts/restore-db.sh .env backups/adytum_developpement_2026-09-14_17-00-00.sql.gz
#
#   3. Restaurer sans demander confirmation (-y / --yes) :
#        ./scripts/restore-db.sh .env backups/adytum_developpement_2026-09-14_17-00-00.sql.gz -y
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
BACKUP_DIR="${ROOT_DIR}/backups"

ASSUME_YES=false
BACKUP_FILE=""
ENV_FILE=""

# Analyse des arguments de la ligne de commande
POSITIONAL_ARGS=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    -y|--yes)
      ASSUME_YES=true
      shift
      ;;
    -e|--env|--env-file)
      ENV_FILE="$2"
      shift 2
      ;;
    --env=*|--env-file=*)
      ENV_FILE="${1#*=}"
      shift
      ;;
    *.sql|*.sql.gz|*.db|*.db.gz)
      BACKUP_FILE="$1"
      shift
      ;;
    *)
      if [[ -z "$ENV_FILE" && ("$1" == *".env"* || -f "$1" || -f "${ROOT_DIR}/$1") && "$1" != *.gz && "$1" != *.sql && "$1" != *.db ]]; then
        ENV_FILE="$1"
        shift
      elif [[ -z "$BACKUP_FILE" && (-f "$1" || -f "${BACKUP_DIR}/$1" || "$1" == *.sql* || "$1" == *.db*) ]]; then
        BACKUP_FILE="$1"
        shift
      elif [[ -z "$ENV_FILE" ]]; then
        ENV_FILE="$1"
        shift
      else
        POSITIONAL_ARGS+=("$1")
        shift
      fi
      ;;
  esac
done

# Validation stricte du fichier d'environnement
if [[ -z "$ENV_FILE" ]]; then
  echo "=> ERREUR : Aucun fichier d'environnement spécifié." >&2
  echo "=> Usage : $0 <fichier_env> [fichier_backup] [-y|--yes]" >&2
  echo "           $0 --env <fichier_env> [fichier_backup] [-y|--yes]" >&2
  exit 1
fi

# Normaliser le chemin et vérifier l'existence
if [[ ! "$ENV_FILE" = /* && -f "${ROOT_DIR}/${ENV_FILE}" ]]; then
  ENV_FILE="${ROOT_DIR}/${ENV_FILE}"
elif [[ ! -f "$ENV_FILE" ]]; then
  echo "=> ERREUR : Le fichier d'environnement '$ENV_FILE' est introuvable." >&2
  exit 1
fi

echo "======================================"
echo "=> Restauration de la base Adytum"
echo "=> Configuration : $(basename "$ENV_FILE")"
echo "======================================"

# Charger le fichier d'environnement si présent
if [[ -f "$ENV_FILE" ]]; then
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
fi

# Variables de configuration
DB_DRIVER="${DB_DRIVER:-postgres}"
CONTAINER_NAME="${CONTAINER_NAME:-adytum-postgres}"
POSTGRES_DB="${POSTGRES_DB:-adytum}"
POSTGRES_USER="${POSTGRES_USER:-adytum}"
DB_PATH="${DB_PATH:-./data/adytum.db}"

# Résolution automatique du fichier de sauvegarde si non spécifié
if [[ -z "$BACKUP_FILE" ]]; then
  if [[ ! -d "$BACKUP_DIR" ]]; then
    echo "=> ERREUR: Le dossier des sauvegardes ($BACKUP_DIR) n'existe pas." >&2
    exit 1
  fi

  # Rechercher la sauvegarde la plus récente
  if [[ "$DB_DRIVER" == "sqlite" ]]; then
    LATEST="$(ls -t "${BACKUP_DIR}"/adytum_*.db* "${BACKUP_DIR}"/adytum_*.sql* 2>/dev/null | head -n 1 || true)"
  else
    LATEST="$(ls -t "${BACKUP_DIR}"/adytum_*.sql* 2>/dev/null | head -n 1 || true)"
  fi

  if [[ -z "$LATEST" ]]; then
    echo "=> ERREUR: Aucun fichier de sauvegarde trouvé dans $BACKUP_DIR." >&2
    exit 1
  fi
  BACKUP_FILE="$LATEST"
  echo "=> Aucune sauvegarde spécifiée. Sélection automatique du fichier le plus récent :"
  echo "   $BACKUP_FILE"
fi

# Vérifier l'existence du fichier de sauvegarde
if [[ ! -f "$BACKUP_FILE" ]]; then
  echo "=> ERREUR: Fichier de sauvegarde introuvable : $BACKUP_FILE" >&2
  exit 1
fi

FILE_SIZE="$(du -h "$BACKUP_FILE" | cut -f1)"
echo "=> Fichier de sauvegarde sélectionné : $(basename "$BACKUP_FILE") ($FILE_SIZE)"

# Demande de confirmation si non forcée
if [[ "$ASSUME_YES" == "false" ]]; then
  echo ""
  echo "⚠️  ATTENTION : La restauration va ÉCRASER l'intégralité des données actuelles."
  if [[ "$DB_DRIVER" == "sqlite" ]]; then
    echo "   Cible : Base SQLite locale '$DB_PATH'"
  else
    echo "   Cible : Base PostgreSQL '$POSTGRES_DB' sur conteneur '$CONTAINER_NAME'"
  fi
  echo "   Source : $(basename "$BACKUP_FILE")"
  echo ""
  read -r -p "Êtes-vous certain de vouloir continuer ? (oui/non) [non] : " CONFIRM
  if [[ "$CONFIRM" != "oui" && "$CONFIRM" != "o" && "$CONFIRM" != "y" && "$CONFIRM" != "yes" ]]; then
    echo "=> Restauration annulée par l'utilisateur."
    exit 0
  fi
fi

# ==============================================================================
# Restauration SQLite
# ==============================================================================
if [[ "$DB_DRIVER" == "sqlite" || "$BACKUP_FILE" == *".db"* ]]; then
  echo "=> Début de la restauration SQLite..."
  TARGET_PATH="${ROOT_DIR}/${DB_PATH#./}"
  TARGET_DIR="$(dirname "$TARGET_PATH")"
  mkdir -p "$TARGET_DIR"

  # Copie de sécurité de la base existante si elle existe
  if [[ -f "$TARGET_PATH" ]]; then
    SAFETY_BACKUP="${TARGET_PATH}.pre-restore.$(date +%Y%m%d_%H%M%S)"
    echo "=> Sauvegarde de sécurité de la base courante vers : $(basename "$SAFETY_BACKUP")"
    cp "$TARGET_PATH" "$SAFETY_BACKUP"
  fi

  if [[ "$BACKUP_FILE" == *.gz ]]; then
    echo "=> Décompression vers $TARGET_PATH..."
    gzip -dc "$BACKUP_FILE" > "$TARGET_PATH"
  else
    echo "=> Copie du fichier vers $TARGET_PATH..."
    cp "$BACKUP_FILE" "$TARGET_PATH"
  fi

  echo "======================================"
  echo "=> [SUCCÈS] Restauration SQLite terminée !"
  echo "=> Base restaurée : $TARGET_PATH"
  echo "======================================"
  exit 0
fi

# ==============================================================================
# Restauration PostgreSQL via Podman
# ==============================================================================
echo "=> Vérification de l'environnement PostgreSQL..."

if ! command -v podman >/dev/null 2>&1; then
  echo "=> ERREUR: podman n'est pas installé ou n'est pas dans le PATH." >&2
  exit 1
fi

if ! podman container exists "$CONTAINER_NAME"; then
  echo "=> ERREUR: Le conteneur $CONTAINER_NAME n'existe pas. Impossible de restaurer." >&2
  exit 1
fi

# Vérifier si le conteneur est démarré
CONTAINER_STATUS="$(podman inspect -f '{{.State.Status}}' "$CONTAINER_NAME" 2>/dev/null || echo "unknown")"
if [[ "$CONTAINER_STATUS" != "running" ]]; then
  echo "=> Le conteneur $CONTAINER_NAME est à l'arrêt. Démarrage en cours..."
  podman start "$CONTAINER_NAME"
  sleep 2
fi

echo "=> Nettoyage du schéma public sur la base '$POSTGRES_DB'..."
# Réinitialisation propre du schéma public pour éliminer les tables résiduelles
# et prévenir toute collision lors de l'exécution du dump SQL
podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 << 'EOF'
DROP SCHEMA IF EXISTS public CASCADE;
CREATE SCHEMA public;
EOF

echo "=> Injection des données dans la base '$POSTGRES_DB'..."
if [[ "$BACKUP_FILE" == *.gz ]]; then
  gzip -dc "$BACKUP_FILE" | podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" --quiet -v ON_ERROR_STOP=1
else
  podman exec -i "$CONTAINER_NAME" psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" --quiet -v ON_ERROR_STOP=1 < "$BACKUP_FILE"
fi

echo "======================================"
echo "=> [SUCCÈS] Restauration PostgreSQL terminée avec succès !"
echo "=> Base de données cible : $POSTGRES_DB"
echo "=> Conteneur : $CONTAINER_NAME"
echo "=> Source restaurée : $(basename "$BACKUP_FILE")"
echo "======================================"
