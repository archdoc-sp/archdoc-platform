#!/bin/sh
# Redraws the general architecture from general-architecture.py: the SVG, a PNG at 2x and a PDF for
# slides. Fonts are the app's (design/fonts); logos are Simple Icons 15.16.0 (CC0), in icons/.
# Needs Python 3 and Google Chrome.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
chrome="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
python3 -I "$here/general-architecture.py" "$here/icons" "$here/../../../design/fonts" "$here"
size=$(sed -n 's/.*viewBox="0 0 \([0-9]*\) \([0-9]*\)".*/\1,\2/p' "$here/general-architecture.svg" | head -1)
"$chrome" --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=2 --window-size="$size" \
  --screenshot="$here/general-architecture.png" "file://$here/general-architecture.html" 2>/dev/null
"$chrome" --headless=new --disable-gpu --no-pdf-header-footer \
  --print-to-pdf="$here/general-architecture.pdf" "file://$here/general-architecture.html" 2>/dev/null
rm "$here/general-architecture.html"
echo "wrote general-architecture.svg, .png and .pdf in $here"
