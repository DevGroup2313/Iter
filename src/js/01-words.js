/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   Eight languages, the family's: its codes, its order, its names for them, its flags and its way of speaking to the reader. The words
   are in src/words, one block to a line of the app, the eight languages line beside line; build.py stops if any is missing. The names
   of the countries are Unicode's CLDR in seven languages and written by hand in Kreyòl (src/data).
   English is offered twice, as the United Kingdom and as the United States write it. It is one language ("en") for every part that
   reads or writes it, and for the program around the page; I.tongue() says which of the two is chosen ("us" for the second). */
"use strict";
(function () {
  var W = "@@WORDS@@", C = "@@COUNTRIES@@", US = "@@AMERICAN@@";
  var LANGS = I.LANGS = ["en", "fr", "ht", "es", "pt", "it", "nl", "de"], PAGE = { en: "en-GB", us: "en-US", pt: "pt-BR" };
  I.TONGUES = ["en", "us"].concat(LANGS.slice(1));
  function guess() {
    var said = location.hash.slice(1); if (LANGS.indexOf(said) >= 0) return said;     /* the language chosen while installing, if the program says so */
    var l = (navigator.languages && navigator.languages.length ? navigator.languages : [navigator.language || "en"]);
    for (var i = 0; i < l.length; i++) { var c = String(l[i]).toLowerCase().slice(0, 2); if (LANGS.indexOf(c) >= 0) return c; }
    return "en";
  }
  var kept0 = I.get("lang", "");
  I.lang = LANGS.indexOf(kept0) >= 0 ? kept0 : guess();
  /* which English: "us", "gb", or "" while none has been chosen; then it is spelled as the United Kingdom spells it, and its dates and
     hours are the device's own */
  function english() { return I.get("english", ""); }
  I.tongue = function () { return I.lang === "en" && english() === "us" ? "us" : I.lang; };
  /* the code the page and its parts carry, and the one a date or a number is written with (the device's own region, if it speaks that
     language; Kreyòl writes them as French does) */
  I.htmlLang = function (l) { l = l || I.tongue(); return PAGE[l] || l; };
  I.locale = function () { var l = I.lang, d = String(navigator.language || ""); return l === "ht" ? "fr" : l === "en" && english() ? PAGE[I.tongue()] : d.toLowerCase().slice(0, 2) === l ? d : (PAGE[l] || l); };
  I.has = function (k) { return Array.isArray(W[k]); };
  /* every line's name: the Author Studio reads a part's English through it, so a change holds in every language */
  I.keys = function () { return Object.keys(W); };
  /* t("st.since", {time: "14:05"}) */
  I.t = function (k, x, l) {
    var r = W[k], w; l = l || I.tongue(); w = r ? (l === "us" && US[k]) || r[LANGS.indexOf(l)] || r[0] : k;
    return x ? w.replace(/\{([a-z]+)\}/g, function (m, n) { return x[n] === undefined ? m : String(x[n]); }) : w;
  };
  I.country = function (c, l) { var r = C[c]; return r ? r[LANGS.indexOf(l || I.lang)] || r[0] : c; };
  I.isCountry = function (c) { return Array.isArray(C[c]); };
  I.everyCountry = function () { return Object.keys(C); };
  var order = {};
  I.byName = function (a, b) {
    var l = I.locale(); if (!order[l]) { try { order[l] = new Intl.Collator(l, { sensitivity: "base" }); } catch (e) { order[l] = { compare: function (x, y) { return x < y ? -1 : x > y ? 1 : 0; } }; } }
    return order[l].compare(I.country(a), I.country(b));
  };
  I.setLang = function (l) {
    if (I.TONGUES.indexOf(l) < 0) return; var was = I.tongue(), en = l === "us" || l === "en";
    if (en) I.set("english", l === "us" ? "us" : "gb");
    if (l === was) return;
    I.lang = en ? "en" : l; I.set("lang", I.lang); order = {}; document.documentElement.lang = I.htmlLang(); I.tell("lang", I.lang);
  };
  document.documentElement.lang = I.htmlLang();
  /* days and times as the reader's language writes them. Kreyòl's months are its own, since no device knows them. */
  var HT = ["janvye", "fevriye", "mas", "avril", "me", "jen", "jiyè", "out", "septanm", "oktòb", "novanm", "desanm"];
  I.time = function (d) { try { return new Intl.DateTimeFormat(I.locale(), { hour: "numeric", minute: "2-digit" }).format(d); } catch (e) { return d.toTimeString().slice(0, 5); } };
  I.date = function (d) {
    if (I.lang === "ht") return d.getDate() + " " + HT[d.getMonth()] + " " + d.getFullYear();
    try { return new Intl.DateTimeFormat(I.locale(), { day: "numeric", month: "long", year: "numeric" }).format(d); } catch (e) { return d.toDateString(); }
  };
  I.when = function (d) {
    var n = new Date(), a = new Date(n.getFullYear(), n.getMonth(), n.getDate()), b = new Date(d.getFullYear(), d.getMonth(), d.getDate()), days = Math.round((a - b) / 864e5);
    return days === 0 ? I.t("when.today", { time: I.time(d) }) : days === 1 ? I.t("when.yesterday", { time: I.time(d) }) : I.t("when.day", { date: I.date(d), time: I.time(d) });
  };
  I.number = function (n) { try { return new Intl.NumberFormat(I.locale()).format(n); } catch (e) { return String(n); } };
})();
