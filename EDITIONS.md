# Iter's editions

Every build of Iter is made into every row below, in the same session (the working rule "Every edition follows every build", `CLAUDE.md`).
The release that makes a build writes each row's new build here. A row marked behind or waiting is not done.

Iter has one edition: the app itself, the same for everyone. It has no full, gift, demo or committee edition, and no other app carries a
copy of it.

| Edition | Where it lives | Devices | Build | Made by | Checked by |
| --- | --- | --- | --- | --- | --- |
| Iter for Windows | `Iter-Windows-Setup.exe`: the Releases page, `builds/`, and `iter-windows` on the build's page under Actions | Windows 10 and 11 (64 bit) | 4 (1 January 2027) | `.github/workflows/windows.yml` | its trial with a real tunnel on GitHub's Windows machine; the file downloads |
| Iter for the Mac | `Iter-Mac.pkg`: the Releases page, `builds/`, and `iter-mac` on the build's page under Actions | macOS 12 and later, Apple silicon and Intel | 4 (1 January 2027) | `.github/workflows/mac.yml` | its trial with a real tunnel on GitHub's Macs, macOS 15 on both kinds and macOS 26; the file downloads |
| Iter for the Fire tablet | `Iter-Android-Fire.apk`: the Releases page, `builds/`, and `iter-fire-tablet` on the build's page under Actions | Fire OS 7 and 8, and other Android tablets from Android 7 | 4 (1 January 2027) | `.github/workflows/fire.yml` | its trial with a real tunnel on GitHub's made-up tablets, Android 9 and 11 as the Fire tablets have them; the file downloads |
| Iter for iPhone and iPad | nowhere yet | iPhone and iPad | waiting | not made yet | Apple runs a VPN's tunnel only in an app signed through the Apple Developer Program, Apple's paid membership |
