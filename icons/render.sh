#!/bin/sh
# Отрисовать icons/*.svg в PNG 64×64 (они вшиваются в бинарник через go:embed)
# и собрать preview.png на тёмном фоне для README — иконки белые.
# rsvg-convert и ImageMagick берутся из контейнера, на хост ничего не ставится.
set -eu
cd "$(dirname "$0")"
docker run --rm -e OWNER="$(id -u):$(id -g)" -v "$PWD:/icons" -w /icons alpine:3.22 sh -c '
  apk add -q --no-cache rsvg-convert imagemagick >/dev/null
  for f in *.svg; do rsvg-convert -w 64 -h 64 "$f" -o "${f%.svg}.png"; done
  magick idle.png sync.png error.png unknown.png -background "#1e1e1e" -alpha remove -alpha off \
    -bordercolor "#1e1e1e" -border 12 +append preview.png
  chown "$OWNER" *.png'
