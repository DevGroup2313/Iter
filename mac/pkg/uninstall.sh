#!/bin/sh
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Takes Iter off this Mac: its helper, which first gives back what it held, its window, and everything it kept.
#   sudo sh "/Library/Application Support/Iter/uninstall.sh"
[ "$(/usr/bin/id -u)" = 0 ] || { echo "Please put sudo before it."; exit 1; }
/usr/bin/pkill -f '^/Applications/Iter.app/Contents/MacOS/Iter' 2>/dev/null
/Library/PrivilegedHelperTools/app.iter.tunnel uninstall
/bin/rm -rf /Applications/Iter.app
echo "Iter is taken off this Mac."
