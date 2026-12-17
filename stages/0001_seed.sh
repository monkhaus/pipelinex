#!/usr/bin/env bash
set -euo pipefail

if [ ! -t 0 ]; then
  input=$(cat)
  if [ -n "$input" ]; then
    printf '%s\n' "$input"
    exit 0
  fi
fi

od -An -N8 -tu8 /dev/urandom | tr -d ' '