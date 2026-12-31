/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The language list, opened from the flag, as in every app of the family: each language in its own words with its name in the language
   in use beneath; the rows lie flat and rise under the pointer, and sink when pressed; the chosen language sits on a soft seat that
   glides to a new choice while its tick draws itself; the list says its words in the new language for a moment, and closes. A letter
   finds a language; the arrows, Home and End move through it; Escape or Tab closes it, a press outside it too. Once a language is
   chosen, the flag turns like a coin. */
"use strict";
(function () {
  var pop = null, grid = null, seat = null, title = null, say = null, foot = null, from = null, shutT = 0, later = [], keys = [];
  function said() { return I.t("lang.key", { name: I.t("lang." + I.tongue()) }); }
  function isOpen() { return !!(pop && !pop.hidden && !pop.classList.contains("shut")); }

  /* a flag key: the flag of the language in use; pressed, the list opens beside it. named: the language's own name beside the flag */
  I.langKey = function (id, named) {
    var f = I.flag(I.langFlag[I.tongue()]), n = named ? h("span.langname", { lang: I.htmlLang() }, I.t("lang." + I.tongue())) : null;
    var k = h("button.key.pop.langkey" + (named ? ".named" : ".round") + "#" + id, { type: "button", "aria-haspopup": "dialog", "aria-expanded": "false", translate: "no" }, [f, n]);
    k.addEventListener("click", function (e) { e.stopPropagation(); if (isOpen() && from === k) close(true); else open(k); });
    k.addEventListener("keydown", function (e) { if ((e.key === "ArrowDown" || e.key === "ArrowUp") && !(isOpen() && from === k)) { e.preventDefault(); open(k); } });
    f.__code = I.langFlag[I.tongue()]; if (named) k.setAttribute("aria-label", said()); else I.tip(k, said());
    k.__say = function () { I.page.coin(f, I.langFlag[I.tongue()]); if (n) { n.textContent = I.t("lang." + I.tongue()); n.lang = I.htmlLang(); k.setAttribute("aria-label", said()); } else I.tip(k, said()); };
    keys = keys.filter(function (x) { return x.isConnected; }); keys.push(k); return k;
  };
  I.on("lang", function () { keys.forEach(function (k) { k.__say(); }); });

  function words() { title.textContent = I.t("language"); say.textContent = I.t("lang.say"); foot.textContent = I.t("lang.foot"); }
  function build() {
    if (pop) return;
    title = h("div.lp-title#lpTitle"); say = h("p.lp-say"); foot = h("p.lp-foot"); grid = h("div.lp-grid", { role: "listbox", "aria-labelledby": "lpTitle" });
    pop = h("div.langpop", { role: "dialog", "aria-labelledby": "lpTitle", translate: "no", hidden: true }, [h("div.lp-head", null, [sign("globe"), title]), say, grid, foot]);
    grid.addEventListener("keydown", nav); document.body.appendChild(pop);
  }
  function second(c) { return c === I.tongue() ? "" : I.t("lang.in." + c); }
  function plain(x) { try { return String(x || "").normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase(); } catch (e) { return String(x || "").toLowerCase(); } }
  function rows() {
    clear(grid); seat = h("span.lp-seat", { "aria-hidden": "true" }); grid.appendChild(seat);
    I.TONGUES.forEach(function (c, i) {
      var on = c === I.tongue(), b = h("button.lp-row", { type: "button", role: "option", "data-lang": c, lang: I.htmlLang(c), "aria-selected": String(on), tabindex: on ? "0" : "-1", style: "--i:" + i, onclick: function () { choose(c); } },
        [I.flag(I.langFlag[c]), h("span.lp-txt", null, [h("span.lp-n", null, I.t("lang." + c)), h("span.lp-e", { lang: I.htmlLang() }, second(c))]), h("span.lp-tick", null, s("svg", { viewBox: "0 0 16 16", "aria-hidden": "true" }, [s("path", { d: "M3.5 8.4l3 3 6-6.6" })]))]);
      b.__find = [I.t("lang." + c), I.t("lang.in." + c), I.t("lang.in." + c, null, "en")].map(plain); grid.appendChild(b);
    });
  }
  function placeSeat(glide) {
    var on = grid.querySelector('.lp-row[aria-selected="true"]'); if (!on) return; if (!glide || I.calm()) seat.style.transition = "none";
    seat.style.width = on.offsetWidth + "px"; seat.style.height = on.offsetHeight + "px"; seat.style.transform = "translate(" + on.offsetLeft + "px," + on.offsetTop + "px)"; seat.style.opacity = "1";
    if (!glide || I.calm()) { void seat.offsetWidth; seat.style.transition = ""; }
  }
  /* beside its key: below it when there is room, else above it; never off the window, and whole wherever the window is tall enough */
  function place(k) {
    var r = k.getBoundingClientRect(), vw = innerWidth, vh = innerHeight; pop.style.maxHeight = ""; pop.style.visibility = "hidden"; pop.hidden = false; pop.classList.remove("open", "shut");
    var hgt = pop.offsetHeight, w = pop.offsetWidth, below = vh - r.bottom - 16, above = r.top - 16, up = hgt > below && above > below;
    if (hgt > vh - 16) { pop.style.maxHeight = Math.max(160, vh - 16) + "px"; hgt = pop.offsetHeight; }
    var top = up ? Math.max(8, r.top - 8 - hgt) : Math.max(8, Math.min(vh - 8 - hgt, r.bottom + 8)), left = Math.max(8, Math.min(vw - 8 - w, r.left + r.width / 2 > vw / 2 ? r.right - w : r.left));
    pop.style.top = Math.round(top) + "px"; pop.style.left = Math.round(left) + "px"; pop.classList.toggle("up", up); pop.style.transformOrigin = Math.round(Math.max(12, Math.min(w - 12, r.left + r.width / 2 - left))) + "px " + (up ? "100%" : "0"); pop.style.visibility = "";
  }
  function open(k) {
    build(); clearTimeout(shutT); later.forEach(clearTimeout); later = []; if (from && from !== k) from.setAttribute("aria-expanded", "false"); from = k; words(); rows(); place(k); placeSeat(false);
    if (!I.calm()) { void pop.offsetWidth; pop.classList.add("open"); } k.setAttribute("aria-expanded", "true"); I.sound.play("page");
    setTimeout(function () { var on = grid.querySelector('[aria-selected="true"]'); if (on && isOpen()) on.focus({ preventScroll: true }); }, 40);
  }
  function close(back) {
    if (!pop || pop.hidden) return; later.forEach(clearTimeout); later = []; if (from) from.setAttribute("aria-expanded", "false"); if (back && from && from.isConnected) from.focus({ preventScroll: true });
    if (I.calm()) { pop.hidden = true; pop.classList.remove("open"); return; } pop.classList.remove("open"); void pop.offsetWidth; pop.classList.add("shut"); clearTimeout(shutT); shutT = setTimeout(function () { pop.hidden = true; pop.classList.remove("shut"); }, 160);
  }
  function choose(c) {
    if (!isOpen()) return; if (c === I.tongue()) { I.setLang(c); close(true); return; } var q = I.calm();
    Array.prototype.forEach.call(grid.querySelectorAll(".lp-row"), function (r) { var on = r.getAttribute("data-lang") === c; r.setAttribute("aria-selected", String(on)); r.tabIndex = on ? 0 : -1; }); placeSeat(true);
    later.push(setTimeout(function () { I.setLang(c); if (isOpen()) { words(); Array.prototype.forEach.call(grid.querySelectorAll(".lp-row"), function (b) { var e = b.querySelector(".lp-e"); e.textContent = second(b.getAttribute("data-lang")); e.lang = I.htmlLang(); }); if (from && !from.isConnected) from = document.getElementById(from.id) || null; placeSeat(false); } }, q ? 0 : 200));
    later.push(setTimeout(function () { close(true); }, q ? 150 : 660));
  }
  var typed = "", typedAt = 0;
  function nav(e) {
    var rs = Array.prototype.slice.call(grid.querySelectorAll(".lp-row")), i = rs.indexOf(document.activeElement), j = -1;
    if (e.key === "ArrowDown" || e.key === "ArrowRight") j = Math.min(rs.length - 1, i + 1); else if (e.key === "ArrowUp" || e.key === "ArrowLeft") j = Math.max(0, i - 1); else if (e.key === "Home") j = 0; else if (e.key === "End") j = rs.length - 1;
    else if (e.key === "Tab") { e.preventDefault(); close(true); return; }
    else if (e.key && e.key.length === 1 && /\S/.test(e.key) && !e.ctrlKey && !e.metaKey && !e.altKey) {
      var now = Date.now(); typed = (now - typedAt > 800 ? "" : typed) + plain(e.key); typedAt = now; var start = typed.length === 1 ? i + 1 : Math.max(0, i);
      for (var n = 0; n < rs.length; n++) { var r = rs[(start + n + rs.length) % rs.length]; if (r.__find.some(function (f) { return f && f.indexOf(typed) === 0; })) { j = rs.indexOf(r); break; } }
    }
    if (j >= 0) { e.preventDefault(); rs.forEach(function (r, n) { r.tabIndex = n === j ? 0 : -1; }); rs[j].focus(); }
  }
  window.addEventListener("keydown", function (e) { if (e.key === "Escape" && isOpen()) { e.stopPropagation(); e.preventDefault(); close(true); } }, true);
  document.addEventListener("pointerdown", function (e) { if (isOpen() && !(e.target.closest && e.target.closest(".langpop, .langkey"))) close(false); }, true);
  window.addEventListener("resize", function () { if (isOpen()) { if (from && from.isConnected) { place(from); placeSeat(false); } else close(false); } });
  I.langList = { open: open, close: close, choose: choose, isOpen: isOpen };
})();
