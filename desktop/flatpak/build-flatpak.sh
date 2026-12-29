#!/bin/sh
# Builds dist/InkframeStudio.flatpak. Needs flatpak and flatpak-builder.
set -eu
cd "$(dirname "$0")"
APP=io.github.OpenReleaseGit.InkframeStudio
REPO=../linux-build/flatpak-repo
flatpak-builder --user --force-clean --install-deps-from=flathub --repo="$REPO" ../linux-build/flatpak-build "$APP.yml"
mkdir -p ../../dist
flatpak build-bundle "$REPO" ../../dist/InkframeStudio.flatpak "$APP"
echo "Built ../../dist/InkframeStudio.flatpak"
