#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."

cd "$ROOT_DIR"

echo "======================================"
echo "=> Build de l'application Adytum..."
echo "======================================"

# Compiler le binaire dans le dossier bin/
mkdir -p bin
go build -v -o bin/adytum ./cmd/web/

echo "=> Build terminé avec succès : bin/adytum"
