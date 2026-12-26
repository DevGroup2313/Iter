/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The Guide, What's new, the terms with their privacy notice, and the licence with the notices of what Iter carries; and the door:
   before Iter is used, its terms are read and agreed to, in the reader's language. */
"use strict";
(function () {
  var LICENCE = "@@LICENCE@@", NOTICES = "@@NOTICES@@", NEWS = "@@NEWS@@", VERSION = "1";
  function chapter(title, words, open) {
    var id = "c" + Math.random().toString(36).slice(2, 8), p = h("div.fold#" + id, null, [h("div", null, [].concat(words).map(function (w) { return typeof w === "string" ? h("p", null, w) : w; }))]);
    var b = h("button.fold-k", { type: "button", "aria-expanded": String(!!open), "aria-controls": id, onclick: function () { var v = b.getAttribute("aria-expanded") !== "true"; b.setAttribute("aria-expanded", String(v)); box.classList.toggle("open", v); } }, [h("b", null, title), sign("down")]), box = h("section.chapter.pop" + (open ? ".open" : ""), { "data-lean": ".25" }, [b, p]); return box;
  }
  I.sheet.pages.guide = {
    title: function () { return I.t("guide.h"); },
    draw: function (b) {
      b.appendChild(h("div.hero", { "aria-hidden": "true" }, [h("span.scene")]));
      [["g.does.h", "g.does"], ["g.not.h", "g.not"], ["g.set.h", "g.set"], ["g.use.h", "g.use"], ["safe.drop", "g.drop"], ["g.price.h", "g.price"], ["g.refuse.h", "g.refuse"], ["safe.home", "g.home"], ["g.speed.h", "g.speed"]].forEach(function (c, i) { b.appendChild(chapter(I.t(c[0]), I.t(c[1]), i === 0)); });
    }
  };
  I.sheet.pages.news = {
    title: function () { return I.t("news.title"); },
    draw: function (b) { NEWS.forEach(function (n, i) { b.appendChild(chapter("Iter " + n.build + (i === 0 ? ", " + I.t("news.newest") : ""), [h("p.mute", null, I.date(new Date(n.date + "T12:00:00")))].concat(n.keys.map(function (k) { return I.t(k); })), i === 0)); }); }
  };
  /* the three texts, under tabs that lie flat and rise; the open one is seated */
  var tab = "short";
  function texts(box) {
    var body = h("div.text"), tabs = h("div.tabs", { role: "tablist" }), names = ["short", "privacy", "terms"];
    function show(t) {
      tab = t; clear(body); Array.prototype.forEach.call(tabs.children, function (k) { var on = k.__t === t; k.setAttribute("aria-selected", String(on)); k.tabIndex = on ? 0 : -1; });
      var pre = { short: "short", privacy: "p", terms: "t" }[t], n = t === "short" ? 3 : 5; for (var i = 1; i <= n; i++) add(body, [h("h4", null, I.t(pre + "." + i + ".h")), h("p", null, I.t(pre + "." + i))]);
      add(body, [h("p.mute", null, I.t("terms.version")), h("p.mute", null, I.t("terms.governs"))]); I.arrive(body, "h4, p");
    }
    names.forEach(function (t) { var k = h("button.tab.pop", { type: "button", role: "tab", "data-lean": ".6", onclick: function () { I.sound.play("page"); show(t); } }, I.t("terms.p." + t)); k.__t = t; tabs.appendChild(k); });
    tabs.addEventListener("keydown", function (e) { var d = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0; if (!d) return; e.preventDefault(); var i = (names.indexOf(tab) + d + 3) % 3; tabs.children[i].focus(); show(names[i]); });
    add(box, [tabs, body]); show(tab);
  }
  function agreed() { var a = I.get("agreed", ""), i = a.indexOf(" "); return i > 0 && a.slice(0, i) === VERSION ? new Date(parseInt(a.slice(i + 1), 10)) : null; }
  I.sheet.pages.terms = { title: function () { return I.t("terms.h"); }, draw: function (b) { var a = agreed(); texts(b); if (a) b.appendChild(h("p.mute", null, I.t("terms.agreed", { v: I.t("terms.version"), d: I.date(a), t: I.time(a) }))); } };
  I.sheet.pages.licence = { title: function () { return I.t("about.licence"); }, draw: function (b) { add(b, [h("pre.plain", { lang: "en" }, LICENCE), h("pre.plain", { lang: "en" }, NOTICES)]); } };

  /* the door */
  I.door = function (go) {
    if (agreed()) { go(); return; }
    var ok = false, box = h("div.doortext"), chk = h("button.tickbox", { type: "button", role: "checkbox", "aria-checked": "false", onclick: function () { ok = !ok; chk.setAttribute("aria-checked", String(ok)); en.disabled = !ok; I.sound.play("seat"); } }, [h("span.tk", { "aria-hidden": "true" }, sign("check")), h("span")]);
    var en = h("button.key.pop.main", { type: "button", disabled: true, onclick: function () { if (!ok) return; I.set("agreed", VERSION + " " + Date.now()); I.ask("agreed", { version: VERSION }); d.classList.add("gone"); I.sound.play("open"); setTimeout(function () { d.remove(); off(); }, I.calm() ? 0 : 520); go(); } }, [h("span")]), title = h("h1"), not = h("p.mute"), tag = h("p.dtag");
    var d = h("div.door", { role: "dialog", "aria-modal": "true" }, [h("div.doorcard", null, [h("div.doorhead", null, [h("span.seal.huge", { "aria-hidden": "true" }), h("div", null, [h("b.cap", null, "Iter"), tag]), I.langKey("doorLang", false)]), title, box, chk, h("div.row.end", null, [not, en])])]);
    function say() { title.textContent = I.t("terms.before"); tag.textContent = I.t("app.tag"); clear(box); texts(box); chk.lastChild.textContent = I.t("terms.agree"); en.firstChild.textContent = I.t("terms.go"); not.textContent = I.t("terms.not"); }
    say(); var off = I.on("lang", say); document.body.appendChild(d); I.arrive(d, ".doorhead, .doorcard > h1, .doortext, .tickbox, .row");
  };
})();
