/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   Iter's own Author Studio (from build 3): its lines in the eight languages; its round key at the end of the top bar; the three rooms; the
   screen making way; a key of the top bar chosen, not pressed; Rewrite; a count and a country left alone; Add after; the look in Iter's
   gold, clear of the bar and the part; a key moved; Around it; Delete; Copy and Paste; Undo; the top bar's parts listed by their names;
   French, where the changes hold and a rewriting shows only in English; Changes; Versions; every change taken back; kept over a reload;
   by Night; the build; no page error.   node tests/t_studio.js [page, the preview by default] [where the pictures go] */
const PAGE = process.argv[2] || "file://" + require("path").join(__dirname, "..", "preview", "Iter_preview.html"), OUT = process.argv[3] ? process.argv[3] + "/" : null;
const { chromium } = require("playwright");
const R = {}; let pass = 0, fail = 0; const bad = [];
function ok(c, what) { if (c) pass++; else { fail++; bad.push(what); } console.log((c ? "PASS " : "FAIL ") + what); }
(async () => {
  const b = await chromium.launch(); const ctx = await b.newContext({ viewport: { width: 1440, height: 900 }, deviceScaleFactor: OUT ? 2 : 1 }); const p = await ctx.newPage();
  const errs = []; p.on("pageerror", e => errs.push(e.message.slice(0, 200)));
  const W = ms => p.waitForTimeout(ms);
  const shot = n => OUT ? p.screenshot({ path: OUT + n + ".png" }) : Promise.resolve();
  const enter = async () => {
    await p.goto(PAGE, { timeout: 120000 }); await W(3000);
    if (await p.locator(".door").isVisible().catch(() => false)) {
      await p.locator(".doorcard :visible", { hasText: /^I have read this and I agree$/ }).last().click().catch(e => console.log("agree:", e.message.slice(0, 60))); await W(400);
      await p.locator(".doorcard button:visible", { hasText: /Open Iter/ }).first().click().catch(e => console.log("open:", e.message.slice(0, 60)));
      await p.waitForFunction(() => { const d = document.querySelector(".door"); return !d || d.getBoundingClientRect().height === 0 || getComputedStyle(d).display === "none"; }, null, { timeout: 15000 }).catch(() => console.log("the door stayed"));
      await W(1200);
    }
  };
  const mark = (name, fn) => p.evaluate(({ name, src }) => { document.querySelectorAll('[data-test="' + name + '"]').forEach(x => x.removeAttribute("data-test")); const e = (new Function("return (" + src + ")()"))(); if (e) e.setAttribute("data-test", name); return !!e; }, { name, src: fn.toString() });
  const pick = async sel => { await p.locator(sel).first().scrollIntoViewIfNeeded(); await W(200); const bx = await p.locator(sel).first().boundingBox(); const x = bx.x + Math.min(bx.width / 2, 60), y = bx.y + Math.min(bx.height / 2, 12); await p.mouse.move(x, y); await W(250); const up = await p.evaluate(s => !!document.querySelector(s + ".it-au-up, " + s + " .it-au-up") || !!(document.querySelector(".it-au-up") && document.querySelector(".it-au-up").contains(document.querySelector(s))), sel); await p.mouse.click(x, y); await W(450); return up; };
  const key = async a => { await p.click('#itAuBar .it-au-k[data-a="' + a + '"]'); await W(450); };
  const chosen = () => p.evaluate(() => { const c = document.querySelector(".it-au-ch"); return c ? c.tagName.toLowerCase() + "." + String(c.className).split(" ")[0] : null; });
  const vis = sel => p.evaluate(s => { const e = document.querySelector(s); if (!e) return null; const out = []; (function w(n) { for (let c = n.firstChild; c; c = c.nextSibling) { if (c.nodeType === 3) out.push(c.nodeValue); else if (c.nodeType === 1 && getComputedStyle(c).display !== "none") w(c); } })(e); return out.join("").replace(/\s+/g, " ").trim(); }, sel);
  await enter(); await p.evaluate(() => { localStorage.removeItem("iter_author_v1"); if (I.lang !== "en") I.setLang("en"); }); await W(500);
  // every word the studio shows is written in each of Iter's eight languages
  R.words = await p.evaluate(() => { const miss = []; ["en", "fr", "ht", "es", "pt", "it", "nl", "de"].forEach(l => { I.keys().filter(k => /^au\./.test(k)).forEach(k => { if (!I.t(k, null, l)) miss.push(l + ":" + k); }); }); return { n: I.keys().filter(k => /^au\./.test(k)).length, miss }; });
  ok(R.words.n >= 80 && R.words.miss.length === 0, "the studio's " + R.words.n + " lines, in all eight languages");
  R.build = await p.evaluate(() => I.BUILD.number + " " + I.BUILD.date);
  const now = require("fs").readFileSync(require("path").join(__dirname, "..", "build.py"), "utf8");
  ok(R.build === now.match(/^BUILD = "(\d+)"/m)[1] + " " + now.match(/^DATE = .*"(\d{4}-\d\d-\d\d)"$/m)[1], "Iter's build and its day: " + R.build);
  // the round key at the end of Iter's top bar
  R.key = await p.evaluate(() => { const k = document.getElementById("itAuKey"); return k ? { last: k === k.parentNode.lastElementChild, cls: k.className, tip: k.getAttribute("data-tip") || k.title, label: k.getAttribute("aria-label") } : null; });
  ok(R.key && R.key.last && /round/.test(R.key.cls) && /Author Studio/.test(R.key.tip || "") && R.key.label === "Author Studio", "Iter's top bar holds the studio's own round key, at its end: " + JSON.stringify(R.key));
  await p.hover("#itAuKey"); await W(600); await shot("it01_day_key"); await p.mouse.move(700, 880); await W(200);
  await p.click("#itAuKey"); await W(900);
  R.tabs = await p.$$eval("#itAu .it-au-tab", ns => ns.map(n => n.textContent).join(","));
  ok(R.tabs === "The page,Changes,Versions", "three rooms: " + R.tabs);
  R.clear = await p.evaluate(() => document.querySelector("main.home").getBoundingClientRect().right <= document.getElementById("itAu").getBoundingClientRect().left + 1);
  ok(R.clear, "the screen makes way for the panel");
  R.blocks = await p.$$eval("#itAu .it-au-blk h3", ns => ns.map(n => n.textContent).join(" | "));
  ok(/Parts of the screen/.test(R.blocks) && /Parts of the top bar/.test(R.blocks), "the panel lists the screen and the top bar: " + R.blocks);
  R.topList = await p.$$eval('#itAu .it-au-blk', bs => { const b = bs.find(x => /Parts of the top bar/.test(x.textContent)); return b ? [...b.querySelectorAll(".it-au-name")].map(n => n.textContent) : []; });
  ok(R.topList.length >= 6 && R.topList.some(t => /Night/.test(t)) && R.topList.some(t => /Settings/.test(t)) && R.topList.some(t => /Your way through another country/.test(t)), "the top bar's parts are listed, its round keys by their names and its line by its words: " + JSON.stringify(R.topList));
  R.noHidden = await p.$$eval('#itAu .it-au-name', ns => !ns.some(n => /dropped conne/.test(n.textContent)));
  ok(R.noHidden, "a part Iter keeps hidden is not listed");
  R.keyNotPart = await p.evaluate(() => ![...document.querySelectorAll("#itAu .it-au-name")].some(n => /Author Studio/.test(n.textContent)));
  ok(R.keyNotPart, "the studio's own key is never one of the parts it can change");
  // a key of the top bar pressed is chosen, and does not do its own work
  const look0 = await p.evaluate(() => document.documentElement.getAttribute("data-look"));
  await mark("night", () => document.querySelector("header.top .capsule").children[0]);
  R.liftKey = await pick('[data-test="night"]');
  R.noLook = await p.evaluate(l => document.documentElement.getAttribute("data-look") === l && !!document.querySelector('.it-au-ch[data-test="night"]'), look0);
  ok(R.liftKey && R.noLook, "the Night key lifts under the pointer; pressing it chooses it, and Iter stays by Day");
  await p.keyboard.press("Escape"); await W(200);
  // Iter's own words, rewritten where they stand
  await mark("last", () => document.querySelector("main.home p.last"));
  R.last0 = await vis('[data-test="last"]');
  await pick('[data-test="last"]'); await key("rewrite"); await p.keyboard.type("Choose a country on the globe, then connect."); await p.keyboard.press("Enter"); await W(600);
  R.rw = await vis('[data-test="last"]');
  ok(R.rw === "Choose a country on the globe, then connect.", "Rewrite: Iter's own line under the keys, where it stands (" + R.rw + ")");
  // the countries, and a count, are left alone
  await mark("others", () => document.querySelector("main.home .box.others h2"));
  await pick('[data-test="others"]'); await key("rewrite");
  R.guard = await p.evaluate(() => !document.querySelector(".it-au-editing") && /from the moment/.test((document.querySelector(".it-au-toast") || {}).textContent || ""));
  ok(R.guard, "a heading that holds the count of countries is not rewritten, and the studio says why");
  await p.keyboard.press("Escape"); await W(200);
  await mark("land", () => document.querySelector("main.home .lands .land"));
  await pick('[data-test="land"]'); R.landPick = await chosen();
  ok(R.landPick && !/^button\.land/.test(R.landPick), "a country is never chosen itself: the studio goes around it, to " + R.landPick);
  await p.keyboard.press("Escape"); await W(200);
  // her own words after a heading, and its look in Iter's gold
  await mark("first", () => document.querySelector("main.home .box.first h2"));
  await pick('[data-test="first"]'); await key("add"); await p.keyboard.type("The six I use most."); await p.keyboard.press("Enter"); await W(600);
  R.added = await p.evaluate(() => { const a = document.querySelector("main.home .it-au-add"); return a ? a.textContent : null; });
  ok(R.added === "The six I use most.", "Add after: your own words after the heading");
  await pick('[data-test="first"]'); await key("look");
  R.place = await p.evaluate(() => { const b = document.getElementById("itAuBar").getBoundingClientRect(), k = document.getElementById("itAuLook").getBoundingClientRect(), c = document.querySelector(".it-au-ch").getBoundingClientRect(); const ov = (x, y) => !(x.right <= y.left || y.right <= x.left || x.bottom <= y.top || y.bottom <= x.top); return { overBar: ov(k, b), overPart: ov(k, c) }; });
  ok(!R.place.overBar && !R.place.overPart, "the look panel covers neither the bar nor the part: " + JSON.stringify(R.place));
  const s0 = await p.evaluate(() => parseFloat(getComputedStyle(document.querySelector('[data-test="first"]')).fontSize));
  await p.click('#itAuLook .it-au-k[data-k="size"][data-v="1.3"]'); await W(500); await p.click('#itAuLook .it-au-k[data-k="color"][data-v="gold"]'); await W(500);
  R.look = await p.evaluate(() => { const cs = getComputedStyle(document.querySelector('[data-test="first"]')); return { size: parseFloat(cs.fontSize), color: cs.color }; });
  ok(Math.abs(R.look.size - s0 * 1.3) < 0.8 && R.look.color === "rgb(138, 106, 44)", "Look: larger, in Iter's deep gold by day: " + JSON.stringify(R.look) + " from " + s0);
  await shot("it04_day_look");
  await p.keyboard.press("Escape"); await W(150); await p.keyboard.press("Escape"); await W(150);
  // move Settings before the Guide in the top bar
  await mark("gear", () => document.querySelector("header.top .capsule").children[4]); await mark("book", () => document.querySelector("header.top .capsule").children[3]);
  await pick('[data-test="gear"]'); await key("up");
  R.moved = await p.evaluate(() => { const g = document.querySelector('[data-test="gear"]'), bk = document.querySelector('[data-test="book"]'); return !!(g && bk && (g.compareDocumentPosition(bk) & Node.DOCUMENT_POSITION_FOLLOWING)); });
  ok(R.moved, "↑: Settings moves before the Guide in the top bar");
  await p.keyboard.press("Escape"); await W(150);
  // Around it: from the Connect key to the part that holds it
  await mark("main", () => document.querySelector("main.home .keys .key.main"));
  await pick('[data-test="main"]'); const kin = await chosen(); await key("around"); R.around = await chosen();
  ok(/^button/.test(kin || "") && R.around && R.around !== kin, "Around it: from the key to the part that holds it (" + kin + " to " + R.around + ")");
  await p.keyboard.press("Escape"); await W(150);
  // Delete: the note under the state
  await mark("note", () => document.querySelector("main.home p.note"));
  await pick('[data-test="note"]'); await key("delete");
  R.hidden = await p.evaluate(() => document.querySelectorAll("main.home [data-it-hidden]").length);
  ok(R.hidden === 1, "Delete: the note under the state alone is gone");
  // copy and paste, then Undo
  await pick('[data-test="first"]'); await key("copy");
  await pick('[data-test="others"]'); await key("paste");
  R.pasted = await p.evaluate(() => { const c = document.querySelector("main.home .it-au-copy"); return c ? c.textContent.trim().slice(0, 30) : null; });
  ok(!!R.pasted, "Copy and Paste: a copy of the heading after the other countries' (" + R.pasted + ")");
  await p.keyboard.press("Escape"); await W(150); await p.click("#itAuUndo"); await W(700);
  R.undo = await p.evaluate(() => document.querySelectorAll("main.home .it-au-copy").length);
  ok(R.undo === 0, "Undo takes back the last change");
  await p.mouse.move(700, 880); await W(200); await shot("it05_day_changed");
  R.ops = await p.evaluate(() => IterAuthor.store().page.map(o => o.t + "@" + o.pg).join(","));
  ok(/text@home/.test(R.ops) && /add@home/.test(R.ops) && /look@home/.test(R.ops) && /move@top/.test(R.ops) && /hide@home/.test(R.ops), "the studio keeps the changes as data: " + R.ops);
  // another language: the changes hold, the rewriting is shown only in English, the studio speaks French
  await p.evaluate(() => I.setLang("fr")); await W(900);
  R.fr = await p.evaluate(() => ({ tabs: [...document.querySelectorAll("#itAu .it-au-tab")].map(n => n.textContent).join(","), last: [...document.querySelector("main.home p.last").childNodes].filter(n => n.nodeType === 3 || getComputedStyle(n).display !== "none").map(n => n.textContent).join("").trim(),
    hidden: document.querySelectorAll("main.home [data-it-hidden]").length, added: !!document.querySelector("main.home .it-au-add"), gold: getComputedStyle(document.querySelector('[data-test="first"]')).color,
    moved: (() => { const g = document.querySelector('[data-test="gear"]'), bk = document.querySelector('[data-test="book"]'); return !!(g && bk && (g.compareDocumentPosition(bk) & Node.DOCUMENT_POSITION_FOLLOWING)); })() }));
  ok(R.fr.tabs === "La page,Modifications,Versions" && R.fr.last !== "Choose a country on the globe, then connect." && R.fr.last.length > 5 && R.fr.hidden === 1 && R.fr.added && R.fr.gold === "rgb(138, 106, 44)" && R.fr.moved,
     "in French: the studio speaks French, Iter's own French line stands where the English was rewritten, and the deletion, the words, the look and the move hold: " + JSON.stringify(R.fr));
  await p.mouse.move(700, 880); await W(200); await shot("it10_day_french");
  await p.evaluate(() => I.setLang("en")); await W(900);
  R.backEn = await vis('[data-test="last"]');
  ok(R.backEn === "Choose a country on the globe, then connect.", "back in English, the rewriting is shown again: " + R.backEn);
  // Changes and Versions
  await p.click('#itAu .it-au-tab[data-r="changes"]'); await W(400);
  R.changes = await p.evaluate(() => document.querySelectorAll("#itAu .it-au-log li .it-au-lw").length);
  ok(R.changes >= 5, "Changes lists every change (" + R.changes + ")"); await p.mouse.move(700, 880); await W(200); await shot("it06_day_changes");
  await p.click('#itAu .it-au-tab[data-r="versions"]'); await W(300); await p.click("#itAuKeepV"); await W(400);
  await p.click('#itAu .it-au-tab[data-r="changes"]'); await W(300); p.once("dialog", d => d.accept()); await p.click("#itAuTakeAll"); await W(900);
  R.afterAll = await p.evaluate(() => ({ ops: IterAuthor.store().page.length, added: document.querySelectorAll("main.home .it-au-add").length, hidden: document.querySelectorAll("[data-it-hidden]").length }));
  R.afterAllLast = await vis('[data-test="last"]');
  ok(R.afterAll.ops === 0 && R.afterAll.added === 0 && R.afterAll.hidden === 0 && R.afterAllLast === R.last0, "every change taken back; Iter is its own again: " + JSON.stringify(R.afterAll) + " " + R.afterAllLast);
  await p.click('#itAu .it-au-tab[data-r="versions"]'); await W(300); await p.mouse.move(700, 880); await W(200); await shot("it07_day_versions");
  await p.click('#itAuVersions .it-au-k:has-text("Come back to it")'); await W(900);
  R.back = await p.evaluate(() => ({ ops: IterAuthor.store().page.length, added: !!document.querySelector("main.home .it-au-add") }));
  ok(R.back.ops >= 5 && R.back.added, "Come back to it: the version's changes, laid again: " + JSON.stringify(R.back));
  // kept over a reload
  await p.evaluate(() => IterAuthor.stop()); await enter(); await W(1200);
  R.reload = await p.evaluate(() => { const l = document.querySelector("main.home p.last"), f = document.querySelector("main.home .box.first h2"), cap = document.querySelector("header.top .capsule").children;
    return { rw: l ? (l.querySelector(".it-au-rw") || {}).textContent : null, gold: f ? getComputedStyle(f).color : null, added: !!document.querySelector("main.home .it-au-add"), hidden: document.querySelectorAll("main.home [data-it-hidden]").length, order: [...cap].map(k => k.getAttribute("aria-label")).join(",") }; });
  ok(R.reload.rw === "Choose a country on the globe, then connect." && R.reload.gold === "rgb(138, 106, 44)" && R.reload.added && R.reload.hidden === 1 && /Settings,Guide/.test(R.reload.order), "kept on this device over a reload, and laid as Iter draws itself: " + JSON.stringify(R.reload));
  // by Night, through Iter's own Night key
  await p.locator("header.top .capsule button").first().click(); await W(1000);
  await p.click("#itAuKey"); await W(900);
  await mark("first", () => document.querySelector("main.home .box.first h2"));
  await pick('[data-test="first"]'); await key("look"); await p.mouse.move(700, 880); await W(300);
  R.night = await p.evaluate(() => { const t = document.createElement("span"); t.style.color = "var(--gold)"; document.body.appendChild(t); const g = getComputedStyle(t).color; t.style.color = "var(--A)"; const a = getComputedStyle(t).color; t.remove();
    return { look: document.documentElement.getAttribute("data-look"), panel: getComputedStyle(document.getElementById("itAu")).backgroundColor, bar: getComputedStyle(document.getElementById("itAuBar")).backgroundColor, a, ring: getComputedStyle(document.querySelector(".it-au-ch")).outlineColor, gold: g, head: getComputedStyle(document.querySelector('[data-test="first"]')).color, ink: getComputedStyle(document.querySelector("#itAu h2")).color }; });
  const dark = c => { const m = /rgb\((\d+), (\d+), (\d+)/.exec(c || ""); return !!m && (+m[1] + +m[2] + +m[3]) < 200; };
  ok(R.night.look === "night" && dark(R.night.panel) && R.night.panel === R.night.a && R.night.panel === R.night.bar && R.night.ring === R.night.gold && R.night.head === R.night.gold && !dark(R.night.ink), "by Night: Iter's ink-violet panel and bar, the night's gold ring and heading, light ink: " + JSON.stringify(R.night));
  await shot("it08_night_look");
  await p.keyboard.press("Escape"); await W(150); await p.keyboard.press("Escape"); await W(150);
  await p.click('#itAu .it-au-tab[data-r="changes"]'); await W(300); await p.mouse.move(700, 880); await W(200); await shot("it09_night_changes");
  // back to Day: the lift and the bar
  await p.evaluate(() => IterAuthor.stop()); await p.locator("header.top .capsule button").first().click(); await W(1000);
  await p.click("#itAuKey"); await W(700); await p.click('#itAu .it-au-tab[data-r="page"]'); await W(300);
  const hb = await p.locator("main.home .box.others h2").boundingBox(); await p.mouse.move(hb.x + 40, hb.y + 10); await W(300); await shot("it02_day_lift");
  await p.mouse.click(hb.x + 40, hb.y + 10); await W(400); await p.mouse.move(700, 880); await W(200); await shot("it03_day_bar");
  await p.evaluate(() => IterAuthor.stop());
  R.errors = errs; ok(errs.length === 0, "no page error: " + JSON.stringify(errs));
  console.log((fail ? "FAILED: " : "PASSED: ") + pass + " passed, " + fail + " failed" + (bad.length ? "\n  FAILED: " + bad.join("\n  FAILED: ") : ""));
  await b.close(); process.exit(fail ? 1 : 0);
})().catch(e => { console.error(e); process.exit(2); });
