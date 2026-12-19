#!/usr/bin/env bash
# 相見積もり比較アプリ(デスクトップ版)のexeを作る。
#   bash desktop/build.sh
# → desktop/dist/相見積もり比較.exe (Windows 64bit / この1ファイルだけで動く)
#
# 必要なもの: Go 1.22以上, Node.js(npm), Python3 + Pillow, go-winres
#   go install github.com/tc-hib/go-winres@v0.3.3
# web/index.html を直したら、このスクリプトをもう一度実行すれば最新版のexeになる。
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
root=$(dirname "$here")
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
winres=${GO_WINRES:-$(command -v go-winres || echo "$(go env GOPATH)/bin/go-winres")}

echo "== 読取りエンジンを取得(版を固定)"
npm install --silent --no-audit --no-fund --prefix "$work" \
  pdfjs-dist@3.11.174 tesseract.js@5.1.1 tesseract.js-core@5.1.1 \
  @techstark/opencv-js@4.10.0-release.1 \
  @tesseract.js-data/eng@1.0.0 @tesseract.js-data/jpn@1.0.0

echo "== アイコンと画面一式を組み立て"
python3 "$here/make_icon.py" "$work/icon"
python3 -I "$here/assemble.py" "$root/web/index.html" "$work/node_modules" "$work/icon" "$here/app"

ver=$(grep -o '版 [0-9]\{4\}-[0-9]\{2\}-[0-9]\{2\}[a-z]*' "$root/web/index.html" | head -1 | cut -d' ' -f2)
echo "== exeを作成(版 $ver)"
cd "$here"
"$winres" simply --arch amd64 --manifest gui --icon "$work/icon/icon.png" \
  --product-name "相見積もり比較アプリ" --file-description "相見積もり比較アプリ" \
  --product-version "$ver" --file-version "1.0.0.0" --original-filename "相見積もり比較.exe"
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -H=windowsgui -X main.version=$ver" -o "dist/相見積もり比較.exe" .
ls -la dist
