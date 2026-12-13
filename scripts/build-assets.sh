#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
VENDOR_DIR="${ROOT_DIR}/web/static/vendor"

cd "$ROOT_DIR"

if [[ ! -d "${ROOT_DIR}/node_modules" ]]; then
  echo "=> ERREUR : node_modules/ introuvable. Lancez d'abord 'npm install' (ou 'npm ci')." >&2
  exit 1
fi

echo "=> Préparation de web/static/vendor/..."
mkdir -p "$VENDOR_DIR"

echo "   [1/6] Copie de HTMX..."
cp node_modules/htmx.org/dist/htmx.min.js "${VENDOR_DIR}/htmx.min.js"

echo "   [2/6] Copie de SortableJS..."
cp node_modules/sortablejs/Sortable.min.js "${VENDOR_DIR}/Sortable.min.js"

echo "   [3/6] Copie de FullCalendar..."
cp node_modules/fullcalendar/index.global.min.js "${VENDOR_DIR}/fullcalendar.global.min.js"

echo "   [4/6] Bundle de Highlight.js (navigateur)..."
./node_modules/.bin/esbuild ./web/static/src/highlight-entry.js \
  --bundle \
  --minify \
  --format=iife \
  --target=es2020 \
  --outfile="${VENDOR_DIR}/highlight.min.js"

echo "   [5/6] Bundle de l'éditeur TipTap (editor.bundle.js)..."
./node_modules/.bin/esbuild ./web/static/js/editor.js \
  --bundle \
  --minify \
  --format=esm \
  --target=es2020 \
  --outfile="${VENDOR_DIR}/editor.bundle.js"

echo "   [6/6] Compilation Tailwind CSS (tailwind.min.css)..."
./node_modules/.bin/tailwindcss \
  -i ./web/static/src/tailwind.css \
  -o "${VENDOR_DIR}/tailwind.min.css" \
  --minify

echo "=> Assets locaux générés avec succès dans web/static/vendor/ :"
ls -lh "$VENDOR_DIR"
