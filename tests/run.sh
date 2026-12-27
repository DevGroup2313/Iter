#!/bin/bash
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Every test of the page, three at a time. NODE_PATH must reach Playwright.
cd "$(dirname "$0")/.." || exit 1
python3 -I tools/words.py > /dev/null || exit 1
python3 -I tests/t_page.py || exit 1
printf '%s\n' "t_globe.js rest" "t_words.js en,fr" "t_words.js ht,es" "t_words.js pt,it" "t_words.js nl,de" "t_tunnel.js win" "t_tunnel.js mac" "t_tunnel.js fire" "t_tunnel.js own" "t_tunnel.js none" "t_studio.js" "t_keys.js" "t_globe.js data" "t_globe.js hand" "t_globe.js opens" "t_globe.js calm" "t_globe.js lost" "t_globe.js flat" "t_fit.js" \
  | xargs -P 3 -L 1 sh -c 'node tests/$0 $1 || exit 255'
