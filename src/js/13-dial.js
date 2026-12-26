/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The dial: a weighted ring that carries the countries' flags round the globe. Turned by hand, by the wheel or by the arrows, it falls
   into place at each country with one soft click; the flag at the top, under the pointer, is the one chosen, and the globe in the
   middle turns to it. Pressed in its centre, it connects. */
"use strict";
(function () {
  var T = I.tunnel, STEP = 24, SEEN = 7;
  I.controls.dial = {
    draw: function (box) {
      var all = I.order().all, N = all.length, p = I.weight(Math.max(0, all.indexOf(I.choice())), 150, 17, .002), grab = null, spin = 0, gone = false, last = Math.round(p.v), slots = [], mine = false, wheelT = 0, acc = 0;
      var ring = h("div.ring", { "aria-hidden": "true" }), orb = h("div.orb"), hub = h("button.hub", { type: "button", "aria-label": I.t("key.connect"), "data-quiet": "1" }, [orb]), i;
      var ticks = s("svg", { viewBox: "-200 -200 400 400", "aria-hidden": "true" });
      for (i = 0; i < 120; i++) { var a = i * 3 * Math.PI / 180, l = i % 8 === 0 ? 11 : i % 4 === 0 ? 7.5 : 4.5; ticks.appendChild(s("line", { x1: (Math.sin(a) * (134 + l)).toFixed(2), y1: (-Math.cos(a) * (134 + l)).toFixed(2), x2: (Math.sin(a) * 134).toFixed(2), y2: (-Math.cos(a) * 134).toFixed(2), "class": i % 8 === 0 ? "long" : "" })); }
      ticks.setAttribute("class", "ticks"); var plate = h("div.plate", null, [ticks]);
      for (i = -SEEN; i <= SEEN; i++) { var f = I.flag("FR", ".peg"); f.__c = ""; ring.appendChild(f); slots.push(f); }
      var dial = h("div.dial", { tabindex: "0", role: "slider", "aria-label": I.t("home.choose"), "aria-valuemin": "1", "aria-valuemax": String(N || 1), onkeydown: function (e) {
        if (e.target !== dial) return; var d = e.key === "ArrowRight" || e.key === "ArrowUp" ? 1 : e.key === "ArrowLeft" || e.key === "ArrowDown" ? -1 : 0;
        if (d) { e.preventDefault(); I.step(d); } else if (e.key === "Enter" || e.key === " ") { e.preventDefault(); I.sound.play("tap"); I.press(); }
      } }, [plate, ring, h("span.index", { "aria-hidden": "true" }), hub]);
      box.appendChild(h("div.dialseat", null, [dial]));
      function mod(n) { return ((n % N) + N) % N; }
      function lay() {
        if (!N) return; var c = Math.round(p.v), rad = dial.clientWidth / 2 * .835; plate.style.transform = "rotate(" + (-p.v * STEP).toFixed(2) + "deg)";
        slots.forEach(function (f, i) {
          var n = c + i - SEEN, a = (n - p.v) * STEP, code = all[mod(n)], near = Math.max(0, 1 - Math.abs(a) / STEP), fade = Math.max(0, Math.min(1, (165 - Math.abs(a)) / 30)), th = a * Math.PI / 180;
          if (f.__c !== code) { f.__c = code; I.reflag(f, code); }
          f.style.transform = "translate(" + (Math.sin(th) * rad).toFixed(2) + "px," + (-Math.cos(th) * rad).toFixed(2) + "px) rotate(" + (a * .22).toFixed(2) + "deg) scale(" + (.80 + .52 * near * near * (3 - 2 * near)).toFixed(3) + ")"; f.style.opacity = (N < 2 * SEEN && Math.abs(n - p.v) > N / 2 ? 0 : fade * (.62 + .38 * near)).toFixed(3); f.style.zIndex = String(10 - Math.abs(i - SEEN)); f.classList.toggle("at", Math.abs(a) < STEP / 2);
        });
        if (c !== last) { last = c; I.sound.play("tick", { k: .75, pan: 0 }); mine = true; I.choose(all[mod(c)], p.s > 0 ? "next" : "prev"); mine = false; dial.setAttribute("aria-valuenow", String(mod(c) + 1)); dial.setAttribute("aria-valuetext", I.country(all[mod(c)])); }
      }
      function go() { I.each(beat); }
      function beat(dt) {
        if (gone) return false; if (grab) { lay(); return true; }
        if (spin) { p.v += spin * dt; spin *= Math.exp(-2.3 * dt); if (Math.abs(spin) < 2.2) { p.s = spin; spin = 0; p.to = Math.round(p.v + p.s * .12); } lay(); return true; }
        var m = p.step(dt); lay(); return m;
      }
      function ang(e) { var r = dial.getBoundingClientRect(); return Math.atan2(e.clientX - r.left - r.width / 2, -(e.clientY - r.top - r.height / 2)) * 180 / Math.PI; }
      function inHub(e) { var r = hub.getBoundingClientRect(); return Math.hypot(e.clientX - r.left - r.width / 2, e.clientY - r.top - r.height / 2) < r.width / 2; }
      dial.addEventListener("pointerdown", function (e) { if (e.button && e.button > 0 || inHub(e)) return; try { dial.setPointerCapture(e.pointerId); } catch (z) { } spin = 0; grab = { id: e.pointerId, a: ang(e), t: performance.now(), v: 0, went: 0, x: e.clientX, y: e.clientY }; p.put(p.v); dial.classList.add("held"); go(); });
      dial.addEventListener("pointermove", function (e) { if (!grab || grab.id !== e.pointerId) return; var a = ang(e), d = a - grab.a; d = d > 180 ? d - 360 : d < -180 ? d + 360 : d; var n = performance.now(), dt = Math.max(1, n - grab.t) / 1000; grab.went += Math.abs(d); p.put(p.v - d / STEP); grab.v += (-d / STEP / dt - grab.v) * .35; grab.a = a; grab.t = n; p.s = grab.v; I.earth.wake(); });
      function up(e) {
        if (!grab || grab.id !== e.pointerId) return; var g = grab, late = performance.now() - g.t; grab = null; dial.classList.remove("held");
        if (g.went < 2.5) { var a = ang(e), n = Math.round(p.v + a / STEP); if (Math.abs(a) < 160) { p.to = n; p.s = 0; } }                       /* a flag pressed comes to the top */
        else if (Math.abs(g.v) > 3 && late < 90 && !I.calm()) spin = Math.max(-26, Math.min(26, g.v)); else p.to = Math.round(p.v);
        if (I.calm()) { p.put(p.to); lay(); } go();
      }
      dial.addEventListener("pointerup", up); dial.addEventListener("pointercancel", up);
      dial.addEventListener("wheel", function (e) { e.preventDefault(); acc += Math.abs(e.deltaY) > Math.abs(e.deltaX) ? e.deltaY : e.deltaX; var n = Date.now(); if (Math.abs(acc) > 36 && n - wheelT > 55) { wheelT = n; spin = 0; p.to = Math.round(p.to) + (acc > 0 ? 1 : -1); acc = 0; if (I.calm()) { p.put(p.to); lay(); } go(); } }, { passive: false });
      /* the centre: a key of its own, that sinks */
      hub.addEventListener("click", function () { if (T.state === "on" && I.choice() === T.country) { I.earth.glint(); } I.sound.play("tap"); I.press(); });
      I.earth.shift = 0; I.earth.mount(orb, { turn: false, fill: .488 }); I.earth.turnTo(I.choice()); requestAnimationFrame(function () { lay(); go(); });
      var fit = function () { if (!gone) lay(); }; window.addEventListener("resize", fit);
      return {
        gone: function () { gone = true; I.stop(beat); window.removeEventListener("resize", fit); },
        stand: function () {
          var now = I.order().all; if (now.join() !== all.join()) { all = now; N = all.length; p.put(Math.max(0, all.indexOf(I.choice()))); last = Math.round(p.v); lay(); }
          if (!mine && N) { var i = all.indexOf(I.choice()), c = Math.round(p.to), d = i - mod(c); if (d > N / 2) d -= N; if (d < -N / 2) d += N; if (d) { spin = 0; p.to = c + d; if (I.calm()) { p.put(p.to); last = p.to; lay(); } go(); } }
          hub.setAttribute("aria-label", I.t(T.state === "on" && I.choice() === T.country ? "key.off" : T.state === "opening" ? "key.stop" : T.state === "on" ? "key.move" : "key.connect"));
        }
      };
    }
  };
})();
