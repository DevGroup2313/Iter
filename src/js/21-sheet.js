/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The sheet: Settings, the Guide and the texts open on it, over the page, with weight; the page steps back a little behind it. It
   closes with its key, with Escape or with a press beside it, and the keyboard goes back to the key that opened it. */
"use strict";
(function () {
  var S = I.sheet = {}, el = null, head = null, body = null, back = null, now = "", opener = null, shutT = 0, bk = null, trail = [];
  S.pages = {};                                                                                    /* name: {title: fn, draw: fn(body)} */
  function build() {
    if (el) return; head = h("h2.sheet-h#sheetH"); body = h("div.sheet-b", { tabindex: "-1" });
    bk = I.page.key(".round.small", "back", "", function () { S.back(); });
    var x = I.page.key(".round.small", "close", "", function () { S.close(); }); S.__say = function () { I.tip(x, I.t("close")); I.tip(bk, I.t("back")); };
    el = h("section.sheet", { role: "dialog", "aria-modal": "true", "aria-labelledby": "sheetH" }, [h("header", null, [bk, head, x]), body]); back = h("div.veil", { hidden: true, onpointerdown: function (e) { if (e.target === back) S.close(); } }, [el]); document.body.appendChild(back);
    back.addEventListener("keydown", function (e) {
      if (e.key !== "Tab") return; var f = Array.prototype.filter.call(el.querySelectorAll("button, input, a[href], select, [tabindex='0']"), function (n) { return !n.disabled && n.offsetParent !== null; }); if (!f.length) return;
      if (e.shiftKey && (document.activeElement === f[0] || document.activeElement === body)) { e.preventDefault(); f[f.length - 1].focus(); } else if (!e.shiftKey && document.activeElement === f[f.length - 1]) { e.preventDefault(); f[0].focus(); }
    });
    window.addEventListener("keydown", function (e) { if (e.key === "Escape" && now) { e.preventDefault(); S.close(); } });
  }
  function fill(keep) { var y = keep ? body.scrollTop : 0, p = S.pages[now]; clear(body); body.className = "sheet-b " + now; head.textContent = p.title(); p.draw(body); body.scrollTop = y; bk.style.visibility = trail.length > 1 ? "" : "hidden"; S.__say(); }
  S.open = function (n) {
    if (!S.pages[n]) return; build(); var was = now; if (!was) { opener = document.activeElement; trail = []; } if (trail[trail.length - 1] !== n) trail.push(n); now = n; fill(false); I.sound.play("page"); clearTimeout(shutT);
    if (!was) { back.hidden = false; back.classList.remove("shut"); void back.offsetWidth; back.classList.add("open"); document.documentElement.classList.add("behind"); }
    I.arrive(body, ".card, .chapter, .tabs"); body.focus({ preventScroll: true });
  };
  S.close = function () {
    if (!now) return; now = ""; trail = []; document.documentElement.classList.remove("behind"); back.classList.remove("open"); back.classList.add("shut"); clearTimeout(shutT); shutT = setTimeout(function () { back.hidden = true; back.classList.remove("shut"); clear(body); }, I.calm() ? 0 : 240);
    if (opener && opener.isConnected) opener.focus({ preventScroll: true }); I.tell("closed");
  };
  S.back = function () { if (!now || trail.length < 2) return false; trail.pop(); S.open(trail.pop()); return true; };
  S.again = function () { if (now) fill(true); }; S.now = function () { return now; };
  I.on("open", function (n) { S.open(n); });
  ["lang", "files", "served", "wifi", "device", "set:company"].forEach(function (w) { I.on(w, function () { S.again(); }); });

  /* a question that wants an answer before anything is done. The quiet key, Escape and a press beside it all mean no */
  I.pose = function (title, words, yes, fn) {
    if (document.querySelector(".pose")) return; var from = document.activeElement, over = false;
    function done(v) { if (over) return; over = true; window.removeEventListener("keydown", keys, true); d.classList.add("gone"); setTimeout(function () { d.remove(); }, I.calm() ? 0 : 260); if (from && from.isConnected) from.focus({ preventScroll: true }); I.sound.play(v ? "seat" : "tap"); if (v) fn(); }
    var no = h("button.key.pop", { type: "button", onclick: function () { done(false); } }, [h("span", null, I.t("cancel"))]), go = h("button.key.pop", { type: "button", onclick: function () { done(true); } }, [h("span", null, yes)]);
    function keys(e) { if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); done(false); } else if (e.key === "Tab") { e.preventDefault(); (document.activeElement === no ? go : no).focus(); } }
    var d = h("div.pose", { role: "alertdialog", "aria-modal": "true", "aria-labelledby": "poseH", "aria-describedby": "poseP", onpointerdown: function (e) { if (e.target === d) done(false); } }, [h("div.posecard", null, [h("span.seal", { "aria-hidden": "true" }), h("h2#poseH", null, title), h("p#poseP", null, words), h("div.row.end", null, [no, go])])]);
    document.body.appendChild(d); window.addEventListener("keydown", keys, true); I.sound.play("page"); no.focus({ preventScroll: true });
  };
  /* the device's own way back (a tablet has a key for it): what lies on top goes first. It says whether there was anything */
  I.back = function () {
    if (document.querySelector(".pose:not(.gone)") || I.langList.isOpen()) { (document.activeElement || document.body).dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true })); return true; }
    if (S.back()) return true; if (now) { S.close(); return true; } return false;
  };
  I.on("quit", function () { if (I.tunnel.state === "off") I.ask("quit"); else I.pose(I.t("tray.quit"), I.t("tray.quit.ask"), I.t("tray.quit"), function () { I.ask("quit"); }); });
})();
