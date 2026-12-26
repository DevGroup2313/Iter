/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   The sky behind the page: by Night a few faint stars, drawn once and still; by Day only the light of dawn, which the style draws. */
"use strict";
(function () {
  var cv = null, due = 0;
  function draw() {
    due = 0; var sky = document.getElementById("sky"); if (!sky) return;
    if (I.look() !== "night") { if (cv) cv.hidden = true; return; }
    if (!cv) sky.appendChild(cv = h("canvas", { "aria-hidden": "true" })); cv.hidden = false;
    var d = Math.min(2, window.devicePixelRatio || 1), w = sky.clientWidth, t = sky.clientHeight, c, n, i, seed = 20261226;
    function r() { seed = (seed * 1103515245 + 12345) % 2147483648; return seed / 2147483648; }
    cv.width = Math.round(w * d); cv.height = Math.round(t * d); c = cv.getContext("2d"); c.scale(d, d); n = Math.round(Math.min(230, w * t / 7400));
    /* no star stands among words: the bar at the top, and all of the stage from the country's name down */
    var bar = document.querySelector(".top"), place = document.querySelector(".place"), stage = document.querySelector(".stage"), B = bar && bar.getBoundingClientRect(), P = place && place.getBoundingClientRect(), S = stage && stage.getBoundingClientRect();
    function words(x, y) { return (B && y < B.bottom) || (P && S && y > P.top - 14 && x > S.left - 6 && x < S.right + 6); }
    for (i = 0; i < n; i++) {
      var x = r() * w, y = Math.pow(r(), 1.25) * t, b = Math.pow(r(), 3.2), s = .35 + b * .85, warm = r() < .3; if (words(x, y)) continue; c.globalAlpha = .10 + b * .50; c.fillStyle = warm ? "#ffe9c4" : "#dfe7ff"; c.beginPath(); c.arc(x, y, s, 0, 6.3); c.fill();
      if (b > .62) { var g = c.createRadialGradient(x, y, 0, x, y, s * 5); g.addColorStop(0, warm ? "rgba(255,226,176,.34)" : "rgba(200,216,255,.34)"); g.addColorStop(1, "rgba(200,216,255,0)"); c.globalAlpha = b * .8; c.fillStyle = g; c.beginPath(); c.arc(x, y, s * 5, 0, 6.3); c.fill(); }
    }
  }
  function soon() { if (!due) due = setTimeout(draw, 60); }
  I.on("look", draw); I.on("set:control", soon); I.on("drawn", soon); window.addEventListener("resize", soon);
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", draw); else draw();
})();
