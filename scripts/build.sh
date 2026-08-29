#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="${SCRIPT_DIR}/.."

cd "$ROOT_DIR"

# Nettoyage systématique du dossier bin pour éviter les artefacts orphelins ou périmés
echo "=> Nettoyage du dossier bin/..."
rm -rf bin/*
mkdir -p bin

# Déterminer la cible demandée en argument (ou "current" par défaut)
TARGET="${1:-current}"

# Liste des plateformes supportées : OS/ARCH/GOARM
build_target() {
  local os="$1"
  local arch="$2"
  local arm_ver="${3:-}"
  local platform="${os}-${arch}"

  local bin_web="bin/adytum-${platform}"
  local bin_tui="bin/adytum-tui-${platform}"

  echo "------------------------------------------------------"
  echo "=> Compilation pour : ${platform}${arm_ver:+ (GOARM=${arm_ver})}"
  echo "------------------------------------------------------"

  export CGO_ENABLED=0
  export GOOS="$os"
  export GOARCH="$arch"
  if [[ -n "$arm_ver" ]]; then
    export GOARM="$arm_ver"
  else
    unset GOARM || true
  fi

  echo "   [1/2] Serveur Web (cmd/web) -> ${bin_web}..."
  go build -ldflags="-s -w" -o "$bin_web" ./cmd/web/

  echo "   [2/2] TUI uConsole (cmd/tui) -> ${bin_tui}..."
  go build -ldflags="-s -w" -o "$bin_tui" ./cmd/tui/
}

# Détecter la plateforme locale
detect_host_platform() {
  local host_os
  local host_arch

  if command -v go >/dev/null 2>&1; then
    host_os="$(go env GOHOSTOS 2>/dev/null || go env GOOS)"
    host_arch="$(go env GOHOSTARCH 2>/dev/null || go env GOARCH)"
  else
    host_os="$(uname -s | tr '[:upper:]' '[:lower:]')"
    case "$(uname -m)" in
      x86_64|amd64) host_arch="amd64" ;;
      aarch64|arm64) host_arch="arm64" ;;
      armv7*|armhf) host_arch="arm" ;;
      *) host_arch="$(uname -m)" ;;
    esac
  fi
  echo "${host_os}-${host_arch}"
}

echo "======================================================"
echo "=> Build unifié d'Adytum (Web & TUI)"
echo "======================================================"

case "$TARGET" in
  all|multi)
    echo "=> Mode multi-plateformes activé (amd64, arm64, arm)"
    build_target "linux" "amd64" ""
    build_target "linux" "arm64" ""
    build_target "linux" "arm" "7"
    ;;
  amd64|x86_64)
    build_target "linux" "amd64" ""
    ;;
  arm64|aarch64|rpi|rpi64|uconsole)
    build_target "linux" "arm64" ""
    ;;
  arm|armv7|armhf|rpi32)
    build_target "linux" "arm" "7"
    ;;
  current|local)
    HOST_PLATFORM="$(detect_host_platform)"
    HOST_OS="${HOST_PLATFORM%%-*}"
    HOST_ARCH="${HOST_PLATFORM#*-}"
    build_target "$HOST_OS" "$HOST_ARCH" ""
    ;;
  *)
    echo "Cible inconnue : '$TARGET'"
    echo "Usage :"
    echo "  $0            # Compile pour la machine locale (défaut)"
    echo "  $0 all        # Compile pour toutes les plateformes (amd64, arm64, arm)"
    echo "  $0 arm64      # Compile pour Raspberry Pi 64-bit / uConsole CM4"
    echo "  $0 arm        # Compile pour Raspberry Pi 32-bit (armv7)"
    echo "  $0 amd64      # Compile pour Linux x86_64"
    exit 1
    ;;
esac

# Nettoyer d'anciens liens symboliques s'ils existent
rm -f bin/adytum bin/adytum-tui

echo "======================================================"
echo "=> Build terminé avec succès dans bin/ :"
ls -lh bin/adytum*
echo "======================================================"
