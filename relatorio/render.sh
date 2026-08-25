#!/bin/sh
# Gera o PDF do relatório a partir de relatorio.html.
# Baixa as fontes (OFL) na primeira execução. Requer Chrome instalado.
set -e
cd "$(dirname "$0")"

CHROME="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
[ -x "$CHROME" ] || CHROME="$(command -v google-chrome || command -v chromium || true)"
[ -n "$CHROME" ] && [ -x "$CHROME" ] || { echo "Chrome não encontrado."; exit 1; }

JBM="https://github.com/JetBrains/JetBrainsMono/raw/master/fonts/ttf"
GF="https://raw.githubusercontent.com/google/fonts/main/ofl/newsreader"

if [ ! -d fonts ]; then
  echo "Baixando fontes (JetBrains Mono + Newsreader, ambas OFL)..."
  mkdir -p fonts
  for w in Regular Medium Bold ExtraBold; do
    curl -sfL "$JBM/JetBrainsMono-$w.ttf" -o "fonts/JBM-$w.ttf"
  done
  curl -sfL "$GF/Newsreader%5Bopsz%2Cwght%5D.ttf"        -o fonts/Newsreader.ttf
  curl -sfL "$GF/Newsreader-Italic%5Bopsz%2Cwght%5D.ttf" -o fonts/Newsreader-Italic.ttf
fi

OUT="${1:-programmers-log-relatorio.pdf}"
"$CHROME" --headless --disable-gpu --no-sandbox \
  --allow-file-access-from-files --no-pdf-header-footer \
  --virtual-time-budget=9000 \
  --print-to-pdf="$OUT" "file://$PWD/relatorio.html" >/dev/null 2>&1

echo "OK: $OUT"
