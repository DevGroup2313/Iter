/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The start: the page is drawn, the globe is made ready behind a veil that shows it open, and the door is passed. */
"use strict";
(function () {
  function start() {
    I.dress(); I.page.draw(); I.tell("drawn"); var v = document.getElementById("veil"), t0 = Date.now();
    I.earth.ready.then(function () { setTimeout(function () { document.documentElement.classList.add("ready"); if (v) { v.classList.add("gone"); setTimeout(function () { v.remove(); }, 900); } I.arrive(document.getElementById("app"), ".top, .play, .place, .keys, .last, .box > h2, .find, .land"); I.door(function () { }); I.ask("hello", { build: I.BUILD.number }); }, I.calm() ? 0 : Math.max(0, 650 - (Date.now() - t0))); });
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start); else start();
})();
