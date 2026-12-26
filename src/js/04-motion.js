/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   How things move: the family's signature lift (a thing leans towards the pointer and rises out of the page, and sinks when pressed),
   weights on springs, and one clock for everything that moves, which stops when nothing does. */
"use strict";
(function () {
  /* the lift: anything with the class "pop". Only a mouse or a pen leans it; a finger presses it */
  var over = null, at = null, due = 0;
  function lean() {
    due = 0; if (!over || !at || I.calm()) return;
    var r = over.getBoundingClientRect(), x = (at.x - r.left) / r.width - .5, y = (at.y - r.top) / r.height - .5, k = parseFloat(over.getAttribute("data-lean")) || 1;
    var m = Math.min(9, Math.max(2, 1700 / Math.max(r.width, 1))) * k;
    over.style.setProperty("--lx", (Math.max(-.5, Math.min(.5, x)) * 2 * m).toFixed(2) + "deg"); over.style.setProperty("--ly", (-Math.max(-.5, Math.min(.5, y)) * 2 * m).toFixed(2) + "deg");
    over.style.setProperty("--gx", (x * 100 + 50).toFixed(1) + "%"); over.style.setProperty("--gy", (y * 100 + 50).toFixed(1) + "%");
  }
  function leave() { if (!over) return; over.classList.remove("up", "in"); over.style.removeProperty("--lx"); over.style.removeProperty("--ly"); over = null; }
  document.addEventListener("pointermove", function (e) {
    if (e.pointerType === "touch") return;
    var p = e.target && e.target.closest ? e.target.closest(".pop") : null;
    if (p !== over) { leave(); if (p && !p.disabled) { over = p; p.classList.add("up"); } }
    if (over) { at = { x: e.clientX, y: e.clientY }; if (!due) due = requestAnimationFrame(lean); }
  }, { passive: true });
  document.addEventListener("pointerdown", function (e) { var p = e.target && e.target.closest ? e.target.closest(".pop") : null; if (p && !p.disabled) p.classList.add("in"); }, true);
  ["pointerup", "pointercancel"].forEach(function (n) { document.addEventListener(n, function () { Array.prototype.forEach.call(document.querySelectorAll(".pop.in"), function (p) { p.classList.remove("in"); }); }, true); });
  document.addEventListener("pointerleave", leave); window.addEventListener("blur", leave);

  /* one clock */
  var running = [], raf = 0, was = 0;
  function beat(t) {
    var dt = Math.min(.05, was ? (t - was) / 1000 : .016); was = t; raf = 0;
    running = running.filter(function (f) { try { return f(dt, t / 1000) !== false; } catch (e) { console.error(e); return false; } });
    if (running.length) raf = requestAnimationFrame(beat); else was = 0;
  }
  I.each = function (f) { if (running.indexOf(f) < 0) running.push(f); if (!raf) raf = requestAnimationFrame(beat); return f; };
  I.stop = function (f) { running = running.filter(function (g) { return g !== f; }); };

  /* a weight on a spring: w.to = 3; w.step(dt) moves it; it says whether it still moves */
  I.weight = function (v, k, c, eps) {
    return {
      v: v, to: v, s: 0, k: k || 120, c: c || 18, eps: eps || .0005,
      step: function (dt) { var n = Math.max(1, Math.ceil(dt / .008)), q = dt / n; for (var i = 0; i < n; i++) { this.s += (this.k * (this.to - this.v) - this.c * this.s) * q; this.v += this.s * q; } if (Math.abs(this.to - this.v) < this.eps && Math.abs(this.s) < this.eps * 8) { this.v = this.to; this.s = 0; return false; } return true; },
      put: function (x) { this.v = this.to = x; this.s = 0; }
    };
  };
  I.ease = { out: function (t) { return 1 - Math.pow(1 - t, 3); }, both: function (t) { return t < .5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2; } };
  /* a part arrives: its pieces rise one after another */
  I.arrive = function (box, sel) {
    if (I.calm()) return;
    Array.prototype.forEach.call(box.querySelectorAll(sel), function (n, i) { n.style.setProperty("--i", String(Math.min(i, 14))); n.classList.remove("arrive"); void n.offsetWidth; n.classList.add("arrive"); n.addEventListener("animationend", function f() { n.classList.remove("arrive"); n.removeEventListener("animationend", f); }); });
  };
})();
