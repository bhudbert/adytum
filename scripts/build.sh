#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."

cd "$ROOT_DIR"

echo "======================================"
echo "=> Build de l'application Adytum..."
echo "======================================"

# Compiler les binaires dans le dossier bin/
mkdir -p bin

echo "=> Compilation du serveur Web (cmd/web)..."
go build -v -o bin/adytum ./cmd/web/

echo "=> Compilation de la TUI uConsole (cmd/tui)..."
go build -v -o bin/adytum-tui ./cmd/tui/

echo "=> Build terminé avec succès :"
echo "   - Serveur Web : bin/adytum"
echo "   - TUI uConsole : bin/adytum-tui"
