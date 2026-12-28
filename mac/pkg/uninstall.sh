#!/bin/sh
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Takes Iter off this Mac: its helper (which gives back what it held as it ends), its window, and its folder, its key with it (and a key an earlier Iter kept in the keychain).
#   sudo sh "/Library/Application Support/Iter/uninstall.sh"
/bin/launchctl bootout system/app.iter.tunnel 2>/dev/null || true
/bin/rm -f /Library/LaunchDaemons/app.iter.tunnel.plist /Library/PrivilegedHelperTools/app.iter.tunnel /var/run/app.iter.tunnel.sock
/sbin/pfctl -a com.apple/000.Iter -F all 2>/dev/null || true
echo "remove State:/Network/Service/app.iter.tunnel/DNS" | /usr/sbin/scutil 2>/dev/null || true
/usr/bin/security delete-generic-password -a seal -s app.iter.tunnel /Library/Keychains/System.keychain >/dev/null 2>&1 || true
/bin/rm -rf /Applications/Iter.app "/Library/Application Support/Iter"
/usr/sbin/pkgutil --forget app.iter.pkg >/dev/null 2>&1 || true
echo "Iter is taken off this Mac."
