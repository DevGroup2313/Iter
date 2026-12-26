/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   What the page says to the program around it and what it does with the answers: connecting, changing country, turning off, a dropped
   connection, files, networks; and that nothing a program says can become markup or code. */
"use strict";
const L = require("./lib.js"), W = L.words(), en = k => W[k][0];
const got = p => p.evaluate(() => window.__got.splice(0)), hear = (p, m) => p.evaluate(x => Iter.hear(x), m), word = p => p.evaluate(() => document.querySelector(".word").textContent), state = p => p.evaluate(() => document.documentElement.getAttribute("data-state"));
L.run("the page and the program", async b => {
  for (const host of ["win", "mac", "fire"]) {
    const p = await L.open(b, { file: L.APP, host, lang: "en" });
    L.same(await got(p), [{ build: "1", t: "hello" }], host + ": it says hello, with its build"); L.same(await state(p), "setup", host + ": not set up yet"); L.same(await word(p), en("st.setup"), host + ": and says so");
    await p.click(".key.main"); L.same(await p.evaluate(() => Iter.sheet.now()), "settings", host + ": the main key opens Settings"); L.same(await got(p), [], host + ": and asks nothing yet");
    await p.click(".sheet .choice:has-text('Mullvad')"); await p.click(".sheet .key:has-text('Load a file')"); L.same(await got(p), [{ company: "mullvad", country: "", t: "load" }], host + ": a file is asked of the program");
    await hear(p, { t: "files", list: [{ id: "a", company: "mullvad", country: "" }] }); await hear(p, { t: "said", what: "loaded" }); L.ok(await p.evaluate(() => document.querySelector(".say").classList.contains("on")), host + ": it says that the file is loaded"); L.same(await state(p), "off", host + ": ready");
    await p.keyboard.press("Escape"); await p.waitForTimeout(60); L.same(await p.evaluate(() => Iter.sheet.now()), "", host + ": Escape closes Settings");
    await p.click(".land:has-text('Canada')"); await p.click(".key.main"); L.same(await got(p), [{ country: "CA", company: "mullvad", t: "connect" }], host + ": connect, with the country and the company");
    await hear(p, { t: "state", state: "opening", country: "CA" }); L.same(await word(p), en("st.opening"), host + ": connecting"); await p.click(".key.main"); L.same(await got(p), [{ t: "off" }], host + ": it can be stopped while it connects");
    await hear(p, { t: "state", state: "on", country: "CA", since: Date.now() }); L.same(await word(p), en("st.on"), host + ": connected"); L.same(await p.evaluate(() => [localStorage.getItem("iter.last"), +localStorage.getItem("iter.lastAt") > 1e12]), ["CA", true], host + ": the last country and its time are kept"); L.same(await p.evaluate(() => Iter.earth.told().open), 1, host + ": the globe stands open");
    await p.click(".land:has-text('Spain')"); L.same(await got(p), [], host + ": choosing another country asks nothing by itself"); L.same(await p.evaluate(() => [document.querySelector(".key.main").textContent, Iter.earth.told().open]), [en("key.move"), 0], host + ": the main key offers to move, and the globe is whole");
    await p.click(".key.main"); L.same(await got(p), [{ country: "ES", company: "mullvad", t: "connect" }], host + ": moving"); await hear(p, { t: "state", state: "on", country: "ES", since: Date.now() });
    await hear(p, { t: "state", state: "lost", country: "ES" }); L.same(await state(p), "lost", host + ": lost"); L.ok(await p.evaluate(() => { const k = document.querySelector(".under-keys .key"); return !k.hidden; }), host + ": it offers to let the internet through"); await p.click(".under-keys .key"); L.same(await got(p), [{ t: "unblock" }], host + ": and asks for it only when pressed");
    await hear(p, { t: "state", state: "off" }); L.same(await state(p), "off", host + ": off");
    /* Settings, each asked once and kept */
    await p.evaluate(() => Iter.sheet.open("settings")); await p.click(".choice:has-text('At every sign in')"); L.same(await got(p), [{ when: "signin", t: "when" }], host + ": when it connects"); await p.click(".choice:has-text('Loaded again at each start')"); L.same(await got(p), [{ on: false, t: "seal" }], host + ": the key not kept");
    await p.click(".lever:has-text('in the other apps')"); L.same(await got(p), [{ what: "dot", on: true, t: "show" }], host + ": the dot in the other apps"); await p.click(".key:has-text('Read the list again')"); L.same(await got(p), [{ company: "mullvad", t: "list" }], host + ": the list of servers");
    await hear(p, { t: "servers", company: "mullvad", date: "2027-01-05", codes: ["US", "FR", "ZZ", "<b>"] }); L.same(await p.evaluate(() => Iter.served()), ["US", "FR"], host + ": only true countries are taken from a list"); await p.click(".files .key"); L.same(await got(p), [{ id: "a", t: "remove" }], host + ": a file removed");
    /* nothing the program passes on is read as markup, and a broken message does nothing */
    await hear(p, { t: "wifi", name: "<img src=x onerror=window.__hit=1>", own: ["<b>Home</b>"] }); await p.evaluate(() => { Iter.set("when", "wifi"); Iter.sheet.again(); }); L.same(await p.evaluate(() => [document.querySelectorAll(".wifi img, .wifi .files b").length, window.__hit || 0, document.querySelector(".wifi .files").textContent]), [0, 0, "<b>Home</b>"], host + ": the name of a network stays words");
    await p.evaluate(() => { Iter.hear("{broken"); Iter.hear(null); Iter.hear({ t: "state", state: "on", country: "<b>" }); }); L.same(await p.evaluate(() => Iter.tunnel.country), "", host + ": a country that is none is not taken"); await L.shut(p);
  }
  /* no program at all: letters wait in the box */
  let p = await L.open(b, { file: L.APP }); L.same(await p.evaluate(() => window.__iterMail), ['{"build":"1","t":"hello"}'], "with no program the letters wait"); await L.shut(p);
  /* the preview acts its own, says so, and sends nothing anywhere */
  p = await L.open(b, { host: "win", lang: "en" }); L.ok(/only acted/.test(await p.evaluate(() => document.querySelector(".acted").textContent)), "the preview says that its tunnel is acted"); await p.click(".key.main"); await p.waitForFunction(() => Iter.tunnel.state === "on"); await p.click(".acted .key"); L.same(await state(p), "lost", "it can show a dropped connection"); await p.click(".key.main"); await p.waitForFunction(() => Iter.tunnel.state === "on"); await p.click(".key.main"); await p.waitForFunction(() => Iter.tunnel.state === "off"); L.same(await got(p), [], "and nothing goes to a program"); await L.shut(p);
  p = await L.open(b, { file: L.APP, host: "win" }); L.same(await p.evaluate(() => document.querySelectorAll(".acted").length), 0, "the app itself acts nothing"); await L.shut(p);
});
