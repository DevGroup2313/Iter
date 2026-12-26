/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The main page in one look, without scrolling: in every language, in every state, with each of the three controls, in a window as each
   device opens it (a tablet on its side, the window on a computer at its first size, and a small one). */
"use strict";
const L = require("./lib.js");
const STATES = [["set up", { t: "files", list: [] }, { t: "state", state: "off", country: "" }], ["off", { t: "state", state: "off", country: "" }], ["opening", { t: "state", state: "opening", country: "US" }], ["on", { t: "state", state: "on", country: "US", since: Date.now() }], ["on, another chosen", { t: "state", state: "on", country: "FR", since: Date.now() }], ["lost", { t: "state", state: "lost", country: "US" }], ["lost, no answer", { t: "state", state: "lost", country: "US", err: "err.noanswer" }]];
const SIZES = [["a tablet of ten inches on its side", 1280, 728], ["one of eight", 962, 529], ["one of seven", 1024, 528], ["the window at first", 1206, 800], ["a small window", 1024, 640]];
L.run("everything in one look", async b => {
  const p = await L.open(b, { file: L.APP, host: "fire", set: { company: "own" } }), worst = {};
  for (const [size, w, h] of SIZES) {
    await p.setViewportSize({ width: w, height: h });
    for (const c of ["globe", "switch", "dial"]) for (const l of L.LANGS) {
      const over = await p.evaluate(async ([c, l, S]) => {
        if (Iter.get("control", "globe") !== c) Iter.set("control", c); if (Iter.lang !== l) Iter.setLang(l); const out = [];
        for (const [name, ...say] of S) {
          Iter.hear({ t: "files", list: ["US", "FR", "CA", "GB", "ES", "DE", "JP", "NL", "CH", "SE", "IT", "PT"].map((x, i) => ({ id: "f" + i, company: "own", country: x })) }); say.forEach(m => Iter.hear(m)); void document.body.offsetHeight;
          let low = 0; document.querySelectorAll(".stage .place, .stage .keys, .stage .under-keys, .stage .last, .stage .play").forEach(n => { const r = n.getBoundingClientRect(); if (r.height && n.textContent + n.className !== "last") low = Math.max(low, r.bottom); });
          out.push([name, Math.round(low - innerHeight), document.documentElement.scrollHeight - innerHeight]);
        }
        return out;
      }, [c, l, STATES]);
      for (const [name, low, scroll] of over) { const k = size + ", " + c + ", " + name; if (!worst[k] || low > worst[k][0]) worst[k] = [low, l, scroll]; }
    }
  }
  for (const k in worst) L.ok(worst[k][0] <= 0, k + ": " + worst[k][0] + " px below the window (" + worst[k][1] + ")");
  if (process.env.SHOW) console.log(Object.entries(worst).map(([k, v]) => "  " + k + ": " + v.join(" ")).join("\n"));
  await L.shut(p);
});
