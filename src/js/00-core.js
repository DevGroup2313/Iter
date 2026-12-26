/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The core: drawing the screen safely (every word goes in as text, never as markup), what is kept on this device, and the parts'
   way of telling each other what has changed. */
"use strict";
var I = window.Iter = window.Iter || {};
I.BUILD = { number: "/*@@BUILD@@*/", date: "/*@@DATE@@*/" };

/* h("button.key#go", {type: "button", onclick: fn}, ["words", node]): no markup is ever read from a string */
function h(tag, attrs, kids) {
  var m = /^([a-z0-9]+)((?:[.#][A-Za-z0-9_-]+)*)$/.exec(tag);
  if (!m) throw new Error("bad tag " + tag);
  var n = document.createElement(m[1]);
  (m[2].match(/[.#][A-Za-z0-9_-]+/g) || []).forEach(function (p) { if (p[0] === ".") n.classList.add(p.slice(1)); else n.id = p.slice(1); });
  if (attrs) Object.keys(attrs).forEach(function (k) {
    var v = attrs[k];
    if (v === null || v === undefined || v === false) return;
    if (k.slice(0, 2) === "on" && typeof v === "function") n.addEventListener(k.slice(2), v);
    else if (k === "class") String(v).split(/\s+/).filter(Boolean).forEach(function (c) { n.classList.add(c); });
    else if (k === "value") n.value = v;
    else if (k === "checked") n.checked = !!v;
    else n.setAttribute(k, v === true ? "" : String(v));
  });
  add(n, kids);
  return n;
}
function add(n, kids) {
  if (kids === null || kids === undefined || kids === false) return n;
  if (Array.isArray(kids)) { kids.forEach(function (c) { add(n, c); }); return n; }
  n.appendChild(kids instanceof Node ? kids : document.createTextNode(String(kids)));
  return n;
}
function clear(n) { while (n && n.firstChild) n.removeChild(n.firstChild); return n; }
var SVG = "http://www.w3.org/2000/svg";
function s(tag, attrs, kids) {
  var n = document.createElementNS(SVG, tag);
  Object.keys(attrs || {}).forEach(function (k) { n.setAttribute(k, String(attrs[k])); });
  (kids || []).forEach(function (c) { n.appendChild(c); });
  return n;
}
/* the signs, drawn from paths that live in this page */
var SIGNS = {
  prev: "M14.5 5.5 8 12l6.5 6.5", next: "M9.5 5.5 16 12l-6.5 6.5", down: "M6 9.5l6 6 6-6", back: "M10 6 4 12l6 6M4 12h16",
  search: "M10.5 4a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13zM15.5 15.5 20 20",
  gear: "M12 8.6a3.4 3.4 0 1 0 0 6.8 3.4 3.4 0 0 0 0-6.8zM12 2.6l1 2.7a7 7 0 0 1 2.3 1l2.7-1 1.9 3.3-2.2 1.8a7 7 0 0 1 0 2.6l2.2 1.8-1.9 3.3-2.7-1a7 7 0 0 1-2.3 1l-1 2.7-1-2.7a7 7 0 0 1-2.3-1l-2.7 1-1.9-3.3 2.2-1.8a7 7 0 0 1 0-2.6L4.1 8.6 6 5.3l2.7 1a7 7 0 0 1 2.3-1z",
  sun: "M12 7.5a4.5 4.5 0 1 0 0 9 4.5 4.5 0 0 0 0-9zM12 2v2.5M12 19.5V22M2 12h2.5M19.5 12H22M4.9 4.9l1.8 1.8M17.3 17.3l1.8 1.8M4.9 19.1l1.8-1.8M17.3 6.7l1.8-1.8",
  moon: "M20 14.5A8 8 0 0 1 9.5 4 8 8 0 1 0 20 14.5z", auto: "M12 3a9 9 0 1 0 0 18zM12 3a9 9 0 0 1 0 18",
  book: "M12 6.2C10.2 4.9 7.6 4.4 4 4.5v13.6c3.6-.1 6.2.4 8 1.7 1.8-1.3 4.4-1.8 8-1.7V4.5c-3.6-.1-6.2.4-8 1.7zM12 6.2v13.6",
  power: "M12 3.5v8M7 6.3a7.5 7.5 0 1 0 10 0", stop: "M7.5 7.5h9v9h-9z", check: "M5 12.5 10 17l9-10", close: "M6 6l12 12M18 6 6 18",
  sound: "M4 9.5v5h3.5L12 18.5v-13L7.5 9.5zM15.5 9a4 4 0 0 1 0 6M18 6.5a8 8 0 0 1 0 11", mute: "M4 9.5v5h3.5L12 18.5v-13L7.5 9.5zM16 9.5l5 5M21 9.5l-5 5",
  file: "M6 3h8l4 4v14H6zM14 3v4h4M9 13h6M9 16.5h4", lock: "M6 10.5h12V20H6zM8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5M12 14v2.5",
  home: "M4 11.5 12 5l8 6.5M6 10v9.5h12V10", wifi: "M3.5 9.5a12 12 0 0 1 17 0M6.5 12.8a7.8 7.8 0 0 1 11 0M9.5 16a3.6 3.6 0 0 1 5 0M12 19.3v.2",
  globe: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM3.5 9h17M3.5 15h17M12 3c-2.5 3-2.5 15 0 18M12 3c2.5 3 2.5 15 0 18",
  eye: "M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12zM12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6z",
  shield: "M12 3 4.5 6v6c0 4.6 3.2 8 7.5 9 4.3-1 7.5-4.4 7.5-9V6zM9 12l2 2 4-4", leaf: "M5 19c0-9 5-14 15-14 0 10-5 15-14 14M5 19c3-5 6-7.5 10-9",
  server: "M4 5h16v6H4zM4 13h16v6H4zM7 8h.2M7 16h.2M11 8h6M11 16h6", star: "M12 3.5l2.5 5.3 5.8.8-4.2 4.1 1 5.8L12 16.7l-5.1 2.8 1-5.8-4.2-4.1 5.8-.8z"
};
function sign(name, cls) {
  var v = s("svg", { viewBox: "0 0 24 24", "aria-hidden": "true", focusable: "false" }, [s("path", { d: SIGNS[name] || "" })]);
  v.setAttribute("class", "sign " + (cls || ""));
  return v;
}

/* what is kept: the choices made in Settings, and the last country with its time; on this device, and nowhere else */
var kept = {};
I.get = function (k, d) {
  try { var v = window.localStorage.getItem("iter." + k); if (v !== null) return v; } catch (e) { }
  return kept.hasOwnProperty(k) ? kept[k] : d;
};
I.set = function (k, v) {
  if (v === null || v === undefined) { delete kept[k]; try { window.localStorage.removeItem("iter." + k); } catch (e) { } }
  else { kept[k] = String(v); try { window.localStorage.setItem("iter." + k, String(v)); } catch (e) { } }
  I.tell("set:" + k, v);
};
/* what has changed: I.on("tunnel", fn), I.tell("tunnel", what) */
var ears = {};
I.on = function (what, fn) { (ears[what] = ears[what] || []).push(fn); return function () { ears[what] = ears[what].filter(function (f) { return f !== fn; }); }; };
I.tell = function (what, x) { (ears[what] || []).slice().forEach(function (fn) { try { fn(x); } catch (e) { console.error(e); } }); };

/* Calm: nothing moves and nothing sounds; the device's own wish for less motion is heard as well */
var LESS = window.matchMedia ? window.matchMedia("(prefers-reduced-motion: reduce)") : { matches: false };
I.calm = function () { return I.get("calm", "0") === "1" || LESS.matches; };
/* a thing drawn from bytes laid in the page */
I.bytes = function (b64) { var t = atob(b64), n = t.length, a = new Uint8Array(n); for (var i = 0; i < n; i++) a[i] = t.charCodeAt(i); return a; };
