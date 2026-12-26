/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   Settings: the main control, when Iter connects, the VPN company and its files, the tunnel's key, what is always so, where Iter
   shows, what it keeps, how it looks and sounds, and the texts. */
"use strict";
(function () {
  var T = I.tunnel, open = { company: "" };
  function card(title, words, kids, cls) { return h("section.card" + (cls || ""), null, [title ? h("h3", null, title) : null, words ? h("p.say", null, words) : null].concat(kids)); }
  /* a row of choices, one of which is taken: raised keys, the taken one seated */
  function choices(name, now, list, fn, cls) {
    var g = h("div.choices" + (cls || ""), { role: "radiogroup", "aria-label": name });
    function mark(v) { Array.prototype.forEach.call(g.children, function (b) { var on = b.__v === v; b.setAttribute("aria-checked", String(on)); b.tabIndex = on ? 0 : -1; }); }
    list.forEach(function (o) {
      var b = h("button.choice.pop", { type: "button", role: "radio", "data-lean": ".6", onclick: function () { if (b.getAttribute("aria-checked") === "true") return; mark(o.v); I.sound.play("seat"); fn(o.v, b); } }, [o.art || (o.sign ? sign(o.sign) : null), h("span.ct", null, [h("b", null, o.t), o.p ? h("small", null, o.p) : null]), h("span.bead", { "aria-hidden": "true" })]); b.__v = o.v; g.appendChild(b);
    });
    g.addEventListener("keydown", function (e) { var a = Array.prototype.slice.call(g.children), i = a.indexOf(document.activeElement), d = e.key === "ArrowRight" || e.key === "ArrowDown" ? 1 : e.key === "ArrowLeft" || e.key === "ArrowUp" ? -1 : 0; if (!d || i < 0) return; e.preventDefault(); var n = a[(i + d + a.length) % a.length]; n.focus(); n.click(); });
    mark(now); return g;
  }
  /* on or off: a small lever that slides with weight */
  function lever(words, sub, sig, on, fn) {
    var b = h("button.lever", { type: "button", role: "switch", "aria-checked": String(!!on), onclick: function () { var v = b.getAttribute("aria-checked") !== "true"; b.setAttribute("aria-checked", String(v)); I.sound.play("seat"); fn(v); } }, [sig ? sign(sig) : null, h("span.ct", null, [h("b", null, words), sub ? h("small", null, sub) : null]), h("span.slot", { "aria-hidden": "true" }, [h("span.knob")])]);
    return b;
  }
  function art(kind) {
    var a = h("span.art." + kind, { "aria-hidden": "true" }); if (kind === "switch") a.appendChild(h("i.groove")); if (kind === "dial") { ["US", "FR", "HT", "GB", "ES", "DE", "CA"].forEach(function (c, i) { var f = I.flag(c), t = (i * 360 / 7 - 0) * Math.PI / 180; f.style.left = 50 + Math.sin(t) * 40 + "%"; f.style.top = 50 - Math.cos(t) * 40 + "%"; a.appendChild(f); }); } a.appendChild(h("i.orb0")); return a;
  }

  function company(box) {
    var now = I.company(), name = { mullvad: "Mullvad", proton: "Proton VPN", own: I.t("co.own") }, show = open.company || now;
    var list = choices(I.t("set.company"), now, ["mullvad", "proton", "own"].map(function (c) { return { v: c, t: name[c], p: I.t("co." + c + ".p"), sign: c === "own" ? "server" : "globe" }; }), function (v) { open.company = v; I.set("company", v); }, ".three");
    var kids = [list];
    if (show) {
      var steps = show === "own" ? [I.t("co.own.1"), I.t("co.load.more")] : show === "proton" ? [I.t("co.proton.1"), I.t("co.proton.2"), I.t("co.load.more")] : [I.t("co.mullvad.1"), I.t("co.mullvad.2"), I.t("co.load.1")];
      kids.push(h("ol.steps", null, steps.map(function (x) { return h("li", null, x); })));
      var files = T.files.filter(function (f) { return f.company === show; }), sel = null;
      if (show !== "mullvad") { sel = h("select.pick", { "aria-label": I.t("co.where") }, [h("option", { value: "" }, I.t("co.where"))].concat(I.everyCountry().sort(I.byName).map(function (c) { return h("option", { value: c }, I.country(c)); }))); }
      kids.push(h("div.row", null, [sel, I.page.key("", "file", I.t("co.load"), function () { if (sel && !sel.value) { sel.focus(); sel.classList.remove("ask"); void sel.offsetWidth; sel.classList.add("ask"); I.sound.play("no"); return; } I.ask("load", { company: show, country: sel ? sel.value : "" }); }), h("span.mute", null, files.length === 0 ? I.t("co.files.0") : files.length === 1 ? I.t("co.files.1") : I.t("co.files.n", { n: I.number(files.length) }))]));
      if (files.length) kids.push(h("ul.files", null, files.map(function (f) { return h("li", null, [f.country ? I.flag(f.country) : sign("file"), h("span", null, f.country ? I.country(f.country) : name[show]), I.page.key(".small", "", I.t("co.remove"), function () { I.ask("remove", { id: f.id }); })]); })));
      if (show === "mullvad" && I.servers.mullvad) kids.push(h("div.row.line", null, [h("span.mute", null, I.t("co.list", { company: "Mullvad", date: I.date(new Date(I.servers.mullvad.date + "T12:00:00")) })), I.page.key(".small", "", I.t("co.list.again"), function () { I.ask("list", { company: "mullvad" }); })]));
    }
    return card(I.t("set.company"), I.t("set.company.p"), kids, ".wide");
  }
  function always() { return card(I.t("set.safe"), "", [h("ul.facts", null, [["shield", "drop"], ["home", "home"], ["search", "dns"], ["globe", "apps"]].map(function (x) { return h("li", null, [sign(x[0]), h("span", null, [h("b", null, I.t("safe." + x[1])), h("small", null, I.t("safe." + x[1] + ".p"))])]); }))]); }
  function when() {
    var kids = [choices(I.t("set.when"), I.get("when", "press"), ["press", "signin", "wifi"].map(function (v, i) { return { v: v, t: I.t("when." + v), p: I.t("when." + v + ".p"), sign: ["power", "sun", "wifi"][i] }; }), function (v) { I.set("when", v); I.ask("when", { when: v }); I.sheet.again(); }, ".list")];
    if (I.get("when", "press") === "wifi") kids.push(h("div.wifi", null, [h("h4", null, I.t("wifi.h")), h("p.say", null, I.t("wifi.p")), T.own.length ? h("ul.files", null, T.own.map(function (n) { return h("li", null, [sign("wifi"), h("span", null, n), I.page.key(".small", "close", "", function () { I.ask("wifi-drop", { name: n }); })]); })) : h("p.mute", null, I.t("wifi.none")),
      T.wifi ? (T.own.indexOf(T.wifi) < 0 ? I.page.key(".small", "home", I.t("wifi.add"), function () { I.ask("wifi-add"); }) : null) : T.ask ? null : h("p.mute", null, I.t("wifi.not")),
      T.ask ? h("p.say", null, I.t("wifi.perm") + (T.always ? " " + I.t("wifi.always", { always: T.always }) : "")) : null, T.ask ? I.page.key(".small", "wifi", I.t("wifi.ask"), function () { I.ask("wifi-ask"); }) : null]));
    return card(I.t("set.when"), "", kids);
  }
  /* where Iter shows besides its page: what this device has of it */
  function show() {
    function one(k, words, sub, sig, first) { return T.can[k] === false ? null : lever(words, sub, sig, I.get(k, first) === "1", function (v) { I.set(k, v ? "1" : "0"); I.ask("show", { what: k, on: v }); }); }
    return card(I.t("set.show"), T.can.tray === false ? "" : I.t(T.platform === "fire" ? "show.fire.p" : "show.p"), [one("tray", I.t(T.platform === "mac" ? "show.mac" : T.platform === "fire" ? "show.fire" : "show.win"), "", "eye", "1"), one("dot", I.t("show.dot"), I.t("show.dot.p"), "star", "0"), h("p.fact", null, [h("b", null, I.t("show.clavis")), " " + I.t("show.clavis.p")])]);
  }
  I.sheet.pages.settings = {
    title: function () { return I.t("set.h"); },
    draw: function (b) {
      add(b, [
        card(I.t("set.control"), I.t("set.control.p"), [choices(I.t("set.control"), I.page.control(), I.page.CONTROLS.map(function (c) { return { v: c, t: I.t("ctl." + c), p: I.t("ctl." + c + ".p"), art: art(c) }; }), function (v) { I.set("control", v); }, ".three.arts")], ".wide"),
        company(b), when(),
        card(I.t("set.key"), "", [choices(I.t("set.key"), I.get("seal", "1"), [{ v: "1", t: I.t("key.sealed"), p: I.t("key.sealed.p"), sign: "lock" }, { v: "0", t: I.t("key.each"), p: I.t("key.each.p"), sign: "file" }], function (v) { I.set("seal", v); I.ask("seal", { on: v === "1" }); }, ".list")]),
        always(), show(),
        card(I.t("set.look"), "", [
          h("div.row", null, [h("span.lab", null, I.t("theme")), choices(I.t("theme"), I.get("look", "auto"), [["day", "sun"], ["night", "moon"], ["auto", "auto"]].map(function (x) { return { v: x[0], t: I.t("theme." + x[0]), sign: x[1] }; }), function (v, k) { I.setLook(v, k); }, ".pills")]),
          h("div.row", null, [h("span.lab", null, I.t("disp.vol")), choices(I.t("disp.vol"), I.get("vol", "0.6"), [["0.3", "soft"], ["0.6", "mid"], ["1", "full"]].map(function (x) { return { v: x[0], t: I.t("disp.vol." + x[1]) }; }), function (v) { I.set("vol", v); I.sound.play("lamp"); }, ".pills")]),
          lever(I.t("disp.sound"), "", "sound", I.get("sound", "1") === "1", function (v) { I.set("sound", v ? "1" : "0"); if (v) I.sound.play("lamp"); }),
          lever(I.t("calm"), I.t("calm.p"), "leaf", I.get("calm", "0") === "1", function (v) { I.set("calm", v ? "1" : "0"); })]),
        card(I.t("set.keep"), I.t("set.keep.p"), [h("div.row", null, [I.get("last", "") ? [I.flag(I.get("last", "")), h("span", null, I.country(I.get("last", "")) + ", " + I.when(new Date(parseInt(I.get("lastAt", "0"), 10) || Date.now()))), I.page.key(".small", "", I.t("keep.clear"), function () { I.set("last", null); I.set("lastAt", null); I.ask("forget"); I.sheet.again(); I.page.stand(); })] : h("p.mute", null, I.t("keep.nothing"))])]),
        card(I.t("set.about"), "", [h("div.row.about", null, [h("span.seal.big", { "aria-hidden": "true" }), h("div", null, [h("b.cap", null, "Iter"), h("p", null, I.t("app.means")), h("p.mute", null, I.t("foot.made") + ". © 2026 Yannie D. Forest. " + I.t("foot.rights")), h("p.mute", null, "Iter " + I.BUILD.number)])]),
          h("div.row", null, [h("span.lab", null, I.t("about.lang")), I.langKey("setLang", true)]),
          h("div.row", null, [I.page.key("", "star", I.t("news.title"), function () { I.sheet.open("news"); }), I.page.key("", "book", I.t("guide.h"), function () { I.sheet.open("guide"); }), I.page.key("", "shield", I.t("terms.h"), function () { I.sheet.open("terms"); }), I.page.key("", "file", I.t("about.licence"), function () { I.sheet.open("licence"); })])], ".wide")
      ]);
    }
  };
  /* what became of a file or a list; a file or a key that was not taken is said at more length */
  var SAID = { loaded: "co.loaded", removed: "co.removed", bad: "co.bad", nodns: "co.nodns", other: "co.other", nolist: "co.list.fail" };
  I.on("said", function (m) { if (I.sheet.now() !== "settings" || !SAID.hasOwnProperty(m.what)) return; I.page.say(I.t(SAID[m.what], { company: I.COMPANIES.mullvad })); I.sound.play(m.what === "loaded" || m.what === "removed" ? "seat" : "no"); });
})();
