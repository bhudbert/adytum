#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."
VENDOR_DIR="${ROOT_DIR}/web/static/vendor"

cd "$ROOT_DIR"

REQUIRED_FILES=(
  "tailwind.min.css"
  "htmx.min.js"
  "Sortable.min.js"
  "highlight.min.js"
  "fullcalendar.global.min.js"
  "editor.bundle.js"
)

FAILED=0

echo "=> Vérification des assets locaux (web/static/vendor/)..."
for f in "${REQUIRED_FILES[@]}"; do
  if [[ ! -s "${VENDOR_DIR}/${f}" ]]; then
    echo "   [MANQUANT] web/static/vendor/${f}" >&2
    FAILED=1
  else
    echo "   [OK] web/static/vendor/${f}"
  fi
done

echo "=> Recherche d'URLs CDN externes résiduelles..."
MATCHES="$(grep -rnE "https?://(cdn\.|unpkg\.com|cdnjs\.cloudflare\.com|esm\.sh|fonts\.googleapis\.com|fonts\.gstatic\.com)" web/templates/ web/static/js/ 2>/dev/null || true)"
if [[ -n "$MATCHES" ]]; then
  echo "   [ERREUR] Dépendances externes détectées :" >&2
  echo "$MATCHES" >&2
  FAILED=1
else
  echo "   [OK] Aucune dépendance CDN externe détectée."
fi

if [[ "$FAILED" -ne 0 ]]; then
  exit 1
fi

echo "=> Vérification hors ligne réussie !"
