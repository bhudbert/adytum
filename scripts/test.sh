#!/usr/bin/env bash
# ============================================================
# test.sh — Exécute tous les tests Go et génère le rapport
#           de couverture du projet Adytum.
#
# Usage :
#   ./scripts/test.sh              # tests + couverture (HTML)
#   ./scripts/test.sh --no-cover   # tests uniquement, sans rapport
#   ./scripts/test.sh --ci         # mode CI : sortie texte uniquement
#
# Codes de sortie :
#   0 — tous les tests passent
#   1 — au moins un test échoue ou erreur fatale
# ============================================================
set -euo pipefail

# ── Répertoires ──────────────────────────────────────────────
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="${SCRIPT_DIR}/.."
COVER_DIR="${ROOT}/.coverage"
COVER_PROFILE="${COVER_DIR}/coverage.out"
COVER_HTML="${COVER_DIR}/coverage.html"
COVER_TEXT="${COVER_DIR}/coverage.txt"

# ── Options ──────────────────────────────────────────────────
NO_COVER=false
CI_MODE=false

for arg in "$@"; do
  case "$arg" in
    --no-cover) NO_COVER=true ;;
    --ci)       CI_MODE=true  ;;
    *)
      echo "Option inconnue : $arg" >&2
      echo "Usage: $0 [--no-cover] [--ci]" >&2
      exit 1
      ;;
  esac
done

# ── Couleurs (désactivées en CI) ─────────────────────────────
if [[ -t 1 && "$CI_MODE" == "false" ]]; then
  RED='\033[0;31m'
  GREEN='\033[0;32m'
  YELLOW='\033[1;33m'
  CYAN='\033[0;36m'
  BOLD='\033[1m'
  RESET='\033[0m'
else
  RED='' GREEN='' YELLOW='' CYAN='' BOLD='' RESET=''
fi

info()    { echo -e "${CYAN}[INFO]${RESET}  $*"; }
success() { echo -e "${GREEN}[OK]${RESET}    $*"; }
warn()    { echo -e "${YELLOW}[WARN]${RESET}  $*"; }
error()   { echo -e "${RED}[ERREUR]${RESET} $*"; }
header()  { echo -e "\n${BOLD}${CYAN}═══ $* ═══${RESET}\n"; }

# ── Pré-requis ───────────────────────────────────────────────
header "Verification des pre-requis"

if ! command -v go >/dev/null 2>&1; then
  error "go n'est pas installé ou n'est pas dans le PATH."
  exit 1
fi
info "Go version : $(go version)"

# ── Aller à la racine du module ──────────────────────────────
cd "$ROOT"
info "Répertoire de travail : $(pwd)"
info "Module : $(go list -m)"

# ── Préparer le dossier de couverture ────────────────────────
if [[ "$NO_COVER" == "false" ]]; then
  mkdir -p "$COVER_DIR"
fi

# ── Timestamp de début ───────────────────────────────────────
START_TIME=$(date +%s)

header "Execution des tests"

EXIT_CODE=0

if [[ "$NO_COVER" == "true" ]]; then
  # Tests sans couverture — sortie directe
  if ! go test -v -race -count=1 ./...; then
    EXIT_CODE=1
  fi
else
  # Tests avec couverture — toujours en verbose pour voir le détail
  if ! go test \
        -v \
        -race \
        -count=1 \
        -covermode=atomic \
        -coverprofile="${COVER_PROFILE}" \
        ./...; then
    EXIT_CODE=1
  fi
fi

# ── Durée totale ─────────────────────────────────────────────
END_TIME=$(date +%s)
ELAPSED=$(( END_TIME - START_TIME ))
  info "Duree totale : ${ELAPSED}s"

# ── Rapport de couverture ────────────────────────────────────
if [[ "$NO_COVER" == "false" && -f "$COVER_PROFILE" ]]; then
  header "Couverture de code"

  # Affichage texte par package dans le terminal
  go tool cover -func="${COVER_PROFILE}" | tee "${COVER_TEXT}"

  # Calcul de la couverture globale
  TOTAL=$(go tool cover -func="${COVER_PROFILE}" | awk '/^total:/ {print $3}')
  echo ""
  info "Couverture globale : ${BOLD}${TOTAL}${RESET}"

  # Rapport HTML (uniquement hors CI)
  if [[ "$CI_MODE" == "false" ]]; then
    go tool cover -html="${COVER_PROFILE}" -o "${COVER_HTML}"
    success "Rapport HTML genere : ${COVER_HTML}"

    # Ouvrir le rapport si un navigateur est disponible
    if command -v xdg-open >/dev/null 2>&1; then
      info "Ouverture du rapport HTML..."
      xdg-open "${COVER_HTML}" &>/dev/null &
    elif command -v open >/dev/null 2>&1; then
      info "Ouverture du rapport HTML..."
      open "${COVER_HTML}" &>/dev/null &
    fi
  fi
fi

# ── Resultat final ───────────────────────────────────────────
header "Resultat"

if [[ "$EXIT_CODE" -eq 0 ]]; then
  success "Tous les tests sont au vert"
else
  error "Des tests ont echoue"
fi

exit "$EXIT_CODE"




