#!/usr/bin/env bash
set -euo pipefail
# Use the official SDK manager instead of scraping and extracting an arbitrary ZIP.
version="${NDK_VERSION:-27.2.12479018}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 2
exec sdkmanager --install "ndk;$version"
