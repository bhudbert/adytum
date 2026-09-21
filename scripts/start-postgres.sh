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

while IFS= read -r line || [[ -n "$line" ]]; do
  # Ignorer les lignes vides et les commentaires
  [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue
  # Extraire clé et valeur
  key="${line%%=*}"
  value="${line#*=}"
  # Ne pas écraser une variable déjà définie
  if [[ -z "${!key+x}" ]]; then
    export "$key"="$value"
  fi
done < "$ENV_FILE"

CONTAINER_NAME="${CONTAINER_NAME:-adytum-postgres}"
IMAGE="${IMAGE:-docker.io/library/postgres:16-alpine}"
VOLUME_NAME="${VOLUME_NAME:-adytum-postgres-data}"
POSTGRES_DB="${POSTGRES_DB:-adytum}"
POSTGRES_USER="${POSTGRES_USER:-adytum}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-adytum}"
HOST_PORT="${POSTGRES_PORT:-5432}"

if ! command -v podman >/dev/null 2>&1; then
  echo "podman n'est pas installé ou n'est pas disponible dans le PATH." >&2
  exit 1
fi

if podman container exists "$CONTAINER_NAME"; then
  podman rm -f "$CONTAINER_NAME" >/dev/null
fi

if ! podman volume exists "$VOLUME_NAME" >/dev/null 2>&1; then
  podman volume create "$VOLUME_NAME" >/dev/null
fi

podman run -d \
  --name "$CONTAINER_NAME" \
  -e POSTGRES_DB="$POSTGRES_DB" \
  -e POSTGRES_USER="$POSTGRES_USER" \
  -e POSTGRES_PASSWORD="$POSTGRES_PASSWORD" \
  -p "${HOST_PORT}:5432" \
  -v "${VOLUME_NAME}:/var/lib/postgresql/data:Z" \
  "$IMAGE" >/dev/null

echo "PostgreSQL lancé dans le conteneur ${CONTAINER_NAME}."
echo "Connexion locale : postgres://${POSTGRES_USER}:${POSTGRES_PASSWORD}@localhost:${HOST_PORT}/${POSTGRES_DB}?sslmode=disable"
export DB_DRIVER="postgres"
