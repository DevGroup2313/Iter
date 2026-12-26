/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The page: the control in the middle (the globe, the switch or the dial), the chosen country beneath it with how things stand, the
   keys, and beside them the countries: the owner's six first, then every other, with a find box. Words follow the language at once. */
"use strict";
(function () {
  var P = I.page = {}, T = I.tunnel, dom = {}, find = "";
  function key(cls, sig, words, fn) { return h("button.key.pop" + cls, { type: "button", onclick: fn }, [sig ? sign(sig) : null, words ? h("span", null, words) : null]); }
  P.key = key;

  /* words that change: the old go one way and the new come from the other, like cards */
  P.swap = function (n, words, dir) {
    if (n.__words === words) return; n.__words = words;
    var now = h("span.w", null, words); if (I.calm() || !dir || !n.firstChild) { clear(n); n.appendChild(now); return; }
    Array.prototype.slice.call(n.children).forEach(function (o, i, a) { if (i < a.length - 1) o.remove(); else { o.className = "w out " + dir; o.setAttribute("aria-hidden", "true"); setTimeout(function () { o.remove(); }, 260); } });
    now.classList.add("in", dir); n.appendChild(now);
  };
  /* a flag that turns like a coin and comes round as another */
  P.coin = function (n, code) {
    if (n.__code === code) return; var first = !n.__code; n.__code = code;
    if (first || I.calm()) { I.reflag(n, code); return; }
    n.classList.remove("coin"); void n.offsetWidth; n.classList.add("coin"); setTimeout(function () { I.reflag(n, n.__code); }, 190); setTimeout(function () { n.classList.remove("coin"); }, 470);
  };

  /* ---------- the bar at the top ---------- */
  function lookKey() {
    var k = key(".round", I.look() === "night" ? "moon" : "sun", "", function () { I.setLook(I.look() === "night" ? "day" : "night", k); I.sound.play("lamp"); });
    function say() { var n = I.look() === "night"; I.tip(k, I.t(n ? "theme.day" : "theme.night")); var s = k.querySelector(".sign"); if (s.__n !== n) { s.__n = n; k.replaceChild(sign(n ? "sun" : "moon", "turns"), s); k.querySelector(".sign").__n = n; } }
    say(); I.on("look", say); I.on("lang", say); return k;
  }
  function soundKey() {
    var k = key(".round", "sound", "", function () { var on = I.get("sound", "1") !== "1"; I.set("sound", on ? "1" : "0"); if (on) I.sound.play("lamp"); });
    function say() { var on = I.sound.on(), s = k.querySelector(".sign"); I.tip(k, I.t("disp.sound") + ": " + I.t(on ? "on" : "off")); k.setAttribute("aria-pressed", String(on)); if (s.__n !== on) { k.replaceChild(sign(on ? "sound" : "mute"), s); k.querySelector(".sign").__n = on; } }
    say(); ["set:sound", "set:calm", "lang"].forEach(function (w) { I.on(w, say); }); return k;
  }
  function openKey(sig, words, what) { var k = key(".round", sig, "", function () { I.tell("open", what); }); function say() { I.tip(k, I.t(words)); } say(); I.on("lang", say); return k; }
  function top() {
    var mark = h("div.mark", null, [h("span.seal", { "aria-hidden": "true" }), h("div.name", null, [h("b", null, "Iter"), dom.tag = h("span", null, I.t("app.tag"))])]);
    return h("header.top", null, [mark, h("div.capsule", { role: "toolbar" }, [lookKey(), soundKey(), I.langKey("topLang"), openKey("book", "guide.h", "guide"), openKey("gear", "set.h", "settings")])]);
  }

  /* ---------- the control, the country and the keys ---------- */
  P.CONTROLS = ["globe", "switch", "dial"];
  P.control = function () { var c = I.get("control", "globe"); return P.CONTROLS.indexOf(c) >= 0 ? c : "globe"; };
  I.controls = {};
  I.controls.globe = {
    draw: function (box) {
      var seat = h("div.globeseat", { tabindex: "0", role: "group", "aria-label": I.t("home.hint"), onkeydown: P.steps }, [h("span.halo", { "aria-hidden": "true" }), h("span.under", { "aria-hidden": "true" })]), tag = h("div.landtag", { hidden: true, "aria-hidden": "true" });
      var orb = h("div.orb"); seat.appendChild(orb); seat.appendChild(tag); box.appendChild(seat);
      I.earth.shift = 0;
      I.earth.mount(orb, {
        pick: function (c) { if (I.served().indexOf(c) >= 0) { if (c === I.choice()) { I.earth.turnTo(c); I.sound.play("seat"); } else { I.choose(c, "tap"); I.sound.play("seat"); } } else P.nosrv(c); },
        over: function (c, e) {
          if (!c) { tag.classList.remove("on"); tag.__c = ""; return; }
          if (tag.__c !== c) { var ok = I.served().indexOf(c) >= 0; tag.__c = c; clear(tag); add(tag, [I.flag(c), h("span", null, [h("b", null, I.country(c)), ok ? null : h("i", null, I.t(I.byFile() ? "home.nofile" : "home.nosrv"))])]); tag.classList.toggle("none", !ok); tag.hidden = false; }
          var r = seat.getBoundingClientRect(); tag.style.transform = "translate(" + Math.round(e.clientX - r.left) + "px," + Math.round(e.clientY - r.top) + "px)"; tag.classList.add("on");
        }
      });
      return { gone: function () { } };
    }
  };
  /* the arrows step through the countries; Enter does what the main key does */
  P.steps = function (e) {
    if (e.target !== e.currentTarget) return;
    if (e.key === "ArrowRight" || e.key === "ArrowDown") { I.step(1); I.sound.play("tick", { k: .7 }); } else if (e.key === "ArrowLeft" || e.key === "ArrowUp") { I.step(-1); I.sound.play("tick", { k: .7 }); }
    else if (e.key === "Enter" || e.key === " ") { I.sound.play("tap"); I.press(); } else return;
    e.preventDefault();
  };
  P.nosrv = function (c) { I.sound.play("no"); if (I.byFile()) say(I.t("home.nofile"), I.t("home.nofile.p"), c); else say(I.t("home.nosrv"), I.t("home.nosrv.p", { company: I.companyName() || "Mullvad" }), c); };
  var sayT = 0;
  function say(a, b, c) {
    if (!dom.say) return; clearTimeout(sayT); clear(dom.say); var over = I.sheet.now() ? document.querySelector(".sheet") : null, at = over || dom.stage; dom.say.classList.toggle("over", !!over); if (dom.say.parentNode !== at) at.appendChild(dom.say);   /* over an open sheet, not behind it */
    add(dom.say, [c ? I.flag(c) : null, h("span", null, [h("b", null, c ? I.country(c) + ": " + a.charAt(0).toLowerCase() + a.slice(1) : a), b ? " " + b : null])]);
    dom.say.hidden = false; dom.say.classList.remove("on"); void dom.say.offsetWidth; dom.say.classList.add("on"); sayT = setTimeout(function () { dom.say.classList.remove("on"); }, Math.max(5200, 2400 + 62 * dom.say.textContent.length));   /* long enough to be read */
  }
  P.say = say;

  var part = null;
  function control(arrive) {
    var name = P.control(); if (part && part.gone) part.gone(); clear(dom.play); dom.stage.setAttribute("data-control", name);
    part = I.controls[name].draw(dom.play); stand();
    if (arrive && !I.calm()) { dom.play.classList.remove("arrive"); void dom.play.offsetWidth; dom.play.classList.add("arrive"); }
  }

  /* how things stand, in words, and what the keys do */
  function stand(dir) {
    var s = T.state, c = I.choice(), here = s === "on" && c === T.country, set = I.setUp(), w, p, k = "", sig = "power", second = "", busy = false;
    if (!set && s === "off") { w = I.t("st.setup"); p = I.t("st.setup.p"); k = "key.setup"; sig = "gear"; }
    else if (s === "opening") { w = I.t("st.opening"); p = I.t("st.opening.p"); k = "key.stop"; sig = "stop"; }
    else if (s === "closing") { w = I.t("st.closing"); p = ""; k = "key.off"; busy = true; }
    else if (s === "lost") { w = I.t("st.lost"); p = I.t("st.lost.p"); k = "key.again"; second = "key.unblock"; }
    else if (s === "on" && !here) { w = I.t("st.say", { state: I.t("st.on"), country: I.country(T.country) }); p = I.t("st.since", { time: I.time(T.since || new Date()) }); k = "key.move"; sig = "globe"; second = "key.off"; }
    else if (s === "on") { w = I.t("st.on"); p = I.t("st.on.p"); k = "key.off"; }
    else { w = I.t("st.off"); p = I.t("st.off.p"); k = "key.connect"; }
    if (T.err && s === "off" && I.has(T.err)) { w = I.t("st.off"); p = I.t(T.err); }
    document.documentElement.setAttribute("data-state", s === "off" && !set ? "setup" : s); dom.stage.setAttribute("data-here", here ? "1" : "0");
    if (c) P.coin(dom.flag, c); dom.flag.hidden = !c; P.swap(dom.name, c ? I.country(c) : I.t("home.choose"), dir);
    P.swap(dom.word, w, dir ? "" : "up"); dom.since.textContent = s === "on" && here && T.since ? I.t("st.since", { time: I.time(T.since) }) : ""; P.swap(dom.note, p, dir ? "" : "up"); dom.note.classList.toggle("alert", s === "lost" || !!T.err);
    var sw = P.control() !== "globe", needs = !sw || k !== "key.connect" && k !== "key.off" && k !== "key.stop";
    dom.main.hidden = !needs; dom.main.disabled = busy; dom.main.classList.toggle("quiet", k === "key.off" || k === "key.stop"); P.swap(dom.mainw, I.t(k), dir ? "" : "up");
    if (dom.main.__s !== sig) { dom.main.__s = sig; dom.main.replaceChild(sign(sig), dom.main.querySelector(".sign")); }
    dom.second.hidden = !second; dom.second.textContent = second ? I.t(second) : ""; dom.stage.setAttribute("data-second", second ? "1" : "0");
    dom.prev.disabled = dom.next.disabled = I.served().length < 2;
    var last = I.get("last", ""), at = parseInt(I.get("lastAt", ""), 10);
    dom.last.textContent = s === "off" && last && at ? I.t("home.last", { country: I.country(last), when: I.when(new Date(at)) }) : s === "off" ? I.t("home.hint") : I.company() === "own" ? I.t("home.through.own") : I.t("home.through", { company: I.companyName() });
    if (dom.pre) dom.pre.lastChild.hidden = s !== "on";
    marks(); if (part && part.stand) part.stand();
  }
  P.stand = stand;

  /* ---------- the countries beside it ---------- */
  function land(c, big) {
    var b = h("button.land.pop" + (big ? ".big" : ""), { type: "button", "data-code": c, "data-lean": big ? "1" : ".8", onclick: function () { if (c === I.choice() && T.state === "off") I.earth.turnTo(c); I.choose(c, "list"); } }, [I.flag(c), h("span.n", null, I.country(c)), h("span.bead", { "aria-hidden": "true" })]);
    return b;
  }
  function marks() {
    var c = I.choice(); Array.prototype.forEach.call(dom.side.querySelectorAll(".land"), function (b) { var k = b.getAttribute("data-code"), on = k === c, lit = k === T.country && T.state !== "off"; if ((b.getAttribute("aria-pressed") === "true") !== on || !b.hasAttribute("aria-pressed")) b.setAttribute("aria-pressed", String(on)); b.classList.toggle("lit", lit && T.state === "on"); });
  }
  function plain(x) { try { return String(x).normalize("NFD").replace(/[\u0300-\u036f]/g, "").replace(/[’']/g, " ").toLowerCase(); } catch (e) { return String(x).toLowerCase(); } }
  function lands(arrive) {
    var o = I.order(), f = plain(find).trim(); clear(dom.first); clear(dom.rest); dom.none.hidden = true;
    if (f) {
      var hit = o.all.filter(function (c) { return [I.country(c), I.country(c, "en"), c].some(function (n) { n = plain(n); return n.indexOf(f) === 0 || n.indexOf(" " + f) > 0 || (f.length > 2 && n.indexOf(f) >= 0); }); }).sort(function (a, b) { var x = plain(I.country(a)).indexOf(f) === 0 ? 0 : 1, y = plain(I.country(b)).indexOf(f) === 0 ? 0 : 1; return x - y || I.byName(a, b); });
      dom.firstBox.hidden = true; dom.restH.textContent = I.t("home.countries"); hit.forEach(function (c) { dom.rest.appendChild(land(c)); }); dom.none.hidden = hit.length > 0; dom.restBox.classList.add("finding"); dom.restBox.hidden = false;
    } else {
      dom.firstBox.hidden = !o.first.length; dom.restH.textContent = I.t(o.first.length ? "home.others" : "home.countries"); dom.restBox.classList.remove("finding");
      o.first.forEach(function (c) { dom.first.appendChild(land(c, true)); }); o.rest.forEach(function (c) { dom.rest.appendChild(land(c)); }); dom.restBox.hidden = !o.rest.length;
    }
    dom.count.textContent = String((f ? dom.rest.children.length : o.rest.length)); dom.rest.scrollTop = 0; marks(); if (arrive) I.arrive(dom.side, ".land"); edges();
  }
  /* the list fades where there is more to see */
  function edges() { var r = dom.rest, more = r.scrollHeight - r.clientHeight - r.scrollTop > 6; r.classList.toggle("more", more); r.classList.toggle("less", r.scrollTop > 6); }

  P.draw = function () {
    var root = document.getElementById("app"); clear(root); find = "";
    dom.play = h("div.play"); dom.flag = h("span.flag.face", { "aria-hidden": "true" }); dom.name = h("h1.country"); dom.word = h("b.word"); dom.since = h("span.since"); dom.note = h("p.note"); dom.mainw = h("span");
    dom.main = h("button.key.pop.main", { type: "button", onclick: function () { I.press(); } }, [sign("power"), dom.mainw]);
    dom.second = h("button.key.pop.small", { type: "button", onclick: function () { I.ask(T.state === "lost" ? "unblock" : "off"); } });
    dom.prev = key(".round.step", "prev", "", function () { I.step(-1); I.sound.play("tick", { k: .8, pan: -.3 }); }); dom.next = key(".round.step", "next", "", function () { I.step(1); I.sound.play("tick", { k: .8, pan: .3 }); });
    dom.say = h("div.say", { role: "status", hidden: true }); dom.last = h("p.last");
    dom.stage = h("section.stage", null, [dom.play, h("div.place", null, [h("div.who", null, [dom.flag, dom.name]), h("p.state", { role: "status" }, [h("span.lamp", { "aria-hidden": "true" }), dom.word, dom.since]), dom.note]), h("div.keys", null, [dom.prev, dom.main, dom.next]), h("div.under-keys", null, [dom.second]), dom.last, dom.pre = I.PREVIEW ? h("div.acted", null, [h("span"), key(".small", "", " ", function () { I.ask("lose"); })]) : null, dom.say]);
    dom.first = h("div.lands.first"); dom.rest = h("div.lands.rest"); dom.none = h("p.none", { hidden: true }); dom.count = h("span.count"); dom.restH = h("span"); dom.firstH = h("h2");
    dom.find = h("input", { type: "search", autocomplete: "off", spellcheck: "false", oninput: function () { find = dom.find.value; lands(true); }, onkeydown: function (e) { if (e.key === "Enter") { var b = dom.rest.querySelector(".land"); if (b && find) { b.click(); dom.find.value = find = ""; lands(true); I.sound.play("seat"); } } else if (e.key === "Escape" && find) { e.stopPropagation(); dom.find.value = find = ""; lands(true); } } });
    dom.firstBox = h("section.box.first", null, [dom.firstH, dom.first]); dom.restBox = h("section.box.others", null, [h("h2", null, [dom.restH, dom.count]), h("label.find", null, [sign("search"), dom.find]), dom.rest, dom.none]);
    dom.side = h("aside.side", null, [dom.firstBox, dom.restBox]);
    add(root, [top(), h("main.home", null, [dom.stage, dom.side])]); dom.rest.addEventListener("scroll", edges, { passive: true }); window.addEventListener("resize", edges);
    words(); control(false); lands(false);
  };
  function words() {
    dom.tag.textContent = I.t("app.tag"); dom.firstH.textContent = I.t("home.yours"); dom.find.setAttribute("placeholder", I.t("home.find")); dom.find.setAttribute("aria-label", I.t("home.find")); dom.none.textContent = I.t("home.nofind");
    if (dom.pre) { dom.pre.firstChild.textContent = I.t("pre.note"); dom.pre.lastChild.firstChild.textContent = I.t("pre.drop"); }
    I.tip(dom.prev, I.t("home.prev")); I.tip(dom.next, I.t("home.next")); document.title = "Iter";
  }
  I.on("lang", function () { if (!dom.stage) return; words(); lands(false); control(false); });
  I.on("choice", function (how) { if (dom.stage) stand(how === "prev" ? "right" : "left"); });
  I.on("tunnel", function () { if (!dom.stage) return; stand(); if (T.err && T.state === "on" && I.has(T.err)) { say(I.t(T.err)); I.sound.play("no"); } });   /* a move that could not begin leaves everything as it was */
  I.on("pick", function (c) { if (!dom.stage) return; I.sheet.close(); if (I.served().indexOf(c) >= 0) I.choose(c, "pick"); else P.nosrv(c); });
  ["files", "served", "set:company"].forEach(function (w) { I.on(w, function () { if (dom.stage) { lands(true); stand(); } }); });
  I.on("set:control", function () { if (dom.stage) control(true); });
})();
