#!/usr/bin/env bash
set -euo pipefail

readonly MUTED='\033[90m'
readonly LATEST='\033[1;36m'
readonly RESET='\033[0m'

peek() {
  local ep="$1"
  local label="$2"
  local mode="${3:-muted}"

  local tmp
  tmp=$(mktemp)
  trap 'rm -f "$tmp"' RETURN

  cat > "$tmp"

  local color="$MUTED"
  local max_lines=3
  if [[ "$mode" == "latest" ]]; then
    color="$LATEST"
    max_lines=20
  fi

  local total_lines
  total_lines=$(wc -l < "$tmp")

  if [[ "$mode" == "latest" ]]; then
    printf "${color}========================================================================${RESET}\n" >&2
    printf "${color}★ [EP %03d] %s${RESET}\n" "$ep" "$label" >&2
    printf "${color}========================================================================${RESET}\n" >&2
  else
    printf "${color}[EP %03d] %s${RESET}\n" "$ep" "$label" >&2
  fi

  head -n "$max_lines" "$tmp" | sed 's/^/  └─▶ /' >&2

  if (( total_lines > max_lines )); then
    printf "  ${MUTED}... (%d more lines)${RESET}\n" "$(( total_lines - max_lines ))" >&2
  fi
  printf "\n" >&2

  cat "$tmp"
}

# --- THE PIPELINE ---
echo 'hello world' \
  | peek 1 "echo 'hello world'" latest \
  > /dev/null