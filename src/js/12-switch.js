/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The switch: the globe itself, lying in a long groove. Pushed (or pressed), it rolls to the other end with weight, really turning as
   it goes, rocks once against the end and settles; at "on" the chosen country has come to the front, and the globe opens. */
"use strict";
(function () {
  var T = I.tunnel;
  I.controls["switch"] = {
    draw: function (box) {
      var x = I.weight(0, 90, 13.5, .02), L = 1, R = 60, grab = null, to = 0, gone = false, tick = 0, knock = 0;
      var orb = h("div.orb"), ball = h("div.ball", null, [orb]), off = h("span.end.a", null, I.t("off")), on = h("span.end.b", null, I.t("on"));
      var sw = h("div.sw", { role: "switch", tabindex: "0", "aria-label": I.t("ctl.switch.say"), "data-quiet": "1", onkeydown: function (e) {
        if (e.key === "Enter" || e.key === " ") { e.preventDefault(); if (!e.repeat) push(to ? 0 : 1); }
        else if (e.key === "ArrowRight" || e.key === "ArrowUp") { e.preventDefault(); push(1); } else if (e.key === "ArrowLeft" || e.key === "ArrowDown") { e.preventDefault(); push(0); }
      } }, [h("span.dawn", { "aria-hidden": "true" }), off, on, ball]);
      box.appendChild(h("div.swseat", null, [sw]));
      function measure() { var r = sw.clientWidth, b = ball.offsetWidth; R = b / 2 * .956; L = Math.max(1, r - b - 2 * parseFloat(getComputedStyle(ball).left || 0)); }
      function isOn() { return T.state === "on" || T.state === "opening" || T.state === "lost"; }
      function lay() {
        var v = x.v; ball.style.transform = "translate3d(" + v.toFixed(2) + "px,0,0)"; sw.style.setProperty("--k", (Math.max(0, Math.min(1, v / L))).toFixed(3));
        var c = I.at(I.choice()); I.earth.shift = (L - v) / R * 57.2958; if (c && rolling) I.earth.put(c[0] + I.earth.shift, Math.max(-62, Math.min(66, c[1] * .86)));
        var n = Math.floor(v / (R * .42)); if (n !== tick) { tick = n; I.sound.play("tick", { k: Math.min(1, Math.abs(x.s) / 900), pan: v / L * .8 - .4 }); }
      }
      var rolling = false;
      function go() { I.each(beat); }
      function beat(dt) {
        if (gone) return false; if (grab) { lay(); return true; }
        rolling = true; var m = x.step(dt), e = to ? L : 0;
        /* it meets the end of its groove, and rocks back once */
        if (to ? x.v > L : x.v < 0) { x.v = e; if (Math.abs(x.s) > 60) { if (Date.now() - knock > 200) { knock = Date.now(); I.sound.play("seat"); } x.s *= -.26; } else x.s = 0; m = m || Math.abs(x.s) > 1; }
        lay(); if (!m) { rolling = false; x.put(e); lay(); } return m;
      }
      function push(v, how) {
        if (v && !I.setUp()) { x.to = L * .24; go(); setTimeout(function () { x.to = 0; go(); I.tell("open", "settings"); }, 190); return; }
        if (T.state === "closing") return; to = v ? 1 : 0; x.to = to ? L : 0; if (I.calm()) { x.put(x.to); rolling = true; lay(); rolling = false; } else go(); sw.setAttribute("aria-checked", String(!!to));
        if (!!v !== isOn()) { if (v) I.ask("connect", { country: I.choice(), company: I.company() }); else I.ask("off"); }
      }
      sw.addEventListener("pointerdown", function (e) { if (e.button && e.button > 0) return; try { sw.setPointerCapture(e.pointerId); } catch (z) { } grab = { id: e.pointerId, x0: e.clientX, v0: x.v, x: e.clientX, t: performance.now(), s: 0, went: false }; I.earth.wake(); });
      sw.addEventListener("pointermove", function (e) {
        if (!grab || grab.id !== e.pointerId) return; if (!grab.went && Math.abs(e.clientX - grab.x0) < 5) return; if (!grab.went) { grab.went = true; ball.classList.add("held"); }
        var n = performance.now(), dt = Math.max(1, n - grab.t) / 1000, s = (e.clientX - grab.x) / dt; grab.s += (s - grab.s) * .4; grab.x = e.clientX; grab.t = n;
        x.put(Math.max(0, Math.min(L, grab.v0 + e.clientX - grab.x0))); x.s = grab.s; rolling = true; go();
      });
      function up(e) {
        if (!grab || grab.id !== e.pointerId) return; var g = grab; grab = null; ball.classList.remove("held");
        if (!g.went) { if (e.type === "pointerup") { I.sound.play("tap"); push(to ? 0 : 1); } return; }
        x.s = g.s; push(g.s > 260 ? 1 : g.s < -260 ? 0 : x.v > L / 2 ? 1 : 0);
      }
      sw.addEventListener("pointerup", up); sw.addEventListener("pointercancel", up);
      measure(); to = isOn() ? 1 : 0; x.put(to ? L : 0); I.earth.shift = (L - x.v) / R * 57.2958; I.earth.mount(orb, { turn: false, fill: .478 }); lay(); I.earth.turnTo(I.choice(), true);
      var fit = function () { if (gone) return; measure(); x.put(to ? L : 0); rolling = true; lay(); rolling = false; }; window.addEventListener("resize", fit); requestAnimationFrame(fit);
      return {
        gone: function () { gone = true; I.stop(beat); window.removeEventListener("resize", fit); I.earth.shift = 0; },
        stand: function () { var v = isOn() ? 1 : 0; sw.setAttribute("aria-checked", String(!!v)); if (v !== to && !grab) { to = v; x.to = to ? L : 0; if (I.calm()) { x.put(x.to); rolling = true; lay(); rolling = false; } else go(); } }
      };
    }
  };
})();
