/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   What every test shares: a browser, a page of Iter opened in it with nothing kept, and a count of what was right and wrong. */
"use strict";
const path = require("path"), http = require("http"), fs = require("fs"), { chromium } = require("playwright"), { execFileSync } = require("child_process");
const ROOT = path.dirname(__dirname);
exports.APP = path.join(ROOT, "app", "Iter.html"); exports.PREVIEW = path.join(ROOT, "preview", "Iter_preview.html"); exports.ROOT = ROOT;
exports.words = () => JSON.parse(execFileSync("python3", ["-I", path.join(ROOT, "tools", "words.py"), "--json"], { maxBuffer: 1e8 }).toString());
exports.BUILD = fs.readFileSync(path.join(ROOT, "build.py"), "utf8").match(/^BUILD = "(\d+)"/m)[1];
exports.LANGS = ["en", "fr", "ht", "es", "pt", "it", "nl", "de"];
let right = 0, wrong = 0, site = "";
/* the page is served from an address of its own, as every program of Iter does: a browser may forget what a page opened straight from a
   file has kept */
const server = http.createServer((q, a) => { const f = { "/app": exports.APP, "/preview": exports.PREVIEW }[q.url]; if (!f) { a.writeHead(404); a.end(); return; } a.writeHead(200, { "Content-Type": "text/html; charset=utf-8", "Cache-Control": "no-store" }); fs.createReadStream(f).pipe(a); });
exports.ok = (v, what) => { if (v) right++; else { wrong++; console.log("  WRONG: " + what); } return !!v; };
exports.same = (a, b, what) => exports.ok(JSON.stringify(a) === JSON.stringify(b), what + ": " + JSON.stringify(a) + " instead of " + JSON.stringify(b));
exports.start = async more => chromium.launch({ args: ["--use-angle=swiftshader", "--enable-unsafe-swiftshader", "--ignore-gpu-blocklist"].concat(more || []) });
/* a page of Iter: {file, look, lang, w, h, calm, set: {...}, first: true for a person who has not agreed yet, host: "win" to stand in for the program, said: the language
   the program names, as chosen while installing, mute: true for a device that takes every order to draw and draws nothing} */
exports.open = async (b, o) => {
  o = o || {}; const c = await b.newContext({ viewport: { width: o.w || 1280, height: o.h || 820 }, deviceScaleFactor: 1, hasTouch: !!o.touch, isMobile: !!o.touch, locale: o.locale || "en-GB", timezoneId: "Europe/London" }), p = await c.newPage();
  p.faults = []; p.went = []; p.on("pageerror", e => p.faults.push(String(e.stack || e).slice(0, 400))); p.on("console", m => { if (m.type() === "error" || (m.type() === "warning" && !/GL Driver|GPU stall|shown as a picture/.test(m.text()))) p.faults.push(m.text().slice(0, 300)); });
  p.on("request", r => { if (!/^(data|blob):/.test(r.url()) && r.url() !== p.site) p.went.push(r.url()); });
  await p.addInitScript(x => {
    if (!localStorage.getItem("test.begun")) { localStorage.setItem("test.begun", "1"); for (const k in x.set) localStorage.setItem("iter." + k, x.set[k]); }
    window.__draws = 0; const d = WebGL2RenderingContext.prototype.drawArrays; WebGL2RenderingContext.prototype.drawArrays = function () { window.__draws++; if (!x.mute) return d.apply(this, arguments); };
    if (x.host === "win") { window.__got = []; window.chrome = window.chrome || {}; window.chrome.webview = { postMessage: m => window.__got.push(JSON.parse(m)) }; }
    if (x.host === "fire") { window.__got = []; window.IterHost = { post: m => window.__got.push(JSON.parse(m)) }; }
    if (x.host === "mac") { window.__got = []; window.webkit = { messageHandlers: { iter: { postMessage: m => window.__got.push(JSON.parse(m)) } } }; }
  }, { set: Object.assign({ look: o.look || "day", calm: o.calm === false ? "0" : "1" }, o.lang ? { lang: o.lang } : {}, o.first ? {} : { agreed: "1 1766700000000" }, o.set || {}), host: o.host || "", mute: !!o.mute });
  p.site = site + (o.file === exports.APP ? "/app" : "/preview"); await p.goto(p.site + (o.said ? "#" + o.said : "")); await p.waitForFunction(() => document.documentElement.classList.contains("ready"), null, { timeout: 60000 }); await p.waitForTimeout(80); return p;
};
exports.shut = async p => { exports.same(p.faults, [], "no fault in the page"); exports.same(p.went, [], "nothing asked of the network"); await p.context().close(); };
exports.run = async (name, fn, more) => {
  const t = Date.now(); await new Promise(k => server.listen(0, "127.0.0.1", k)); site = "http://127.0.0.1:" + server.address().port; const b = await exports.start(more);
  try { await fn(b); } catch (e) { wrong++; console.log("  STOPPED: " + String(e.stack || e).slice(0, 700)); }
  await b.close(); console.log((wrong ? "FAILED " : "passed ") + name + ": " + right + " right, " + wrong + " wrong, " + Math.round((Date.now() - t) / 1000) + " s"); process.exit(wrong ? 1 : 0);
};
