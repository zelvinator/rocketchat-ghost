#!/bin/sh
# Download the latest rocketchat-mcp release for your system.
# Works on Linux and macOS.
set -eu

repo=zelvinator/rocketchat-mcp
version=$(curl -fsSL "https://api.github.com/repos/$repo/releases/latest" |
  sed -n 's|.*"tag_name": *"v\([^"]*\)".*|\1|p')
if [ -z "$version" ]; then
  echo "cannot read the latest release version" >&2
  exit 1
fi

case $(uname -s) in
  Linux)  os=linux ;;
  Darwin) os=darwin ;;
  *) echo "unsupported OS: $(uname -s)" >&2; exit 1 ;;
esac

case $(uname -m) in
  x86_64|amd64)  arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) echo "unsupported CPU: $(uname -m)" >&2; exit 1 ;;
esac

dir="rocketchat-mcp_${version}_${os}_${arch}"
curl -fsSL -O "https://github.com/$repo/releases/latest/download/${dir}.tar.gz"
tar -xzf "${dir}.tar.gz"

echo "binary: $PWD/$dir/rocketchat-mcp"
