#!/usr/bin/env python3
# ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
"""Puts a finished program or app where people find it, as the owner's other apps do.

    python release/publish.py <file> <label> [note]

1. The Releases page: one release (tag "latest") for every device, whose name says the newest build, the devices that have it and its day:
   "Iter 1.0 build 4 for Windows, Mac and Fire tablet (1 January 2027)". The file replaces the older copy of the same name; the
   notes say what each file is, how to install it, its build and its SHA-256.
2. The builds/ folder of main: the same file, so that it can be downloaded from the repository's front page. That commit carries
   [skip ci], and it is made only while main still holds the sources the file was built from.

Each device's file has its own sources (WHOLE and its own folder), so a change for one device never holds back another's file.

Run by the GitHub workflows, with the workflow's own token (the gh command and git)."""
import hashlib, os, re, subprocess, sys, tempfile, time

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
TAG = "latest"
WHOLE = ["src", "assets", "core", "build.py", "LICENCE.txt", "THIRD_PARTY_NOTICES.txt"]      # what every file is built from
OWN = {"Iter-Windows-Setup.exe": "windows", "Iter-Android-Fire.apk": "fire", "Iter-Mac.pkg": "mac", "Iter-iPhone-iPad.ipa": "apple"}  # and the folder of its own
DEVICES = [("Iter-Windows-Setup.exe", "Windows"), ("Iter-Mac.pkg", "Mac"), ("Iter-iPhone-iPad.ipa", "iPhone and iPad"), ("Iter-Android-Fire.apk", "Fire tablet")]
MONTHS = "January February March April May June July August September October November December".split()

FILES = [
    ("Iter-Windows-Setup.exe", "**Windows** 10 and 11 (64 bit): the installer.",
     "Double-click it. Windows asks once for an administrator's yes, because the part that owns the tunnel is a service of the computer. If Edge "
     "says the file is not commonly downloaded: the three dots, Keep, Show more, Keep anyway. If Windows shows \"Windows protected your PC\": More "
     "info, Run anyway. To update, run a newer one; the files and settings stay."),
    ("Iter-Android-Fire.apk", "**The Fire tablet** and other Android tablets.",
     "Copy it into the tablet's Download folder, or download it on the tablet. Open Files, tap it, then Install. The first time, allow apps from "
     "unknown sources; the first time it connects, the tablet asks whether Iter may set up a VPN."),
    ("Iter-Mac.pkg", "**Mac**, with Apple silicon or an Intel processor (macOS 12 and later): the installer.",
     "Double-click it. The first time, macOS says it cannot check it: open System Settings, Privacy & Security, scroll down, click Open Anyway, "
     "then Open. The installer asks for your Mac's password once, because the part that owns the tunnel runs as the Mac's administrator. Iter then "
     "opens, and its seal stands in the menu bar. To update, run a newer one, also while Iter is on: the internet stays blocked in between. To "
     "take Iter off, put it in the Trash: a minute later its other parts take themselves off the Mac."),
    ("Iter-iPhone-iPad.ipa", "**iPhone and iPad**: one file for both.",
     "Not signed yet: Apple runs its tunnel only once it is signed through the Apple Developer Program."),
]
KNOWN = [f[0] for f in FILES]
BOT = ("github-actions[bot]", "41898282+github-actions[bot]@users.noreply.github.com")


def gh(*args, capture=False):
    return subprocess.run(["gh", *args], capture_output=capture, text=True, encoding="utf-8")


def git(*args, env=None):
    return subprocess.run(["git", *args], capture_output=True, text=True, encoding="utf-8", cwd=ROOT, env=env)


def git_out(*args, env=None):
    r = git(*args, env=env)
    if r.returncode != 0:
        raise RuntimeError("git %s: %s" % (" ".join(args[:2]), (r.stderr or "").strip()[:300]))
    return r.stdout.strip()


def sources(commit, name):
    return git_out("ls-tree", commit, *WHOLE, OWN[name])


def title(lines, assets):
    """the newest build, the devices that have it, and its day"""
    has = {}
    for name, device in DEVICES:
        m = re.search(r"build (\d+) \((\d{4})-(\d\d)-(\d\d)\)", lines.get(name, ""))
        if m and name in assets:
            has.setdefault(int(m[1]), []).append((device, m.groups()[1:]))
    if not has:
        return "Iter"
    build = max(has)
    names = [d for d, _ in has[build]]
    y, m, d = max(day for _, day in has[build])
    return "Iter 1.0 build %d for %s (%d %s %s)" % (build, " and ".join([", ".join(names[:-1])] * (len(names) > 1) + names[-1:]), int(d), MONTHS[int(m) - 1], y)


def notes(lines, assets):
    out = ["Iter opens a private tunnel, a VPN, to a server in the country you choose. It speaks eight languages, and it works with Mullvad, Proton VPN "
           "or a server of your own: load the WireGuard file they give you.", "", "| File | For | How to install |", "| --- | --- | --- |"]
    out += ["| **%s** | %s | %s |" % f for f in FILES if f[0] in assets]
    out += ["", "The same files are in this repository's **builds** folder.", "", "**Each file** (the build number also shows in Iter, under About):"]
    out += [lines[f] for f in KNOWN + sorted(set(lines) - set(KNOWN)) if f in lines and f in assets]
    return "\n".join(out) + "\n"


def to_builds(path, build, made_from):
    branch = os.environ.get("GITHUB_REF_NAME", "")
    if not branch or os.environ.get("GITHUB_REF_TYPE", "branch") != "branch":
        print("Not built from a branch: builds/ is left as it is.")
        return
    name = os.path.basename(path)
    env = dict(os.environ, GIT_AUTHOR_NAME=BOT[0], GIT_AUTHOR_EMAIL=BOT[1], GIT_COMMITTER_NAME=BOT[0], GIT_COMMITTER_EMAIL=BOT[1])
    index = os.path.join(tempfile.mkdtemp(), "index")
    for attempt in range(6):
        time.sleep(6 * attempt)
        try:
            if git("fetch", "-q", "--depth=1", "origin", branch).returncode != 0:
                print("git fetch failed; trying again.")
                continue
            tip = git_out("rev-parse", "FETCH_HEAD")
            if sources(tip, name) != made_from:
                print("The branch already holds newer sources; builds/ waits for their build.")
                return
            blob = git_out("hash-object", "-w", "--no-filters", path)
            ienv = dict(env, GIT_INDEX_FILE=index)
            git_out("read-tree", tip, env=ienv)
            git_out("update-index", "--add", "--cacheinfo", "100644,%s,builds/%s" % (blob, name), env=ienv)
            tree = git_out("write-tree", env=ienv)
            if tree == git_out("rev-parse", tip + "^{tree}"):
                print("builds/%s already holds this file." % name)
                return
            commit = git_out("commit-tree", tree, "-p", tip, "-m", "builds/%s: Iter build %s, ready to download [skip ci]" % (name, build), env=env)
            r = git("push", "-q", "origin", "%s:refs/heads/%s" % (commit, branch))
            if r.returncode == 0:
                print("builds/%s is on %s (commit %s)." % (name, branch, commit[:7]))
                return
            print("git push was refused (%s); trying again." % (r.stderr or "").strip()[:200])
        except Exception as e:
            print("builds/: %s; trying again." % e)
    print("::warning::builds/%s could not be committed. The file is on the Releases page." % name)


def main():
    path, label = sys.argv[1], sys.argv[2]
    note = sys.argv[3] if len(sys.argv) > 3 else ""
    text = open(os.path.join(ROOT, "build.py"), encoding="utf-8").read()
    build, date = re.search(r'^BUILD = "(\d+)"', text, re.M)[1], re.search(r'^DATE = .*"(\d{4}-\d\d-\d\d)"$', text, re.M)[1]
    sha = os.environ.get("GITHUB_SHA", "") or git_out("rev-parse", "HEAD")
    name = os.path.basename(path)
    with open(path, "rb") as f:
        digest = hashlib.sha256(f.read()).hexdigest()
    tmp = tempfile.mkdtemp()

    if git("tag", "-f", TAG, sha).returncode == 0 and git("push", "-f", "origin", "refs/tags/" + TAG).returncode != 0:
        print("(the tag could not be moved; the release stays where it is, and its files are still replaced)")
    if gh("release", "view", TAG, capture=True).returncode != 0:
        gh("release", "create", TAG, "--target", sha, "--title", "Iter", "--notes", "Building...", "--latest")
    for wait in (0, 15, 30, 60):
        time.sleep(wait)
        if gh("release", "upload", TAG, path, "--clobber").returncode == 0:
            break
        print("GitHub did not accept the file; trying again.")
    else:
        sys.exit("GitHub did not accept %s after four tries. If an error above says 403, the cure is Settings, Actions, General, Workflow "
                 "permissions: Read and write." % name)

    # one line for each file, kept from the page as it was, this file's replaced; read again after each writing, since another device's build may write too
    line = "* `%s`: %s, Iter 1.0 build %s (%s), commit %s, SHA-256 `%s`%s" % (name, label, build, date, sha[:7], digest, ". " + note if note else "")
    for again in range(4):
        r = gh("release", "view", TAG, "--json", "assets,body,name", "-q", '(.assets | map(.name) | join("|")), .name, .body', capture=True)
        first, _, rest = r.stdout.partition("\n")
        called, _, body = rest.partition("\n")
        lines = {m[1]: m[0] for m in re.finditer(r"^\* `([^`]+)`: .*$", body, re.M)}
        assets = set(first.split("|")) | {name}
        if again and lines.get(name) == line and called == title(lines, assets):
            break
        lines[name] = line
        page = os.path.join(tmp, "notes.md")
        with open(page, "w", encoding="utf-8", newline="\n") as f:
            f.write(notes(lines, assets))
        gh("release", "edit", TAG, "--title", title(lines, assets), "--notes-file", page, "--latest")
        time.sleep(5)
    print(line)
    summary = os.environ.get("GITHUB_STEP_SUMMARY")
    if summary:
        with open(summary, "a", encoding="utf-8") as f:
            repo = os.environ.get("GITHUB_REPOSITORY", "DevGroup2313/Iter")
            f.write("### On the Releases page\n\n%s\n\n**Download:** [%s](https://github.com/%s/releases/latest/download/%s) · "
                    "[every device on the Releases page](https://github.com/%s/releases/latest) · or under Artifacts on this page\n"
                    % (line, name, repo, name, repo))
    to_builds(path, build, sources(sha, name))


if __name__ == "__main__":
    main()
