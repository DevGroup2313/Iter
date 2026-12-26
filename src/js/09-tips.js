/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The name of a key that shows only a sign: a small raised label beside it, after a moment's rest of the pointer or at once for the
   keyboard; gone when the key is pressed. (The key itself always carries its name for a screen reader.) */
"use strict";
(function () {
  var tip = null, due = 0, now = null, warm = 0;
  function show(k) {
    var w = k.getAttribute("data-tip"); if (!w || k.getAttribute("aria-expanded") === "true") return;
    if (!tip) { tip = h("div.tip", { role: "presentation" }); document.body.appendChild(tip); }
    tip.textContent = w; tip.classList.remove("on"); tip.hidden = false; now = k;
    var r = k.getBoundingClientRect(), b = tip.getBoundingClientRect(), up = r.bottom + b.height + 14 > innerHeight, x = Math.max(8, Math.min(innerWidth - b.width - 8, r.left + r.width / 2 - b.width / 2));
    tip.style.left = Math.round(x) + "px"; tip.style.top = Math.round(up ? r.top - b.height - 9 : r.bottom + 9) + "px"; tip.style.setProperty("--ty", up ? "5px" : "-5px");
    void tip.offsetWidth; tip.classList.add("on");
  }
  function hide() { clearTimeout(due); due = 0; if (tip && now) { tip.classList.remove("on"); now = null; warm = Date.now(); } }
  I.tip = function (k, words) { k.setAttribute("data-tip", words); k.setAttribute("aria-label", words); if (now === k && tip) tip.textContent = words; return k; };
  document.addEventListener("pointerover", function (e) {
    if (e.pointerType === "touch") return; var k = e.target.closest && e.target.closest("[data-tip]"); if (k === now) return; hide(); if (!k) return;
    due = setTimeout(function () { show(k); }, Date.now() - warm < 400 ? 60 : 480);
  });
  document.addEventListener("focusin", function (e) { var k = e.target; try { if (k.matches && k.matches("[data-tip]:focus-visible")) { hide(); show(k); } } catch (x) { } });   /* an older web view does not know those words */
  document.addEventListener("focusout", hide); document.addEventListener("pointerdown", hide, true); document.addEventListener("scroll", hide, true);
  window.addEventListener("keydown", function (e) { if (e.key === "Escape") hide(); });
})();
