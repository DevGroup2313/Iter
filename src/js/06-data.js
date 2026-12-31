/* ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
   What the page carries: the globe's pictures, the flags, where each country is, and which countries each company serves (its own
   public list, read on the day written beside it; the program can read it again). Nothing here is fetched. */
"use strict";
(function () {
  var PIC = I.pic = "@@PICTURES@@", FL = "@@FLAGS@@", AT = "@@PLACES@@", SHAPES = "@@SHAPES@@", SRV = "@@SERVERS@@", CW = FL.w + 2 * FL.pad, CH = FL.h + 2 * FL.pad;
  /* each picture stands once in the page, and is handed to the globe and to the style by an address of its own */
  Object.keys(PIC).forEach(function (n) { PIC[n] = URL.createObjectURL(new Blob([I.bytes(PIC[n])], { type: "image/webp" })); });
  ["seal-day", "seal-night", "inside-day", "inside-night", "flags"].forEach(function (n) { document.documentElement.style.setProperty("--p-" + n, 'url("' + PIC[n] + '")'); });
  PIC["open-day"] = PIC["seal-day"]; PIC["open-night"] = PIC["seal-night"];
  I.first = ["US", "CA", "FR", "GB", "ES", "DE"];                                                        /* the owner's order */

  /* a flag: its place in the one picture that holds them all (each in a cell with a margin of its own colours) */
  I.flag = function (c, cls) {
    var i = FL.codes.indexOf(c), n = h("span.flag" + (cls || ""), { "aria-hidden": "true" });
    if (i >= 0) n.style.backgroundPosition = ((i % FL.cols) * CW + FL.pad) / (FL.cols * CW - FL.w) * 100 + "% " + (Math.floor(i / FL.cols) * CH + FL.pad) / (FL.rows * CH - FL.h) * 100 + "%"; else n.classList.add("none");
    return n;
  };
  I.reflag = function (n, c) { var f = I.flag(c); n.style.backgroundPosition = f.style.backgroundPosition; n.classList.toggle("none", f.classList.contains("none")); };
  /* the language's flag: the country it is shown by in every app of the family */
  I.langFlag = { en: "GB", us: "US", fr: "FR", ht: "HT", es: "ES", pt: "BR", it: "IT", nl: "NL", de: "DE" };

  I.at = function (c) { return AT[c] || null; };                                                          /* [longitude, latitude, reach], degrees */
  I.vec = function (c) { var a = AT[c]; if (!a) return [0, 0, 1, 0]; var o = a[0] * Math.PI / 180, b = a[1] * Math.PI / 180; return [Math.cos(b) * Math.cos(o), Math.cos(b) * Math.sin(o), Math.sin(b), a[2] * Math.PI / 180]; };

  /* the countries a company serves */
  I.servers = SRV;                                                                                        /* {mullvad: {date, codes}, proton: {...}} */

  /* raw deflate (RFC 1951), so that the picture of numbers opens on every device, old ones too */
  I.inflate = function (b, size) {
    var o = new Uint8Array(size), at = 0, p = 0, acc = 0, n = 0;
    function bits(k) { while (n < k) { acc |= (b[p++] || 0) << n; n += 8; } var v = acc & ((1 << k) - 1); acc >>>= k; n -= k; return v; }
    function tree(len) {
      var cnt = new Uint16Array(16), off = new Uint16Array(16), sym = new Uint16Array(len.length), i;
      for (i = 0; i < len.length; i++) cnt[len[i]]++;
      cnt[0] = 0; for (i = 1; i < 16; i++) off[i] = off[i - 1] + cnt[i - 1];
      for (i = 0; i < len.length; i++) if (len[i]) sym[off[len[i]]++] = i;
      /* the first nine bits are looked up at once; the rare longer codes are walked */
      var fast = new Int32Array(512).fill(-1), code = 0, at0 = 0, L, j;
      for (L = 1; L <= 9; L++) { for (j = 0; j < cnt[L]; j++) { var c = code + j, r = 0; for (i = 0; i < L; i++) r |= ((c >> i) & 1) << (L - 1 - i); for (i = r; i < 512; i += 1 << L) fast[i] = (sym[at0 + j] << 4) | L; } at0 += cnt[L]; code = (code + cnt[L]) << 1; }
      return { cnt: cnt, sym: sym, fast: fast };
    }
    function read(t) {
      while (n < 9 && p < b.length) { acc |= b[p++] << n; n += 8; }
      var f = t.fast[acc & 511]; if (f >= 0 && (f & 15) <= n) { acc >>>= f & 15; n -= f & 15; return f >> 4; }
      var code = 0, first = 0, idx = 0;
      for (var L = 1; L < 16; L++) { code |= bits(1); var c = t.cnt[L]; if (code - c < first) return t.sym[idx + (code - first)]; idx += c; first = (first + c) << 1; code <<= 1; }
      throw new Error("deflate");
    }
    var LB = [3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 15, 17, 19, 23, 27, 31, 35, 43, 51, 59, 67, 83, 99, 115, 131, 163, 195, 227, 258], LE = [0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 0];
    var DB = [1, 2, 3, 4, 5, 7, 9, 13, 17, 25, 33, 49, 65, 97, 129, 193, 257, 385, 513, 769, 1025, 1537, 2049, 3073, 4097, 6145, 8193, 12289, 16385, 24577], DE = [0, 0, 0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5, 6, 6, 7, 7, 8, 8, 9, 9, 10, 10, 11, 11, 12, 12, 13, 13], last = 0, i;
    while (!last) {
      last = bits(1); var type = bits(2), lt, dt;
      if (type === 0) { acc = 0; n = 0; var ln = b[p] | (b[p + 1] << 8); p += 4; o.set(b.subarray(p, p + ln), at); p += ln; at += ln; continue; }
      if (type === 1) { var l = new Uint8Array(288); for (i = 0; i < 288; i++) l[i] = i < 144 ? 8 : i < 256 ? 9 : i < 280 ? 7 : 8; lt = tree(l); dt = tree(new Uint8Array(30).fill(5)); }
      else {
        var nl = bits(5) + 257, nd = bits(5) + 1, nc = bits(4) + 4, cl = new Uint8Array(19), ord = [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15];
        for (i = 0; i < nc; i++) cl[ord[i]] = bits(3);
        var ct = tree(cl), all = new Uint8Array(nl + nd); i = 0;
        while (i < nl + nd) { var s0 = read(ct); if (s0 < 16) all[i++] = s0; else { var v = s0 === 16 ? all[i - 1] : 0, k = s0 === 16 ? 3 + bits(2) : s0 === 17 ? 3 + bits(3) : 11 + bits(7); while (k--) all[i++] = v; } }
        lt = tree(all.subarray(0, nl)); dt = tree(all.subarray(nl));
      }
      for (; ;) {
        var y = read(lt); if (y === 256) break; if (y < 256) { o[at++] = y; continue; }
        y -= 257; var len = LB[y] + bits(LE[y]), d = read(dt), dist = DB[d] + bits(DE[d]);
        if (dist === 1) { o.fill(o[at - 1], at, at + len); at += len; } else for (i = 0; i < len; i++, at++) o[at] = o[at - dist];
      }
    }
    return o;
  };
  /* the picture of numbers: which country lies at each point. {w, h, codes, ids}, ids one byte a point */
  var shapes = null;
  I.shapes = function () {
    if (shapes) return shapes;
    var w = SHAPES.w, a = I.inflate(I.bytes("@@IDS@@"), w * SHAPES.h);
    for (var i = w; i < a.length; i++) a[i] = (a[i] + a[i - w]) & 255;
    return shapes = { w: w, h: SHAPES.h, codes: SHAPES.codes, ids: a };
  };
  I.load = function (src) { return new Promise(function (ok, no) { var i = new Image(); i.onload = function () { ok(i); }; i.onerror = function () { no(new Error("picture")); }; i.src = src; }); };
})();
