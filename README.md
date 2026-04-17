# Scraper

Simple scraper program to support bookmarking with https://github.com/marcelbeumer/gonotes.

## Usage with gonotes

```sh
bookmark https://example.com 'bookmark/ai, backlog/p1'
```

Save this as `bookmark` somewhere on your `PATH`:

```sh
#!/bin/sh
url="$1"
tags="$2"
command -v jq >/dev/null 2>&1 || { echo "please install jq" >&2; exit 1; }
data=$(scraper "$url") || exit 1
title=$(echo "$data" | jq -r '.title // "untitled"')
desc=$(echo "$data" | jq -r '.description // "(no description)"')
printf '\n%s\n' "$desc" | gonotes new -T "$tags" -t "$title" -Fk href -Fv "$url" -
```
