#!/usr/bin/env bash
set -euo pipefail

REPO="florentem/skinCli"
BASE_URL="https://github.com/${REPO}/releases/latest/download"

uname_s="$(uname -s)"
case "$uname_s" in
  Linux*)  os="linux"; ext="" ;;
  Darwin*) os="darwin"; ext="" ;;
  MINGW*|MSYS*|CYGWIN*) os="windows"; ext=".exe" ;;
  *)
    echo "Unsupported OS: $uname_s" >&2
    exit 1
    ;;
esac

uname_m="$(uname -m)"
case "$uname_m" in
  x86_64|amd64)  arch="amd64" ;;
  aarch64|arm64) arch="arm64" ;;
  *)
    echo "Unsupported architecture: $uname_m" >&2
    exit 1
    ;;
esac

asset="skinCli-${os}-${arch}${ext}"
tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT INT TERM

bin_path="${tmp_dir}/${asset}"
sums_path="${tmp_dir}/SHA256SUMS.txt"

curl -fsSL "${BASE_URL}/${asset}" -o "$bin_path"
curl -fsSL "${BASE_URL}/SHA256SUMS.txt" -o "$sums_path"

expected="$(awk -v name="$asset" '$2 == name || $2 == ("*" name) { print $1; exit }' "$sums_path")"
if [ -z "$expected" ]; then
  echo "Checksum entry for ${asset} not found in SHA256SUMS.txt" >&2
  exit 1
fi

if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum "$bin_path" | awk '{print $1}')"
elif command -v shasum >/dev/null 2>&1; then
  actual="$(shasum -a 256 "$bin_path" | awk '{print $1}')"
else
  actual=""
fi

if [ -n "$actual" ] && [ "$actual" != "$expected" ]; then
  echo "Checksum mismatch for ${asset}" >&2
  exit 1
fi

chmod +x "$bin_path"
"$bin_path" apply "$@"
