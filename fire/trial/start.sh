#!/usr/bin/env bash
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
# Starts the made-up tablet that the workflow has put together, new as from the shop, and waits until Android stands. The word after it
# says what draws its screen, for there is no graphics card here: swiftshader, lavapipe or swangle (emulator -help-gpu). With "plain" after
# it, web views are told to draw nothing in 3D, as on a tablet that cannot.
set -e
export ANDROID_USER_HOME="$HOME/.android" ANDROID_EMULATOR_HOME="$HOME/.android" ANDROID_AVD_HOME="$HOME/.android/avd"
SAID="$RUNNER_TEMP/shots/emulator-$1.txt"; mkdir -p "$RUNNER_TEMP/shots"
"$ANDROID_HOME/platform-tools/adb" start-server > /dev/null 2>&1 || true
nohup bash -c '"$@"; echo "the emulator ended with status $? at $(date +%T)"' - "$ANDROID_HOME/emulator/emulator" -avd iter -no-window -gpu "$1" -no-snapshot -wipe-data -noaudio -no-boot-anim -camera-back none -camera-front none -no-metrics > "$SAID" 2>&1 &
TABLET=$!
up() { [ "$("$ANDROID_HOME/platform-tools/adb" shell getprop sys.boot_completed 2>/dev/null | tr -d '\r')" = 1 ]; }
for i in $(seq 1 180); do
  up && break
  kill -0 $TABLET 2>/dev/null || { echo "the made-up tablet did not start (drawn by $1)"; cat "$SAID"; exit 1; }
  sleep 2
done
up
if [ "$2" = plain ]; then
  "$ANDROID_HOME/platform-tools/adb" shell "echo '_ --disable-3d-apis --disable-webgl --disable-webgl2' > /data/local/tmp/webview-command-line; chmod 644 /data/local/tmp/webview-command-line; getprop ro.build.type"
fi
echo "a tablet drawn by $1 is up after about $((i * 2)) s"
