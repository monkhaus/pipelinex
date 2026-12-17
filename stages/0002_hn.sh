#!/usr/bin/env bash
set -euo pipefail

seed=$(tr -d '[:space:]')
id=$(( (10#${seed: -8}) % 42000000 + 1 ))

for _ in {1..10}; do
  item=$(curl -fsSL "https://hacker-news.firebaseio.com/v0/item/${id}.json")

  if jq -e 'type == "object" and (.deleted // false | not) and (.dead // false | not) and ((.title // "") != "" or (.text // "") != "")' <<< "$item" > /dev/null; then
    jq --arg url "https://news.ycombinator.com/item?id=${id}" '{hn_url: $url} + .' <<< "$item"
    exit 0
  fi

  id=$(( id + 1 ))
done

echo "No valid HN item found after 10 attempts" >&2
exit 1
