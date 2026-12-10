#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

fail=0

report_error() {
  echo "README CI check failed: $1" >&2
  fail=1
}

check_file_contains_line() {
  local file="$1"
  local pattern="$2"
  local message="$3"
  if ! grep -qE "$pattern" "$file"; then
    report_error "$message ($file)"
  fi
}

check_root_readme() {
  local file="README.md"
  check_file_contains_line "$file" '^## Packages$' "missing Packages section"
  check_file_contains_line "$file" '^\| Package \| Description \| README \|$' "missing package table header"
  if grep -q '^## Examples$' "$file"; then
    report_error "root README must not contain an Examples section"
  fi
}

check_package_readme() {
  local pkg="$1"
  local file="$pkg/README.md"

  if [[ ! -f "$file" ]]; then
    report_error "missing package README for $pkg"
    return
  fi

  check_file_contains_line "$file" "^# ${pkg}$" "missing title header"
  check_file_contains_line "$file" '^## Purpose$' "missing Purpose section"
  check_file_contains_line "$file" '^## Main APIs$' "missing Main APIs section"
  check_file_contains_line "$file" '^## Links$' "missing Links section"
  check_file_contains_line "$file" '^\| Name \| Description / Usage \|$' "Main APIs must use Name/Description table"
  check_file_contains_line "$file" '^- \[Back to package table\]\(\.\./README\.md#packages\)$' "missing back-link to root package table"

  if grep -q '^## Example$' "$file"; then
    report_error "package README must not contain an Example section ($file)"
  fi

  while IFS='|' read -r _ col1 col2 _; do
    local name_cell
    name_cell="$(echo "$col1" | xargs)"

    [[ -z "$name_cell" ]] && continue
    [[ "$name_cell" == "Name" ]] && continue
    [[ "$name_cell" == "---" ]] && continue

    if ! printf '%s' "$name_cell" | grep -Eq '^\[[^]]+\]\([^)]+\)$'; then
      report_error "Main APIs Name cell must be a markdown link ($file: $name_cell)"
      continue
    fi

    local target
    target="$(echo "$name_cell" | sed -E 's/^\[[^]]+\]\(([^)]+)\)$/\1/')"

    if ! printf '%s' "$target" | grep -Eq '^[^#]+_test\.go#L[0-9]+$'; then
      report_error "Main APIs links must target unit test lines (for example: file_test.go#L10) ($file: $target)"
      continue
    fi

    local target_file
    target_file="${target%%#*}"

    local target_line
    target_line="$(echo "$target" | sed -E 's/^.*#L([0-9]+)$/\1/')"

    if [[ ! -f "$pkg/$target_file" ]]; then
      report_error "linked unit test file does not exist ($file: $pkg/$target_file)"
      continue
    fi

    local max_line
    max_line="$(wc -l < "$pkg/$target_file" | tr -d ' ')"
    if (( target_line < 1 || target_line > max_line )); then
      report_error "linked line number is out of range ($file: $target)"
    fi
  done < <(awk '
    /^## Main APIs$/ {in_section=1; next}
    /^## / && in_section {exit}
    in_section && /^\|/ {print}
  ' "$file")
}

check_root_readme

packages=(
  aws
  bufio
  byte
  concurrency
  config
  csv
  digest
  file
  http
  math
  memory
  retry
  time
  validate
)

for pkg in "${packages[@]}"; do
  check_package_readme "$pkg"
done

if [[ "$fail" -ne 0 ]]; then
  exit 1
fi

echo "README CI check passed"
