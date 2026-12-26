/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   Day and Night (or as the device has it), and Calm. The page changes from one to the other as light does, spreading from the key
   that was pressed. */
"use strict";
(function () {
  var dark = window.matchMedia ? window.matchMedia("(prefers-color-scheme: dark)") : { matches: false }, told = null;
  I.look = function () { var l = I.get("look", "auto"); return l === "day" || l === "night" ? l : ((told === null ? dark.matches : told) ? "night" : "day"); };
  I.outside = function (night) { if (night !== told) { told = night; dress(); } };                  /* the program's own word, where its web view does not know how the device is set */
  function dress() {
    var d = document.documentElement, l = I.look();
    d.setAttribute("data-look", l); d.style.colorScheme = l === "night" ? "dark" : "light";
    if (I.calm()) d.setAttribute("data-calm", "1"); else d.removeAttribute("data-calm");
    var m = document.querySelector('meta[name="theme-color"]'); if (m) m.setAttribute("content", l === "night" ? "#12111b" : "#f4f1f9");
    I.tell("look", l);
  }
  I.dress = dress;
  I.setLook = function (l, from) {
    var was = I.look(); I.set("look", l);
    if (I.look() === was || I.calm() || !document.startViewTransition) { dress(); return; }
    var r = from && from.getBoundingClientRect ? from.getBoundingClientRect() : { left: innerWidth / 2, top: 0, width: 0, height: 0 }, x = r.left + r.width / 2, y = r.top + r.height / 2;
    var R = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y)), root = document.documentElement;
    root.classList.add("dawn");
    try {
      var v = document.startViewTransition(dress);
      v.ready.then(function () {
        root.animate({ clipPath: ["circle(0px at " + x + "px " + y + "px)", "circle(" + R + "px at " + x + "px " + y + "px)"] },
          { duration: 720, easing: "cubic-bezier(.35,.0,.2,1)", pseudoElement: "::view-transition-new(root)" });
      }).catch(function () { });
      v.finished.then(function () { root.classList.remove("dawn"); }, function () { root.classList.remove("dawn"); });
    } catch (e) { root.classList.remove("dawn"); dress(); }
  };
  if (dark.addEventListener) dark.addEventListener("change", dress);
  if (LESS.addEventListener) LESS.addEventListener("change", dress);
  I.on("set:calm", dress);
  dress();
})();
