#!/usr/bin/env bash
set -euo pipefail

# setup-go-private.sh
# Configure Go to treat a GitLab namespace as private so 'go get' can fetch private modules.
# Also optionally configure git to authenticate to GitLab using either a Personal Access Token (HTTPS)
# or SSH for that namespace.
#
# Defaults target the repo:
#   https://gitlab.com/core9690527/platform/go-universe.git
#
# Usage examples:
#   scripts/setup-go-private.sh                                # set GOPRIVATE/GONOPROXY/GONOSUMDB for gitlab.com/core9690527/*
#   scripts/setup-go-private.sh --token $GITLAB_TOKEN          # also configure git HTTPS with PAT for that namespace
#   scripts/setup-go-private.sh --ssh                          # instead configure git to use SSH for that namespace
#   scripts/setup-go-private.sh --host gitlab.com --owner core9690527
#
# Notes:
# - When using --token, you need a GitLab token with 'read_api' or 'read_repository'.
#   You can also pass --token <VALUE> directly.
# - This script appends to existing Go env values instead of overwriting.

HOST="gitlab.com"
OWNER="core9690527"
TOKEN=""
USE_SSH=false

print_help() {
  cat <<EOF
Configure Go private module settings and optional Git auth for a GitLab namespace.

Options:
  --host <host>          Git host (default: gitlab.com)
  --owner <namespace>    GitLab namespace/owner (default: core9690527)
  --token [value]        Configure git to use a GitLab Personal Access Token for HTTPS.
                         If value is omitted, reads from GITLAB_TOKEN env var.
  --ssh                  Configure git to use SSH for this namespace instead of HTTPS.
  -h, --help             Show this help and exit.

Examples:
  scripts/setup-go-private.sh
  scripts/setup-go-private.sh --token "<PAT>"
  scripts/setup-go-private.sh --ssh
EOF
}

# Parse args
while [[ $# -gt 0 ]]; do
  case "$1" in
    --host)
      HOST="${2:-}"; shift 2 ;;
    --owner)
      OWNER="${2:-}"; shift 2 ;;
    --token)
      if [[ ${2:-} != "" && ${2:-} != --* ]]; then
        TOKEN="$2"; shift 2
      else
        TOKEN="${GITLAB_TOKEN:-}"; shift 1
      fi ;;
    --ssh)
      USE_SSH=true; shift 1 ;;
    -h|--help)
      print_help; exit 0 ;;
    *)
      echo "Unknown option: $1" >&2
      print_help
      exit 1 ;;
  esac
done

if ! command -v go >/dev/null 2>&1; then
  echo "Error: Go is not installed or not on PATH" >&2
  exit 1
fi

NAMESPACE_PATTERN="${HOST}/${OWNER}/*"

append_go_env() {
  local key="$1"
  local pattern="$2"
  local current
  current="$(go env "$key" || true)"
  if [[ -z "$current" ]]; then
    go env -w "$key=$pattern"
  else
    # Only append if not already present
    if [[ ",$current," != *",$pattern,"* ]]; then
      go env -w "$key=${current},${pattern}"
    fi
  fi
}

# Configure Go envs
append_go_env GOPRIVATE "$NAMESPACE_PATTERN"
append_go_env GONOPROXY "$NAMESPACE_PATTERN"
append_go_env GONOSUMDB "$NAMESPACE_PATTERN"

# Optional Git configuration for auth
if $USE_SSH; then
  # Prefer SSH for this namespace
  # Map https://HOST/OWNER/* -> git@HOST:OWNER/*
  git config --global url."git@${HOST}:${OWNER}/".insteadOf "https://${HOST}/${OWNER}/"
  echo "Configured git to use SSH for https://${HOST}/${OWNER}/..."
elif [[ -n "$TOKEN" ]]; then
  # Configure HTTPS with token for just this namespace
  # Map https://HOST/OWNER/* -> https://oauth2:TOKEN@HOST/OWNER/*
  git config --global url."https://oauth2:${TOKEN}@${HOST}/${OWNER}/".insteadOf "https://${HOST}/${OWNER}/"
  echo "Configured git to use HTTPS with token for https://${HOST}/${OWNER}/..."
else
  echo "Skipped git auth configuration (no --ssh or --token provided)."
fi

# Show resulting Go envs
echo "Done. Current Go private settings:"
go env GOPRIVATE

go env GONOPROXY

go env GONOSUMDB
