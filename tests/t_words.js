/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   Every page of Iter in every language, on a computer and on a phone: no line is left in English, no word is cut or pushed out of its
   key, and nothing reaches past the edge of the screen.   node tests/t_words.js [languages, for example en,fr] */
"use strict";
const L = require("./lib.js"), W = L.words(), only = process.argv[2] ? process.argv[2].split(",") : L.LANGS;
/* in the page: every line of words that shows, and every key whose words do not fit it */
const LOOK = () => {
  const lines = [], cut = [], seen = n => { const r = n.getBoundingClientRect(), c = getComputedStyle(n); return r.width > 0 && r.height > 0 && c.visibility !== "hidden" && !n.closest("[hidden]"); };
  const walk = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT); let t;
  while ((t = walk.nextNode())) { const s = t.nodeValue.trim(); if (s && t.parentElement && !t.parentElement.closest("script, style, pre, .w.out") && seen(t.parentElement)) lines.push(s); }
  document.querySelectorAll("[aria-label], [placeholder], [title]").forEach(n => { ["aria-label", "placeholder", "title"].forEach(a => { if (n.getAttribute(a)) lines.push(n.getAttribute(a).trim()); }); });
  document.querySelectorAll(".key, .choice, .land, .tab, .lp-row, .fold-k, .lever, .country, .tickbox, .pick, .landtag, .sheet-h, .box h2").forEach(n => {
    if (!seen(n) || n.closest(".fold > div")) return; const k = n.getBoundingClientRect(), r = document.createRange(); r.selectNodeContents(n); const q = r.getBoundingClientRect();
    if (n.tagName !== "SELECT" && (q.left < k.left - 1.5 || q.right > k.right + 1.5 || q.top < k.top - 3 || q.bottom > k.bottom + 3)) cut.push(n.className + ": " + n.textContent.trim().slice(0, 60));
    n.querySelectorAll("b, small, .n, span").forEach(m => { if (m.scrollWidth > m.clientWidth + 1 && getComputedStyle(m).display !== "inline" && getComputedStyle(m).overflow === "hidden") cut.push("clipped: " + m.textContent.trim().slice(0, 60)); });
  });
  return { lines, cut, wide: document.documentElement.scrollWidth - window.innerWidth };
};
L.run("words in " + only.join(", "), async b => {
  for (const l of only) {
    const i = L.LANGS.indexOf(l), foreign = new Map(); for (const k in W) if (W[k][0] !== W[k][i] && !Object.keys(W).some(q => W[q][i] === W[k][0])) foreign.set(W[k][0], k);
    for (const [w, h, touch] of [[1280, 820, false], [390, 844, true], [1024, 700, false]]) {
      const p = await L.open(b, { lang: l, w, h, touch, look: (i + (touch ? 1 : 0)) % 2 ? "night" : "day", set: { last: "HT", lastAt: "1766700000000" } }), size = l + " at " + w;
      const check = async where => { await p.waitForTimeout(60); const r = await p.evaluate(LOOK), left = r.lines.filter(x => foreign.has(x)); L.same(left, [], size + ", " + where + ": left in English"); L.same(r.cut, [], size + ", " + where + ": words cut"); L.ok(r.wide <= 0, size + ", " + where + ": " + r.wide + " px too wide"); L.ok(!r.lines.some(x => /^\{|undefined|\[object|NaN/.test(x) || /\{[a-z]+\}/.test(x)), size + ", " + where + ": a blank not filled"); };
      await check("the globe"); await p.evaluate(() => Iter.press()); await p.waitForFunction(() => Iter.tunnel.state === "on"); await check("connected");
      await p.evaluate(() => Iter.choose("CH", "list")); await check("another country chosen"); await p.evaluate(() => Iter.ask("lose")); await check("the connection lost");
      if (w !== 1024) for (const c of ["switch", "dial"]) { await p.evaluate(x => Iter.set("control", x), c); await check("the " + c); }
      for (const s of ["settings", "guide", "news", "terms", "licence"]) { await p.evaluate(x => Iter.sheet.open(x), s); if (s === "settings") for (const c of ["mullvad", "proton", "own"]) { await p.evaluate(x => { Iter.set("company", x); Iter.set("when", "wifi"); Iter.sheet.again(); }, c); await check("Settings, " + c); if (c === "own") { await p.evaluate(() => { Iter.hear({ t: "device", platform: "fire", can: { tray: true, dot: false } }); Iter.hear({ t: "wifi", name: "", own: ["Home"], ask: true, always: "Tout le temps" }); }); await check("Settings on a tablet"); await p.evaluate(() => { Iter.sheet.close(); Iter.hear({ t: "files", list: [{ id: "a", company: "own", country: "FR" }] }); Iter.hear({ t: "state", state: "on", country: "FR", since: Date.now() }); Iter.page.nosrv("HT"); }); await p.waitForTimeout(280); await check("through one's own server, and a country without a file"); await p.evaluate(() => { Iter.set("company", "mullvad"); Iter.page.nosrv("HT"); }); await check("a country without a server"); } } else if (s === "terms") for (const t of [1, 2, 3]) { await p.click(".sheet .tab:nth-child(" + t + ")"); await check("terms, text " + t); } else await check(s); }
      await L.shut(p);
    }
    const p = await L.open(b, { lang: l, first: true, w: 390, h: 844, touch: true }); const r = await p.evaluate(LOOK); L.same(r.lines.filter(x => foreign.has(x)), [], l + ", the door: left in English"); L.same(r.cut, [], l + ", the door: words cut"); await L.shut(p);
  }
});
