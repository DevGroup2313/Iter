/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The live globe, the same one in all three controls. It turns under the hand with weight and goes on turning a little when let go; it
   comes to a country on a soft spring and lights it. Whole while Iter is off; when the tunnel opens, the globe opens too, in golden
   light, on the green and hidden world inside, whose water runs and whose windows are lit; it closes when the tunnel does, or when a
   hand turns it. Left alone for half a minute the water slows and rests, and nothing moves (and nothing is drawn) until someone
   comes back. Under Calm it only changes; nothing moves. Where a device cannot draw it, a picture of it stands in its place. */
"use strict";
I.earth = (function () {
  var D = 4.7, F = 70 / 36, RIM = F / Math.sqrt(D * D - 1), RAD = Math.PI / 180, WAKE = 30;
  var cv = h("canvas.earth", { "aria-hidden": "true" }), pic = h("img.earth.flat", { alt: "", draggable: "false" }), box = null, G = null, sh = null, state = "", flat = false, seen = false, W = 0, sharp = 1, q = 1;
  var lon = I.weight(-52, 70, 13.5, .004), lat = I.weight(24, 70, 13.5, .004), sel = I.weight(0, 70, 17, .002), hot = I.weight(0, 170, 26, .004), lx = I.weight(0, 60, 14, .0002), ly = I.weight(0, 60, 14, .0002);
  var ROLL = -9 * RAD, trip = null, spin = null, grab = null, open = 0, tw = null, edge = 0, edgeTo = 0, clock = 4, rate = 0, awake = 0, selId = -1, selAt = [0, 0, 1, 0], hotId = -1, glint = 0, dirty = true, ticked = 0, idle = 0, late = 0, quick = 0, since = 0, cap = 1, born = 1e12, opts = {}, resting = 0, shown = "", lit = 0;
  var E = { ready: null, canvas: cv, shift: 0 };

  /* ---------- making it ---------- */
  function make() {
    var P = I.pic, k = ["coast", "east", "north", "lines", "balls-day", "balls-night", "world-day", "world-night", "aura", "depth", "life"];
    return Promise.all(k.map(function (n) { return I.load(P[n]); })).then(function (im) {
      sh = sh || I.shapes(); var o = {}; k.forEach(function (n, i) { o[n] = im[i]; });
      G = Globe.make(cv, { coast: o.coast, east: o.east, north: o.north, lines: o.lines, balls: { day: o["balls-day"], night: o["balls-night"] }, world: { day: o["world-day"], night: o["world-night"], aura: o.aura, depth: o.depth, fx: o.life }, ids: sh.ids, idw: sh.w, idh: sh.h, served: lut() });
      if (!G) throw new Error("no WebGL 2"); flat = seen = false;
    }).catch(function (e) { fall(e && e.message); try { sh = sh || I.shapes(); } catch (x) { } }).then(function () { born = performance.now(); if (box) E.mount(box, opts); });
  }
  E.ready = new Promise(function (ok) { setTimeout(function () { make().then(function () { pick(); go(); ok(!flat); }); }, 0); });
  /* the picture takes its place: this device cannot draw it, or draws nothing, or has taken its drawing away; if it gives it back (a
     tablet does, when the app comes to the front again), the live one returns */
  function fall(why) { console.warn("Iter: the globe is shown as a picture (" + why + ")"); G = null; flat = true; if (box) E.mount(box, opts); }
  cv.addEventListener("webglcontextlost", function (e) { e.preventDefault(); fall("the drawing was taken away"); });
  cv.addEventListener("webglcontextrestored", function () { make().then(go); });
  function lut() { var a = new Uint8Array(256), s = I.served(); sh.codes.forEach(function (c, i) { a[i] = s.indexOf(c) >= 0 ? 255 : 0; }); return a; }
  I.on("served", again); I.on("files", again); I.on("set:company", again);
  function again() { if (G) { G.serve(lut()); go(); } }

  /* the control it stands in: {turn: a hand may turn it, pad: how much of the box is left free round it} */
  E.mount = function (b, o) {
    box = b; opts = o || {}; var el = flat ? pic : cv, old = flat ? cv : pic;
    if (old.parentNode) old.parentNode.removeChild(old);
    if (el.parentNode !== b) b.appendChild(el);
    size(); go();
  };
  function size() { if (!box) return; var s = Math.round(box.clientWidth); if (!s) return; W = s; dirty = true; }
  window.addEventListener("resize", function () { size(); go(); });
  I.on("look", function () { dirty = true; go(); });

  /* ---------- turning ---------- */
  function near(a, b) { var d = (b - a) % 360; return a + (d > 180 ? d - 360 : d < -180 ? d + 360 : d); }
  E.turnTo = function (c, now) {
    var a = I.at(c); if (!a) return;
    spin = null; var to = near(lon.v, a[0] + E.shift), la = Math.max(-62, Math.min(66, a[1] * .86));
    if (now || I.calm()) { lon.put(a[0] + E.shift); lat.put(la); trip = null; dirty = true; go(); return; }
    var far = Math.hypot((to - lon.v) * Math.cos(la * RAD), la - lat.v);
    trip = { t: 0, d: .42 + 1.05 * Math.sqrt(Math.min(1, far / 170)), x0: lon.v, x1: to, y0: lat.v, y1: la };
    go();
  };
  /* for the switch, whose globe rolls: the place it stands at, put there at once */
  E.put = function (x, y) { spin = trip = null; lon.put(x); if (y !== undefined) lat.put(y); dirty = true; go(); };
  E.where = function () { return { lon: lon.v, lat: lat.v }; };
  E.moving = function () { return !!(grab || spin || trip) || Math.abs(lon.to - lon.v) > .2; };

  function pick(how) {
    var c = I.choice(), was = selId; if (sh) selId = sh.codes.indexOf(c); selAt = I.vec(c);
    if (was !== selId) { sel.v = 0; sel.s = 0; } sel.to = c ? 1 : 0; if (I.calm()) sel.put(sel.to);
    E.turnTo(c, how === "now");
  }
  I.on("choice", function (how) { if (T().state === "on" && I.choice() !== T().country) shut(.55); else if (T().state === "on") resting = .9; if (open > .02 && T().state !== "on") shut(.5); pick(how); wake(); go(); });
  function T() { return I.tunnel; }

  /* ---------- opening and closing ---------- */
  function openTo(v, d, edgy) { if (I.calm()) { open = v; edge = 0; tw = null; dirty = true; go(); return; } tw = { a: open, b: v, t: 0, d: d }; edgeTo = edgy ? 1 : 0; go(); }
  function shut(d) { if (open > 0 || tw) openTo(0, d || .9, true); }
  E.open = function () { if (T().state !== "on") return; openTo(1, 2.6 * (1 - open) + .2, true); wake(); };
  I.on("tunnel", function (was) {
    var s = T().state; state = s; wake();
    if (s === "opening") { if (open > .1) shut(.6); if (I.choice() === T().country) pick(); lit = 1; }
    if (s === "on") { lit = 0; if (I.choice() === T().country) { pick(); E.open(); if (was !== "on") I.sound.play("open"); } }
    if (s === "closing" || s === "off") { lit = 0; if (open > 0 && (!tw || tw.b > 0)) { shut(.95); I.sound.play("shut"); } }
    if (s === "lost") { lit = 0; openTo(.16, .8, false); I.sound.play("no"); }
    go();
  });
  function wake() { awake = WAKE; if (!I.calm()) go(); }
  E.wake = wake;
  /* pressed while it stands open: a ring of golden light goes round the break */
  E.glint = function () { if (open > .98 && !I.calm()) { glint = 1; I.sound.play("lamp"); wake(); } };

  /* ---------- one beat ---------- */
  function go() { if (box) I.each(beat); }
  function beat(dt) {
    var m = false, calm = I.calm(), v;
    if (grab) m = true;
    else if (spin) {
      lon.v += spin.x * dt; lat.v += spin.y * dt; v = Math.exp(-1.9 * dt); spin.x *= v; spin.y *= v; if (Math.abs(lat.v) > 74) { lat.v += (Math.sign(lat.v) * 74 - lat.v) * Math.min(1, dt * 9); spin.y *= .8; }
      lon.to = lon.v; lat.to = lat.v; lon.s = lat.s = 0; tick(); if (Math.hypot(spin.x, spin.y) < 1.4) { spin = null; resting = 1.5; } m = dirty = true;
    } else {
      if (trip) { trip.t += dt / trip.d; var e = I.ease.both(Math.min(1, trip.t)); lon.to = trip.x0 + (trip.x1 - trip.x0) * e; lat.to = trip.y0 + (trip.y1 - trip.y0) * e; if (trip.t >= 1) trip = null; m = true; }
      if (lon.step(dt)) m = dirty = true; if (lat.step(dt)) m = dirty = true;
      if (resting > 0) { resting -= dt; m = true; if (resting <= 0) settle(); }
    }
    if (sel.step(dt)) m = dirty = true; if (hot.step(dt)) m = dirty = true; else if (!hot.to) hotId = -1;
    if (lx.step(dt)) m = dirty = true; if (ly.step(dt)) m = dirty = true;
    if (tw) { tw.t += dt / tw.d; var k = Math.min(1, tw.t); open = tw.a + (tw.b - tw.a) * (tw.b > tw.a ? 1 - Math.pow(1 - k, 2.2) * (1 - k * .25) : k * k * (3 - 2 * k)); if (k >= 1) { open = tw.b; tw = null; edgeTo = 0; } m = dirty = true; }
    if (edge !== edgeTo) { v = dt / (edgeTo ? .16 : .8); edge = edgeTo > edge ? Math.min(edgeTo, edge + v) : Math.max(edgeTo, edge - v); m = dirty = true; }
    if (glint > 0) { glint = Math.max(0, glint - dt / 1.5); m = dirty = true; }
    if (state === "opening" && !calm && open < .1) { lit += dt; m = dirty = true; } 
    /* the water runs while someone is near, then slows to rest */
    awake = Math.max(0, awake - dt); var want = open > .3 && awake > 0 && !calm ? 1 : 0; rate += (want - rate) * Math.min(1, dt * (want ? 2.5 : 1.1)); if (rate < .01 && !want) rate = 0;
    if (rate > 0) { clock += dt * rate; m = dirty = true; } else if (awake > 0 && open > .3 && !calm) m = true;
    if (dirty) draw(m, dt); if (!m && sharp !== 1) { sharp = 1; dirty = true; draw(false, 0); }
    return m;
  }
  /* back to the connected country, and open again, once a hand has let it be */
  function settle() { if (T().state === "on" && I.choice() === T().country) { if (opts.turn !== false) E.turnTo(T().country); if (open < 1) setTimeout(function () { if (!grab && !spin && T().state === "on" && I.choice() === T().country) E.open(); }, I.calm() ? 0 : 700); } }
  function turned() { var m = Globe.look(lon.v, lat.v), c = Math.cos(ROLL), s = Math.sin(ROLL), o = m.slice(), i; for (i = 0; i < 3; i++) { o[i] = c * m[i] + s * m[3 + i]; o[3 + i] = -s * m[i] + c * m[3 + i]; } return o; }
  function leant(m, a, b) { /* the eye moves a little: a turn about the upright and the level axes */
    var ca = Math.cos(a), sa = Math.sin(a), cb = Math.cos(b), sb = Math.sin(b), o = [], i;
    for (i = 0; i < 3; i++) { var x = m[i], y = m[3 + i], z = m[6 + i], x1 = ca * x - sa * z, z1 = sa * x + ca * z; o[i] = x1; o[3 + i] = cb * y - sb * z1; o[6 + i] = sb * y + cb * z1; }
    return o;
  }
  /* how sharp it may be while it moves. One late picture means nothing (the page may have been busy); several in a row do, and then it is
     drawn softer. As soon as the pictures come in good time again it is made sharper, step by step; a step that proves too much is
     taken back, and tried again later. */
  function pace(dt) {
    since += dt; if (dt > .25 || !since || born + 1200 > performance.now()) return;
    if (dt > .034) { late += 1; quick = 0; if (late > 5) { late = 0; if (since < 2.5 && q > .42) cap = q * .86; q = Math.max(.42, q * .8); since = 0; } }
    else { late = Math.max(0, late - .34); quick = dt < .022 ? quick + 1 : 0; if (quick > 24 && q < cap) { q = Math.min(cap, q * 1.2); quick = 0; since = 0; } if (since > 20 && cap < 1) { cap = 1; since = 0; } }
  }
  function draw(moving, dt) {
    dirty = false; var night = I.look() === "night";
    if (flat || !G) { var p = (open > .5 ? "open-" : "whole-") + (night ? "night" : "day"); if (flat && shown !== p) { shown = p; pic.src = I.pic[p]; } return; }
    /* a slow device draws a softer picture while it moves, and the sharp one when it stands */
    if (moving && dt > 0) { pace(dt); sharp = q; } else sharp = 1;
    var px = Math.min(1500, Math.round(W * Math.min(2, window.devicePixelRatio || 1) * sharp)); if (cv.width !== px) { cv.width = cv.height = px; }
    var small = state === "opening" && open < .1 && !tw ? .055 + .02 * Math.sin(lit * 3.1) : 0, o = Math.max(open, small), k = Math.max(0, open * 2 - 1);
    G.draw({ night: night, w: px * (opts.fill || .478) / .42342, rot: leant(turned(), lx.v * 1.0, ly.v * 1.0), sel: selId, selK: sel.v * (1 - .75 * Math.min(1, open * 1.6)) * (state === "opening" ? .80 + .20 * Math.sin(lit * 3.1) : 1), selAt: selAt, hot: hotId, hotK: hot.v, served: I.company() ? 1 : 0,
      open: o, edge: Math.max(edge, small ? Math.min(1, lit * 2) : 0, glint * .0), life: open > .3 ? 1 : 0, leanX: lx.v * k, leanY: ly.v * k, motes: k * (night ? 1 : .9) * (state === "lost" ? 0 : 1) + glint * .6, time: clock });
    if (!seen && px > 40) { seen = true; if (!G.there()) fall("nothing was drawn"); }   /* there are devices that take every order and draw nothing */
  }
  /* soft ticks as the meridians go by under a hand */
  function tick() { var n = Math.floor(lon.v / 11); if (n !== ticked) { ticked = n; var v = grab ? grab.v : spin ? Math.hypot(spin.x, spin.y) : 0; I.sound.play("tick", { k: Math.min(1, v / 260), pan: 0 }); } }

  /* ---------- the hand ---------- */
  function place(e) { var r = cv.getBoundingClientRect(); return { x: e.clientX - r.left - r.width / 2, y: r.top + r.height / 2 - e.clientY, w: r.width * (opts.fill || .478) / .42342, r: r.width * (opts.fill || .478) }; }
  /* the country under a point of the picture: itself, or the nearest one that can be chosen within a finger's breadth */
  function at(p, reach) {
    if (!sh || flat) return "";
    var m = turned(), s = sh.codes;
    function id(x, y) { x /= p.w; y /= p.w; var r = Math.hypot(x, y); if (r > RIM * .985) return 0; var l = Math.sqrt(x * x + y * y + F * F), b = D * F / l, d = b - Math.sqrt(Math.max(0, b * b - (D * D - 1))), n = [x / l * d, y / l * d, -F / l * d + D], v = [0, 1, 2].map(function (i) { return m[i] * n[0] + m[3 + i] * n[1] + m[6 + i] * n[2]; });
      var X = Math.floor((Math.atan2(v[1], v[0]) / (2 * Math.PI) + .5) * sh.w), Y = Math.floor((.5 - Math.asin(Math.max(-1, Math.min(1, v[2]))) / Math.PI) * sh.h); return sh.ids[Math.max(0, Math.min(sh.h - 1, Y)) * sh.w + (X % sh.w + sh.w) % sh.w]; }
    var here = id(p.x, p.y), S = I.served(); if (here && S.indexOf(s[here]) >= 0) return s[here];
    for (var d = 3; d <= reach; d += 3) for (var a = 0; a < 12; a++) { var n = id(p.x + d * Math.cos(a * Math.PI / 6), p.y + d * Math.sin(a * Math.PI / 6)); if (n && S.indexOf(s[n]) >= 0) return s[n]; }
    return here ? s[here] : "";
  }
  E.at = function (e, reach) { return at(place(e), reach); };
  cv.addEventListener("pointerdown", function (e) {
    if (opts.turn === false || (e.button && e.button > 0)) return; wake(); var p = place(e); if (Math.hypot(p.x, p.y) > p.r) return;
    try { cv.setPointerCapture(e.pointerId); } catch (x) { }
    grab = { id: e.pointerId, x: e.clientX, y: e.clientY, x0: e.clientX, y0: e.clientY, t: performance.now(), t0: performance.now(), vx: 0, vy: 0, v: 0, r: p.r, went: false }; spin = trip = null; lon.put(lon.v); lat.put(lat.v); resting = 0; go();
  });
  cv.addEventListener("pointermove", function (e) {
    var p = place(e); wake();
    if (grab && grab.id === e.pointerId) {
      if (!grab.went && Math.hypot(e.clientX - grab.x0, e.clientY - grab.y0) < (e.pointerType === "mouse" ? 4 : 8)) return;
      if (!grab.went) { grab.went = true; grab.x = e.clientX; grab.y = e.clientY; cv.classList.add("held"); hover("", e); lx.to = ly.to = 0; if (open > 0) shut(.42); }
      var n = performance.now(), dt = Math.max(1, n - grab.t) / 1000, k = 57.3 / grab.r, dx = -(e.clientX - grab.x) * k / Math.max(.45, Math.cos(lat.v * RAD)), dy = (e.clientY - grab.y) * k;
      if (I.look && Math.abs(lat.v + dy) > 74) dy *= .25;
      lon.put(lon.v + dx); lat.put(Math.max(-84, Math.min(84, lat.v + dy))); var a = Math.min(1, dt / .06); grab.vx += (dx / dt - grab.vx) * a; grab.vy += (dy / dt - grab.vy) * a; grab.v = Math.hypot(grab.vx, grab.vy); grab.x = e.clientX; grab.y = e.clientY; grab.t = n; tick(); dirty = true; go(); return;
    }
    if (e.pointerType === "touch") return;
    var inside = Math.hypot(p.x, p.y) < p.r; if (!I.calm()) { lx.to = inside ? p.x / p.r * .040 : 0; ly.to = inside ? p.y / p.r * .040 : 0; go(); }
    hover(inside && open < .1 && opts.turn !== false ? at(p, 12) : "", e); cv.style.cursor = opts.turn === false ? "pointer" : inside ? (hotId > 0 && I.served().indexOf(sh.codes[hotId]) >= 0 ? "pointer" : "grab") : "default";
  });
  function let_go(e) {
    if (!grab || grab.id !== e.pointerId) return; var g = grab; grab = null; cv.classList.remove("held");
    if (!g.went) { var p = place(e), c = open < .1 ? at(p, e.pointerType === "mouse" ? 14 : 24) : ""; if (e.type === "pointerup") { if (open >= .1) E.glint(); else if (c) opts.pick && opts.pick(c, e); } go(); return; }
    if (performance.now() - g.t < 90 && !I.calm()) spin = { x: Math.max(-420, Math.min(420, g.vx)), y: Math.max(-240, Math.min(240, g.vy)) }; else resting = 1.5;
    go();
  }
  cv.addEventListener("pointerup", let_go); cv.addEventListener("pointercancel", let_go);
  cv.addEventListener("pointerleave", function (e) { if (grab) return; lx.to = ly.to = 0; hover("", e); go(); });
  var over = "";
  function hover(c, e) {
    if (c !== over) { over = c; if (c && sh) { hotId = sh.codes.indexOf(c); hot.to = 1; } else hot.to = 0; if (I.calm()) hot.put(hot.to); dirty = true; if (c && I.served().indexOf(c) >= 0) I.sound.play("lift"); go(); }
    if (opts.over) opts.over(c, e);
  }
  ["keydown", "pointerdown", "touchstart"].forEach(function (n) { document.addEventListener(n, wake, { passive: true, capture: true }); });
  document.addEventListener("pointermove", function () { if (awake < WAKE - 1) wake(); }, { passive: true });
  /* for the tests: how it stands */
  E.told = function () { return { state: state, open: open, lon: lon.v, lat: lat.v, moving: E.moving(), flat: flat, sel: selId, awake: awake, rate: rate, size: cv.width, q: q }; };
  return E;
})();
