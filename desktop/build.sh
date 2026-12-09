#!/usr/bin/env bash
# Builds desktop/FreeSolitaire.exe (Windows, 64-bit) from the game files in the repository root.
# Needs Go 1.22+. Works on Linux, macOS and Windows (Git Bash).
set -euo pipefail
cd "$(dirname "$0")"

# 1. copy the game into web/ (embedded into the exe)
mkdir -p web
cp ../index.html ../freecell.html ../style.css ../common.js ../solver.js ../engine.js ../app.js ../fc-solver.js ../freecell.js web/
cp -r ../cards web/

# 2. build as a windowed app (the game opens in its own window, so no console window is needed)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-H=windowsgui -s -w" -o FreeSolitaire.exe .
ls -l FreeSolitaire.exe
