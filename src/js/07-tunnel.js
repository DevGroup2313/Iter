/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   What the page says to the program around it, and what it hears back. The page never opens a tunnel and never sees a key: the
   program does, on each device in that device's own way (docs/HOST.md names every message). Words go out through the device's own
   channel (Apple's, Android's or Windows's), or wait in a letter box the program empties.
   In a preview there is no program: the tunnel is only acted, and the page says so. */
"use strict";
(function () {
  var T = I.tunnel = { state: "off", country: "", since: null, err: "", files: [], wifi: "", own: [], ask: false, always: "", sealed: true, platform: "", can: {} };
  I.PREVIEW = "@@PREVIEW@@" === "1";
  I.COMPANIES = { mullvad: "Mullvad", proton: "Proton VPN", own: "" };

  function send(m) {
    var j = JSON.stringify(m);
    try {
      if (window.webkit && window.webkit.messageHandlers && window.webkit.messageHandlers.iter) return void window.webkit.messageHandlers.iter.postMessage(j);
      if (window.IterHost && window.IterHost.post) return void window.IterHost.post(j);
      if (window.chrome && window.chrome.webview && window.chrome.webview.postMessage) return void window.chrome.webview.postMessage(j);
    } catch (e) { console.error(e); }
    (window.__iterMail = window.__iterMail || []).push(j);
  }
  I.ask = function (t, x) { var m = x || {}; m.t = t; if (I.PREVIEW) act(m); else send(m); };

  /* what the program says: {t: "state", state, country, since, err}, {t: "files", list}, {t: "wifi", name, own, ask, always},
     {t: "servers", ...}, {t: "device", platform, sealed, seal, when, tray, dot, can}, {t: "look", night}, {t: "pick", country},
     {t: "ask", what: "quit"} */
  I.hear = function (m) {
    if (typeof m === "string") { try { m = JSON.parse(m); } catch (e) { return; } }
    if (!m || !m.t) return;
    if (m.t === "state") {
      var was = T.state; T.state = m.state; T.err = m.err || ""; if (m.country !== undefined) T.country = I.isCountry(m.country) ? m.country : "";
      T.since = m.since ? new Date(m.since) : (m.state === "on" ? (T.since || new Date()) : null);
      if (m.state === "on" && T.country) { I.set("last", T.country); I.set("lastAt", String(+T.since)); }
      I.tell("tunnel", was);
    }
    else if (m.t === "files") { T.files = m.list || []; I.tell("files"); }
    else if (m.t === "wifi") { T.wifi = m.name || ""; T.own = m.own || []; T.ask = m.ask === true; T.always = String(m.always || ""); I.tell("wifi"); }
    else if (m.t === "servers" && I.COMPANIES.hasOwnProperty(m.company) && Array.isArray(m.codes)) { I.servers[m.company] = { date: m.date, codes: m.codes.filter(I.isCountry) }; I.tell("served"); }
    else if (m.t === "device") {                                                                  /* the program is the one that knows how it was set */
      T.platform = m.platform || ""; T.sealed = m.sealed !== false; T.can = m.can || {}; if (["press", "signin", "wifi"].indexOf(m.when) >= 0) I.set("when", m.when);
      ["seal", "tray", "dot"].forEach(function (k) { if (typeof m[k] === "boolean") I.set(k, m[k] ? "1" : "0"); }); I.tell("device");
    }
    else if (m.t === "look") I.outside(m.night === true);
    else if (m.t === "pick") { if (I.isCountry(m.country)) I.tell("pick", m.country); }
    else if (m.t === "ask" && m.what === "quit") I.tell("quit");
    else if (m.t === "said") I.tell("said", m);
  };

  /* the company chosen, and the countries it reaches: Mullvad's one file reaches all of its countries; the others, one file a country */
  I.company = function () { var c = I.get("company", ""); return I.COMPANIES.hasOwnProperty(c) ? c : ""; };
  I.companyName = function () { var c = I.company(); return c === "own" ? I.t("co.own") : I.COMPANIES[c] || ""; };
  I.byFile = function () { var c = I.company(); return c === "proton" || c === "own"; };              /* one file for each country, not one for all */
  I.setUp = function () { var c = I.company(); return !!c && T.files.some(function (f) { return f.company === c; }); };
  I.served = function () {
    var c = I.company();
    if (c === "mullvad" || !c) return (I.servers.mullvad || { codes: [] }).codes.slice();
    return T.files.filter(function (f) { return f.company === c && I.isCountry(f.country); }).map(function (f) { return f.country; }).filter(function (x, i, a) { return a.indexOf(x) === i; });
  };
  /* the countries in the order they are shown: the first six in the owner's order, then the rest by name in the reader's language */
  I.order = function () {
    var s = I.served(), a = I.first.filter(function (c) { return s.indexOf(c) >= 0; }), b = s.filter(function (c) { return a.indexOf(c) < 0; }).sort(I.byName);
    return { first: a, rest: b, all: a.concat(b) };
  };
  var choice = I.get("choice", "") || I.get("last", "");
  I.choice = function () { var s = I.served(); if (s.indexOf(choice) < 0) choice = s.indexOf(I.get("last", "")) >= 0 ? I.get("last", "") : (I.order().all[0] || ""); return choice; };
  I.choose = function (c, how) { if (I.served().indexOf(c) < 0 || c === I.choice()) return false; choice = c; I.set("choice", c); I.tell("choice", how || ""); return true; };
  I.step = function (d) { var a = I.order().all, i = a.indexOf(I.choice()); if (a.length) I.choose(a[(i + d + a.length) % a.length], d > 0 ? "next" : "prev"); };

  /* the program's own menu and window follow the page: its language, Day or Night, and where it would connect */
  var stood = "", hailed = false;
  function stands() {
    if (I.PREVIEW || !hailed) return; var x = { lang: I.lang, look: I.look(), country: I.choice(), company: I.company() }, j = JSON.stringify(x);
    if (j !== stood) { stood = j; I.ask("page", x); }
  }
  I.hail = function () { hailed = true; I.ask("hello", { build: I.BUILD.number }); stands(); };
  ["lang", "look", "choice", "files", "served", "set:company"].forEach(function (w) { I.on(w, stands); });

  /* the main key: what it does depends on how things stand */
  I.press = function () {
    if (!I.setUp()) return void I.tell("open", "settings");
    if (T.state === "on" && I.choice() === T.country) I.ask("off");
    else if (T.state === "opening") I.ask("off");
    else if (T.state === "closing") return;
    else I.ask("connect", { country: I.choice(), company: I.company() });
  };

  /* a preview's acted tunnel */
  var wait = 0;
  function act(m) {
    clearTimeout(wait);
    if (m.t === "connect") {
      var moving = T.state === "on"; I.hear({ t: "state", state: "opening", country: m.country });
      wait = setTimeout(function () { I.hear({ t: "state", state: "on", country: m.country, since: Date.now() }); }, moving ? 1900 : 2100);
    } else if (m.t === "off" || m.t === "unblock") {
      I.hear({ t: "state", state: "closing", country: T.country }); wait = setTimeout(function () { I.hear({ t: "state", state: "off", country: "" }); }, 900);
    } else if (m.t === "lose") I.hear({ t: "state", state: "lost", country: T.country });
    else if (m.t === "load") { var c = m.country || (m.company === "mullvad" ? "" : "FR"); I.hear({ t: "files", list: T.files.concat([{ id: String(Date.now()), company: m.company, country: c }]) }); I.tell("said", { what: "loaded" }); }
    else if (m.t === "remove") { I.hear({ t: "files", list: T.files.filter(function (f) { return f.id !== m.id; }) }); I.tell("said", { what: "removed" }); }
    else if (m.t === "wifi-add") I.hear({ t: "wifi", name: T.wifi, own: T.own.concat([T.wifi]).filter(function (x, i, a) { return x && a.indexOf(x) === i; }) });
    else if (m.t === "wifi-drop") I.hear({ t: "wifi", name: T.wifi, own: T.own.filter(function (x) { return x !== m.name; }) });
  }
  if (I.PREVIEW) { I.set("company", I.get("company", "mullvad")); T.files = [{ id: "1", company: "mullvad", country: "" }]; T.wifi = "Home"; T.platform = "win"; }
})();
