#!/usr/bin/env bash
# ==============================================================================
# export-env.sh — Chargement et export des variables d'environnement Adytum
#
# Utilisation :
#   1. Charger dans la session shell active (Recommandé) :
#        source scripts/export-env.sh <fichier_env>
#        ou : . scripts/export-env.sh <fichier_env>
#        Exemple : source scripts/export-env.sh .env
#
#   2. Via eval :
#        eval $(./scripts/export-env.sh <fichier_env>)
#
#   3. Exécuter directement une commande avec l'environnement chargé :
#        ./scripts/export-env.sh <fichier_env> -- <commande> [args...]
#        Exemple : ./scripts/export-env.sh .env -- ./bin/adytum-linux-amd64
# ==============================================================================

# Détecter si le script est "sourcé" ou exécuté dans un sous-shell
is_sourced() {
  if [[ -n "${ZSH_VERSION:-}" ]]; then
    [[ "$ZSH_EVAL_CONTEXT" =~ :file$ ]]
  else
    [[ "${BASH_SOURCE[0]}" != "${0}" ]]
  fi
}

exit_with_error() {
  echo "$1" >&2
  if ! is_sourced; then
    exit 1
  else
    return 1 2>/dev/null || exit 1
  fi
}

# Répertoire racine du projet
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" >/dev/null 2>&1 && pwd)"
ROOT_DIR="$(cd "${SCRIPT_DIR}/.." >/dev/null 2>&1 && pwd)"

# Déterminer le fichier d'environnement cible
ENV_FILE=""
COMMAND_ARGS=()

while [[ $# -gt 0 ]]; do
  case "$1" in
    --)
      shift
      COMMAND_ARGS=("$@")
      break
      ;;
    -e|--env|--env-file)
      ENV_FILE="$2"
      shift 2
      ;;
    --env=*|--env-file=*)
      ENV_FILE="${1#*=}"
      shift
      ;;
    *)
      if [[ -z "$ENV_FILE" && ! -x "$1" && ("$1" == *.env* || -f "$1" || -f "${ROOT_DIR}/$1") ]]; then
        ENV_FILE="$1"
        shift
      elif [[ -z "$ENV_FILE" && ${#COMMAND_ARGS[@]} -eq 0 && "$1" != -* ]]; then
        ENV_FILE="$1"
        shift
      else
        COMMAND_ARGS=("$@")
        break
      fi
      ;;
  esac
done

# Validation stricte du fichier d'environnement
if [[ -z "$ENV_FILE" ]]; then
  exit_with_error "=> ERREUR : Aucun fichier d'environnement spécifié.
=> Usage : source scripts/export-env.sh <fichier_env>
           ./scripts/export-env.sh <fichier_env> -- <commande> [args...]"
fi

# Normaliser le chemin et vérifier l'existence
if [[ ! "$ENV_FILE" = /* && -f "${ROOT_DIR}/${ENV_FILE}" ]]; then
  ENV_FILE="${ROOT_DIR}/${ENV_FILE}"
elif [[ ! -f "$ENV_FILE" ]]; then
  exit_with_error "=> ERREUR : Le fichier d'environnement '$ENV_FILE' est introuvable."
fi

# Lecture et export des variables
COUNT=0
VARS=()

while IFS= read -r line || [[ -n "$line" ]]; do
  # Supprimer le retour chariot éventuel (\r pour compatibilité Windows/DOS)
  line="${line%$'\r'}"

  # Ignorer les lignes vides et les commentaires
  [[ -z "$line" || "$line" =~ ^[[:space:]]*# ]] && continue

  # Ignorer les lignes ne contenant pas de '='
  [[ "$line" != *"="* ]] && continue

  # Extraire la clé et la valeur
  key="${line%%=*}"
  value="${line#*=}"

  # Nettoyer les espaces superflus autour de la clé
  key="${key#"${key%%[![:space:]]*}"}"
  key="${key%"${key##*[![:space:]]}"}"

  # Valider que le nom de la variable est un identifiant valide
  [[ ! "$key" =~ ^[a-zA-Z_][a-zA-Z0-9_]*$ ]] && continue

  # Retirer les guillemets simples ou doubles englobants si présents
  if [[ "$value" =~ ^\"(.*)\"$ ]]; then
    value="${BASH_REMATCH[1]}"
  elif [[ "$value" =~ ^\'(.*)\'$ ]]; then
    value="${BASH_REMATCH[1]}"
  else
    # Pour les valeurs non quotées, retirer les espaces superflus en début et fin
    value="${value#"${value%%[![:space:]]*}"}"
    value="${value%"${value##*[![:space:]]}"}"
  fi

  # Exporter la variable dans le contexte courant
  export "$key"="$value"
  VARS+=("$key")
  COUNT=$((COUNT + 1))
done < "$ENV_FILE"

# Comportement selon le mode d'appel
if [[ ${#COMMAND_ARGS[@]} -gt 0 ]]; then
  # Mode 3 : Exécution d'une commande enfant avec l'environnement chargé
  echo "=> [INFO] $COUNT variables chargées depuis $(basename "$ENV_FILE"). Exécution : ${COMMAND_ARGS[*]}" >&2
  exec "${COMMAND_ARGS[@]}"
elif is_sourced; then
  # Mode 1 : Script sourcé dans le shell parent
  echo "=> [OK] $COUNT variable(s) exportée(s) depuis $(basename "$ENV_FILE") dans votre session shell."
else
  # Mode 2 : Script exécuté directement sans commande
  # On affiche les déclarations export pour eval, et une note d'utilisation sur stderr
  for key in "${VARS[@]}"; do
    val="${!key}"
    # Échapper les guillemets simples pour eval sécurisé
    escaped_val="${val//\'/\'\\\'\'}"
    printf "export %s='%s'\n" "$key" "$escaped_val"
  done
  echo "" >&2
  echo "# ===========================================================================" >&2
  echo "# [NOTE] Ce script a été exécuté dans un sous-shell (child process)." >&2
  echo "# Pour que ces $COUNT variables soient actives dans votre terminal actuel, faites :" >&2
  echo "#   source scripts/export-env.sh $(basename "$ENV_FILE")" >&2
  echo "# ou :" >&2
  echo "#   eval \$(./scripts/export-env.sh $(basename "$ENV_FILE"))" >&2
  echo "# ou lancez directement votre binaire :" >&2
  echo "#   ./scripts/export-env.sh $(basename "$ENV_FILE") -- ./bin/adytum-linux-amd64" >&2
  echo "# ===========================================================================" >&2
fi
