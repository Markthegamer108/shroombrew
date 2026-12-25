// Translates texts a page writes after it has loaded (buttons, lists, dates).
// Runs in the Wii's browser, so no modern JavaScript.
(function () {
  var texts = shroomLangData.t, pats = [], done = {}, mon = "JanFebMarAprMayJunJulAugSepOctNovDec", i;
  function two(n) { return n < 10 ? "0" + Number(n) : "" + n; }
  for (i = 0; i < shroomLangData.p.length; i++) {
    var en = shroomLangData.p[i][0], names = [];
    var re = en.replace(/[.*+?^$()|\[\]\\]/g, "\\$&").replace(/\{(\w+)\}/g, function (all, n) {
      if (n == "date") { names.push("mon", "d", "y"); return "([A-Z][a-z][a-z]) (\\d+), (\\d\\d\\d\\d)"; }
      names.push(n); return "([\\d,.\\-]+)";
    });
    pats.push([new RegExp("^" + re + "$"), shroomLangData.p[i][1], names]);
  }
  function find(s) {
    var t = texts[s], m, k, j;
    if (typeof t == "string") return t;
    if (!/\d/.test(s)) { // genres: "Action, Puzzle"
      var sep = s.indexOf(", ") > 0 ? ", " : "/", l = s.split(sep);
      if (l.length < 2) return null;
      for (k = 0; k < l.length; k++) { l[k] = texts[l[k].replace(/^ +| +$/g, "")]; if (typeof l[k] != "string") return null; }
      return l.join(", ");
    }
    for (k = 0; k < pats.length; k++) {
      m = pats[k][0].exec(s);
      if (!m) continue;
      t = pats[k][1];
      for (j = 0; j < pats[k][2].length; j++) {
        var n = pats[k][2][j], v = m[j + 1];
        if (n == "mon") { n = "m"; v = two(mon.indexOf(v) / 3 + 1); } else if (n == "d") v = two(v);
        t = t.split("{" + n + "}").join(v);
      }
      return t;
    }
    return null;
  }
  function tr(raw) {
    var s = raw.replace(/\s+/g, " ").replace(/^ | $/g, "").replace(/\u2019/g, "'");
    if (!s || done[" " + s]) return null;
    var t = find(s);
    if (t === null) { done[" " + s] = 1; return null; }
    done[" " + t.replace(/\s+/g, " ").replace(/\u2019/g, "'")] = 1;
    return raw.match(/^\s*/)[0] + t + raw.match(/\s*$/)[0];
  }
  function walk(n) {
    for (n = n.firstChild; n; n = n.nextSibling) {
      if (n.nodeType == 3) { var t = tr(n.nodeValue); if (t !== null && t != n.nodeValue) n.nodeValue = t; }
      else if (n.nodeType == 1 && !/^(SCRIPT|STYLE|TEXTAREA|OBJECT)$/i.test(n.tagName)) {
        if (/^INPUT$/i.test(n.tagName)) { if (/^(button|submit)$/i.test(n.type)) { t = tr(n.value); if (t !== null && t != n.value) n.value = t; } }
        else walk(n);
      }
    }
  }
  function run() { try { if (document.body) walk(document.body); } catch (e) { } }
  window.shroomText = function (s) { var t = find(s); return t === null ? s : t; };
  var n = 0, early = setInterval(function () { run(); if (++n == 20) { clearInterval(early); setInterval(run, 700); } }, 100);
  if (document.addEventListener) document.addEventListener("DOMContentLoaded", run, false);
})();
