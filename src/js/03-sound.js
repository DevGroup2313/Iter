/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The sounds, made as the family makes its own: drawn live from tones and grains of noise (no recordings, nothing fetched), low,
   soft and short, in a small warm room, so that nothing is ever sharp. A key answers with a felt tap; the globe, turned by hand, ticks
   like the old ones on their brass pins; opening, stone gives way softly, water is heard and two low bells rise; closing, the stone
   settles. They play only after a press, never in Calm, and can be softened or turned off in Settings. */
"use strict";
(function () {
  var S = I.sound = {}, c = null, out = null, room = null, pressed = false, last = {}, GAP = 45;
  S.on = function () { return I.get("sound", "1") === "1" && I.get("calm", "0") !== "1"; };
  S.level = function () { var v = parseFloat(I.get("vol", "0.6")); return isNaN(v) ? .6 : Math.max(0, Math.min(1, v)); };
  function noise(len, fall) {
    var n = Math.max(2, Math.floor(c.sampleRate * len)), b = c.createBuffer(1, n, c.sampleRate), d = b.getChannelData(0), l = 0;
    for (var i = 0; i < n; i++) { l = l * .62 + (Math.random() * 2 - 1) * .38; d[i] = l * Math.pow(1 - i / n, fall || 0); }
    return b;
  }
  function live() {
    if (!S.on() || !pressed) return null;
    try {
      if (!c) {
        var A = window.AudioContext || window.webkitAudioContext; if (!A) return null;
        c = new A();
        var comp = c.createDynamicsCompressor(); comp.threshold.value = -20; comp.ratio.value = 3;
        var soft = c.createBiquadFilter(); soft.type = "lowpass"; soft.frequency.value = 2600; soft.Q.value = .4;      /* nothing sharp ever leaves */
        out = c.createGain(); out.connect(soft); soft.connect(comp); comp.connect(c.destination);
        var len = Math.floor(c.sampleRate * 1.5), b = c.createBuffer(2, len, c.sampleRate);
        for (var k = 0; k < 2; k++) { var d = b.getChannelData(k); for (var i = 0; i < len; i++) d[i] = (Math.random() * 2 - 1) * Math.pow(1 - i / len, 3); }
        var cv = c.createConvolver(); cv.buffer = b; var t = c.createBiquadFilter(); t.type = "lowpass"; t.frequency.value = 1900;
        room = c.createGain(); room.gain.value = .26; room.connect(cv); cv.connect(t); t.connect(comp);
      }
      if (c.state === "suspended") c.resume();
      out.gain.setValueAtTime(S.level(), c.currentTime); room.gain.setValueAtTime(.26 * S.level(), c.currentTime);
      return c;
    } catch (e) { return null; }
  }
  function bus(pan) {
    var g = c.createGain(), p = c.createStereoPanner ? c.createStereoPanner() : null;
    if (p) { p.pan.value = Math.max(-1, Math.min(1, pan || 0)); g.connect(p); p.connect(out); p.connect(room); } else { g.connect(out); g.connect(room); }
    return g;
  }
  function tone(t, f, a, d, peak, drift, pan) {
    var o = c.createOscillator(), g = c.createGain(); o.type = "sine"; o.frequency.setValueAtTime(f, t); if (drift) o.frequency.exponentialRampToValueAtTime(f * drift, t + a + d);
    g.gain.setValueAtTime(.0001, t); g.gain.exponentialRampToValueAtTime(Math.max(.0002, peak), t + a); g.gain.exponentialRampToValueAtTime(.0001, t + a + d);
    o.connect(g); g.connect(bus(pan)); o.start(t); o.stop(t + a + d + .05);
  }
  function hush(t, a, hold, d, peak, f, q, pan, to) {
    var len = a + hold + d, s = c.createBufferSource(); s.buffer = noise(len + .05);
    var b = c.createBiquadFilter(); b.type = "bandpass"; b.frequency.setValueAtTime(f, t); if (to) b.frequency.exponentialRampToValueAtTime(to, t + len); b.Q.value = q;
    var g = c.createGain(); g.gain.setValueAtTime(.0001, t); g.gain.exponentialRampToValueAtTime(Math.max(.0002, peak), t + a); g.gain.setValueAtTime(Math.max(.0002, peak), t + a + hold); g.gain.exponentialRampToValueAtTime(.0001, t + len);
    s.connect(b); b.connect(g); g.connect(bus(pan)); s.start(t); s.stop(t + len + .05);
  }
  function felt(t, f, peak, d, pan) { hush(t, .002, 0, d, peak, f, .8, pan); tone(t, f * .32, .003, d * 1.7, peak * .55, .86, pan); }
  function bell(t, f, peak, len, pan) { tone(t, f, .012, len, peak, 0, pan); tone(t, f * 2.01, .01, len * .5, peak * .16, 0, pan); tone(t, f * 2.76, .008, len * .3, peak * .07, 0, pan); }
  var V = {
    tap: function (t) { felt(t, 430 + Math.random() * 50, .20, .055, Math.random() * .2 - .1); },
    lift: function (t, x) { felt(t, 620, .035, .03, x && x.pan); },
    tick: function (t, x) { var k = Math.min(1, x && x.k || .5); felt(t, 340 + 90 * k, .045 + .055 * k, .035, x && x.pan); },
    seat: function (t) { felt(t, 300, .16, .07, 0); tone(t + .012, 98, .006, .16, .07, .92, 0); },
    page: function (t) { hush(t, .03, .02, .12, .055, 900, .7, .1, 500); tone(t + .05, 92, .012, .26, .06, .9, 0); },
    lamp: function (t) { felt(t, 520, .12, .04, .15); tone(t + .03, 220, .03, .5, .045, 0, .1); tone(t + .07, 330, .03, .5, .025, 0, -.1); },
    away: function (t) { hush(t, .16, .10, .45, .040, 260, .9, -.2, 520); tone(t, 110, .10, .55, .035, 1.12, 0); },
    /* the globe opens: a low give in the stone, small stones, the hush of falling water, then two low bells */
    open: function (t) {
      tone(t, 62, .02, .55, .16, .78, 0); hush(t, .012, .03, .30, .10, 210, .8, 0, 120);
      for (var i = 0; i < 9; i++) felt(t + .06 + Math.random() * .55, 260 + Math.random() * 260, .035 + Math.random() * .03, .04, Math.random() * 1.2 - .6);
      hush(t + .35, .7, .7, 1.5, .034, 620, .5, .15, 760);
      bell(t + .62, 293.66, .070, 1.5, -.25); bell(t + .80, 440, .055, 1.6, .25); bell(t + 1.02, 587.33, .028, 1.5, .05);
    },
    shut: function (t) { hush(t, .05, .05, .32, .06, 420, .7, 0, 180); tone(t + .20, 74, .02, .42, .15, .84, 0); felt(t + .24, 240, .11, .07, 0); bell(t + .26, 220, .022, .8, 0); },
    no: function (t) { felt(t, 250, .14, .07, 0); felt(t + .12, 210, .12, .08, 0); }
  };
  S.play = function (n, x) {
    var now = Date.now(); if (now - (last[n] || 0) < (n === "tick" ? 28 : GAP)) return false;
    var k = live(); if (!k || !V[n]) return false;
    try { V[n](k.currentTime + .012, x); last[n] = now; return true; } catch (e) { return false; }
  };
  /* a key answers when it is pressed */
  document.addEventListener("pointerdown", function (e) {
    pressed = true; var k = e.target && e.target.closest && e.target.closest("button, [role=option], a, summary");
    if (!k || k.disabled || k.closest("[data-quiet]")) return; S.play("tap");
  }, true);
  document.addEventListener("keydown", function (e) { pressed = true; if ((e.key === "Enter" || e.key === " ") && !e.repeat && e.target && e.target.matches && e.target.matches("button, [role=option]")) S.play("tap"); }, true);
})();
