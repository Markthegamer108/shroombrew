/* The looks shop/fx.js makes with CSS that the Wii Shop Channel's Opera 9.30
   can't show: filters, gradients, transforms, animations, and the overlays
   (which would take every click here, with no pointer-events). They are read
   from fx.js's own day definitions.
   A channel with the special-day renderer (tools-src/channelfx; the shim sets
   shroomFXNative) draws them as the browser does: nativeMode() sends it the
   filters, transform, vignette and bars, and the shim sends fx.js's canvas.
   An older channel gets them drawn another way:
     - a filter can't recolour the page, so the page's white background
       becomes what the filter makes of white;
     - overlays and bars are drawn on canvases behind the page;
     - rotating, scaling and moving the page become page offsets.
   fx.js does everything else on the console too (which day it is, switches,
   falling things, reversed text, fonts). The server sends shop/wiifx-shim.js,
   fx.js and this file as one script. Keep it ES3. */
(function () {
  var FX = window.shroomFX;
  if (!FX || !FX.effects || !window.shroomWii) return;
  var PI = Math.PI, DEG = PI / 180;
  function el(tag, css) { var e = document.createElement(tag); e.style.cssText = css; return e; }
  function remove(e) { if (e && e.parentNode) e.parentNode.removeChild(e); }
  function vw() { return window.innerWidth || document.documentElement.clientWidth || 608; }
  function vh() { return window.innerHeight || document.documentElement.clientHeight || 456; }

  // fx.js's html::after/::before boxes cover the page; without pointer-events
  // they would block it, so they are switched off and drawn below instead.
  // The shop's dotted rules are rows of dots (class "dot"): this Opera makes
  // them shorter in small caps, browsers don't, so they keep their font.
  (function () {
    var st = document.createElement("style");
    st.type = "text/css";
    st.appendChild(document.createTextNode("html:after,html:before{content:none!important;display:none!important}" +
      ".dot{font-variant:normal!important;text-transform:none!important}"));
    (document.getElementsByTagName("head")[0] || document.documentElement).appendChild(st);
  })();

  // ---- CSS filters (Filter Effects 1: colour matrices in sRGB, clamped) -------
  function clamp(v) { return v < 0 ? 0 : v > 1 ? 1 : v; }
  function mul(m, c) {
    return [clamp(m[0] * c[0] + m[1] * c[1] + m[2] * c[2]), clamp(m[3] * c[0] + m[4] * c[1] + m[5] * c[2]), clamp(m[6] * c[0] + m[7] * c[1] + m[8] * c[2])];
  }
  function filterOne(fn, a, c) {
    var b, s, k;
    if (fn === "grayscale") {
      b = 1 - Math.min(1, a);
      return mul([0.2126 + 0.7874 * b, 0.7152 - 0.7152 * b, 0.0722 - 0.0722 * b, 0.2126 - 0.2126 * b, 0.7152 + 0.2848 * b, 0.0722 - 0.0722 * b, 0.2126 - 0.2126 * b, 0.7152 - 0.7152 * b, 0.0722 + 0.9278 * b], c);
    }
    if (fn === "sepia") {
      b = 1 - Math.min(1, a);
      return mul([0.393 + 0.607 * b, 0.769 - 0.769 * b, 0.189 - 0.189 * b, 0.349 - 0.349 * b, 0.686 + 0.314 * b, 0.168 - 0.168 * b, 0.272 - 0.272 * b, 0.534 - 0.534 * b, 0.131 + 0.869 * b], c);
    }
    if (fn === "saturate") {
      return mul([0.213 + 0.787 * a, 0.715 - 0.715 * a, 0.072 - 0.072 * a, 0.213 - 0.213 * a, 0.715 + 0.285 * a, 0.072 - 0.072 * a, 0.213 - 0.213 * a, 0.715 - 0.715 * a, 0.072 + 0.928 * a], c);
    }
    if (fn === "hue-rotate") {
      k = Math.cos(a * DEG); s = Math.sin(a * DEG);
      return mul([0.213 + k * 0.787 - s * 0.213, 0.715 - k * 0.715 - s * 0.715, 0.072 - k * 0.072 + s * 0.928,
        0.213 - k * 0.213 + s * 0.143, 0.715 + k * 0.285 + s * 0.140, 0.072 - k * 0.072 - s * 0.283,
        0.213 - k * 0.213 - s * 0.787, 0.715 - k * 0.715 + s * 0.715, 0.072 + k * 0.928 + s * 0.072], c);
    }
    if (fn === "brightness") return [clamp(c[0] * a), clamp(c[1] * a), clamp(c[2] * a)];
    if (fn === "contrast") return [clamp((c[0] - 0.5) * a + 0.5), clamp((c[1] - 0.5) * a + 0.5), clamp((c[2] - 0.5) * a + 0.5)];
    if (fn === "invert") return [clamp(c[0] * (1 - 2 * a) + a), clamp(c[1] * (1 - 2 * a) + a), clamp(c[2] * (1 - 2 * a) + a)];
    return c;
  }
  // "sepia(.2) saturate(1.1)" -> [["sepia", 0.2], ["saturate", 1.1]]
  function parseFilter(text) {
    var out = [], re = /([a-z-]+)\(\s*(-?[\d.]+)(%|deg)?\s*\)/g, m;
    while ((m = re.exec(text || ""))) out.push([m[1], m[3] === "%" ? +m[2] / 100 : +m[2]]);
    return out;
  }
  function filtered(chain, rgb) {
    var c = [rgb[0] / 255, rgb[1] / 255, rgb[2] / 255];
    for (var i = 0; i < chain.length; i++) c = filterOne(chain[i][0], chain[i][1], c);
    return c;
  }
  function css(c) { return "rgb(" + Math.round(c[0] * 255) + "," + Math.round(c[1] * 255) + "," + Math.round(c[2] * 255) + ")"; }
  var WHITE = [255, 255, 255];
  function isWhite(c) { return Math.round(c[0] * 255) === 255 && Math.round(c[1] * 255) === 255 && Math.round(c[2] * 255) === 255; }

  // ---- reading fx.js's CSS ---------------------------------------------------------
  // The declarations of "selector{...}" (the first match).
  function block(text, selector) {
    var i = (text || "").indexOf(selector + "{");
    if (i < 0) return "";
    var start = i + selector.length + 1, depth = 1, j = start;
    for (; j < text.length && depth; j++) { if (text.charAt(j) === "{") depth++; else if (text.charAt(j) === "}") depth--; }
    return text.substring(start, j - 1);
  }
  function prop(decls, name) {
    var m = new RegExp("(?:^|;)" + name + ":([^;]*)").exec(decls || "");
    return m ? m[1] : "";
  }
  // The html{filter:...} of a day (not html.sb-...{} or keyframes).
  function pageFilter(text) {
    var m = /(?:^|\})html\{([^}]*)\}/.exec(text || "");
    return m ? parseFilter(prop(m[1], "filter")) : [];
  }
  // CSS timing functions.
  function bezier(x1, y1, x2, y2) {
    return function (x) {
      var t = x;
      for (var i = 0; i < 8; i++) {
        var u = 1 - t, ex = 3 * x1 * u * u * t + 3 * x2 * u * t * t + t * t * t - x;
        var dx = 3 * x1 * u * u + 6 * (x2 - x1) * u * t + 3 * (1 - x2) * t * t;
        if (Math.abs(ex) < 1e-4 || !dx) break;
        t -= ex / dx;
      }
      var v = 1 - t;
      return 3 * y1 * v * v * t + 3 * y2 * v * t * t + t * t * t;
    };
  }
  function timing(name) {
    var m = /cubic-bezier\(([^)]*)\)/.exec(name), p;
    if (m) { p = m[1].split(","); return bezier(+p[0], +p[1], +p[2], +p[3]); }
    if (name === "linear") return function (x) { return x; };
    if (name === "ease-in") return bezier(0.42, 0, 1, 1);
    if (name === "ease-out") return bezier(0, 0, 0.58, 1);
    if (name === "ease-in-out") return bezier(0.42, 0, 0.58, 1);
    return bezier(0.25, 0.1, 0.25, 1);
  }
  // "rotate(-1.2deg) skewX(1deg)" -> {rotate: [-1.2], skewX: [1]}
  function parseTransform(text) {
    var out = {}, re = /([a-zA-Z]+)\(([^)]*)\)/g, m, v, i;
    while ((m = re.exec(text || ""))) {
      v = m[2].split(",");
      for (i = 0; i < v.length; i++) v[i] = parseFloat(v[i]) || 0;
      out[m[1]] = v;
    }
    return out;
  }
  // @keyframes NAME -> [[offset 0..1, transform], ...] sorted by offset.
  function keyframes(text, name) {
    var body = block(text, "@keyframes " + name), out = [], re = /([\d.%,\s]+)\{([^}]*)\}/g, m, offs, i;
    while ((m = re.exec(body))) {
      offs = m[1].split(",");
      for (i = 0; i < offs.length; i++) out.push([parseFloat(offs[i]) / 100, parseTransform(prop(m[2], "transform"))]);
    }
    out.sort(function (a, b) { return a[0] - b[0]; });
    return out;
  }
  // The page offset that stands in for a transform: translate moves the page
  // as it is; rotate, skew and scale move it as far as the edges of the turned,
  // skewed or scaled page would move (it can't turn or grow here).
  var ID = { rotate: [0], skewX: [0], skewY: [0], scale: [1, 1], translate: [0, 0] };
  function offsetOf(tf) {
    var r = (tf.rotate || ID.rotate)[0] * DEG, sx = (tf.skewX || ID.skewX)[0] * DEG, sy = (tf.skewY || ID.skewY)[0] * DEG;
    var sc = (tf.scale || ID.scale)[0], tr = tf.translate || ID.translate;
    return [tr[0] + vh() / 4 * (Math.sin(r) - Math.tan(sx)), (tr.length > 1 ? tr[1] : 0) + vw() / 4 * (Math.sin(r) + Math.tan(sy)) - (sc - 1) * vh() / 2];
  }
  function sample(frames, ease, p) {
    for (var i = 1; i < frames.length; i++) {
      if (p <= frames[i][0]) {
        var a = frames[i - 1], b = frames[i], q = ease((p - a[0]) / ((b[0] - a[0]) || 1));
        var oa = offsetOf(a[1]), ob = offsetOf(b[1]);
        return [oa[0] + (ob[0] - oa[0]) * q, oa[1] + (ob[1] - oa[1]) * q];
      }
    }
    return offsetOf(frames[frames.length - 1][1]);
  }

  // ---- moving the page -------------------------------------------------------------
  // The shop's pages are absolutely positioned divs in a body with the default
  // 8px margin. Swapping that margin for the same padding and making the body
  // relative keeps everything where it was; its left/top then move the page.
  var offsets = {}, bodyReady = false;
  function nudge(who, x, y) {
    var b = document.body, de = document.documentElement;
    if (!bodyReady) {
      var cs = document.defaultView && document.defaultView.getComputedStyle ? document.defaultView.getComputedStyle(b, "") : null;
      if (cs) b.style.padding = cs.marginTop + " " + cs.marginRight + " " + cs.marginBottom + " " + cs.marginLeft;
      b.style.margin = "0"; b.style.position = "relative";
      // A transform never changes the layout, but a moved body would stick
      // out and bring up scrollbars; a page that scrolls anyway keeps its own.
      if (de.scrollHeight <= de.clientHeight + 1) de.style.overflow = "hidden"; else de.style.overflowX = "hidden";
      bodyReady = true;
    }
    x = Math.round(x); y = Math.round(y);
    if (x || y) offsets[who] = [x, y]; else delete offsets[who];
    var tx = 0, ty = 0;
    for (var n in offsets) if (offsets.hasOwnProperty(n)) { tx += offsets[n][0]; ty += offsets[n][1]; }
    if (b.style.left !== tx + "px") b.style.left = tx + "px";
    if (b.style.top !== ty + "px") b.style.top = ty + "px";
  }
  // An "animation: NAME DURATION TIMING COUNT" of fx.js, on a timer.
  function animation(text, decls, who) {
    var m = /^\s*(\w+)\s+([\d.]+)(m?s)\s+(cubic-bezier\([^)]*\)|[a-z-]+)\s+(infinite|\d+)/.exec(prop(decls, "animation"));
    if (!m) return null;
    var frames = keyframes(text, m[1]), ms = +m[2] * (m[3] === "s" ? 1000 : 1), ease = timing(m[4]), count = m[5] === "infinite" ? 0 : +m[5];
    var timer = null, t0 = 0, moves = false, i, k;
    // Fast animations need a fine timer; slow ones don't.
    var every = ms < 1000 ? 35 : 100;
    // Only transforms move the page (disco animates a filter, which leaves the
    // white page white).
    for (i = 0; i < frames.length; i++) for (k in frames[i][1]) if (frames[i][1].hasOwnProperty(k)) moves = true;
    if (!moves) return null;
    function stop() { clearInterval(timer); timer = null; nudge(who, 0, 0); }
    return {
      start: function () {
        if (timer) return;
        t0 = new Date().getTime();
        timer = setInterval(function () {
          var t = new Date().getTime() - t0;
          if (count && t >= count * ms) { stop(); return; }
          var o = sample(frames, ease, (t % ms) / ms);
          nudge(who, o[0], o[1]);
        }, every);
      },
      stop: stop
    };
  }

  // ---- the page background --------------------------------------------------------
  var bgOwner = {};
  function setBg(who, colour) {
    if (colour) bgOwner[who] = colour; else delete bgOwner[who];
    var c = "";
    for (var n in bgOwner) if (bgOwner.hasOwnProperty(n)) c = bgOwner[n];
    document.body.style.backgroundColor = c;
  }

  // ---- canvases behind the page -------------------------------------------------------
  // The vignette: radial-gradient(ellipse at center, transparent A%, COLOUR 100%)
  // over the white page, all through the day's filter. The ellipse is the
  // screen's (farthest-corner); window.shroomFXScreen = {width, left} can give
  // a screen wider than the page (widescreen margins).
  function vignette(chain, startPct, rgba) {
    var cv = null;
    return {
      start: function () {
        if (cv) return;
        var w = vw(), h = vh(), scr = window.shroomFXScreen || { width: w, left: 0 }, g, i, t, a, col;
        cv = el("canvas", "position:fixed;left:0;top:0;width:" + w + "px;height:" + h + "px;z-index:-2");
        cv.width = w; cv.height = h;
        document.body.appendChild(cv);
        g = cv.getContext("2d");
        var cx = scr.width / 2 - scr.left, cy = h / 2, rx = scr.width / 2 * Math.SQRT2, ry = h / 2 * Math.SQRT2;
        g.save();
        g.translate(cx, cy);
        g.scale(1, ry / rx);
        var grad = g.createRadialGradient(0, 0, 0, 0, 0, rx);
        // Stops close together, each worked out exactly (filters clamp, so
        // the result isn't a straight line between the two colours).
        for (i = 0; i <= 20; i++) {
          t = startPct / 100 + (1 - startPct / 100) * i / 20;
          a = rgba[3] * i / 20;
          col = filtered(chain, [rgba[0] * a + 255 * (1 - a), rgba[1] * a + 255 * (1 - a), rgba[2] * a + 255 * (1 - a)]);
          if (i === 0) grad.addColorStop(0, css(col));
          grad.addColorStop(t, css(col));
        }
        g.fillStyle = grad;
        g.fillRect(-cx, -cy * rx / ry, w, h * rx / ry);
        g.restore();
      },
      stop: function () { remove(cv); cv = null; }
    };
  }
  // A bar from an html::after/::before of fx.js (the piano keys): its place,
  // border and background (a linear-gradient or repeating-linear-gradient).
  function stops(list) {
    var out = [], parts = list.split(/,(?![^(]*\))/), i, m;
    for (i = 0; i < parts.length; i++) {
      m = /^\s*(.+?)\s+(-?[\d.]+)(?:px)?\s*$/.exec(parts[i]);
      out.push(m ? [m[1], +m[2]] : [parts[i].replace(/^\s+|\s+$/g, ""), null]);
    }
    return out;
  }
  function bar(decls) {
    var box = null;
    return {
      start: function () {
        if (box) return;
        var h = parseFloat(prop(decls, "height")) || 0, bottom = parseFloat(prop(decls, "bottom")) || 0, border = prop(decls, "border-top"), bg = prop(decls, "background");
        var w = vw(), g, m, s, x, i, bw = border ? parseFloat(border) || 0 : 0;
        // Placed from the top: this Opera doesn't paint a fixed canvas placed
        // with bottom.
        box = el("canvas", "position:fixed;left:0;top:" + (vh() - bottom - h - bw) + "px;width:" + w + "px;height:" + h + "px;z-index:-1" + (border ? ";border-top:" + border : ""));
        box.width = w; box.height = h;
        document.body.appendChild(box);
        g = box.getContext("2d");
        if ((m = /^repeating-linear-gradient\(90deg,(.*)\)$/.exec(bg))) {
          s = stops(m[1]);
          var period = s[s.length - 1][1];
          for (x = 0; period > 0 && x < w; x += period) {
            for (i = 1; i < s.length; i++) {
              if (s[i - 1][0] !== "transparent" && s[i - 1][0] === s[i][0] && s[i][1] > s[i - 1][1]) {
                g.fillStyle = s[i][0];
                g.fillRect(x + s[i - 1][1], 0, s[i][1] - s[i - 1][1], h);
              }
            }
          }
        } else if ((m = /^linear-gradient\((.*)\)$/.exec(bg))) {
          s = stops(m[1]);
          var lg = g.createLinearGradient(0, 0, 0, h);
          for (i = 0; i < s.length; i++) lg.addColorStop(s.length > 1 ? i / (s.length - 1) : 0, s[i][0]);
          g.fillStyle = lg;
          g.fillRect(0, 0, w, h);
        }
      },
      stop: function () { remove(box); box = null; }
    };
  }

  // ---- the console's wait cursor -----------------------------------------------------
  // html.sb-...{cursor:wait}: the channel's own waiting state, which also holds
  // input while it shows. Never over a page that is connecting: it ends its own.
  var waiting = false;
  function nativeShop() { try { return window.shroomNativeAPI && shroomNativeAPI.shop ? new shroomNativeAPI.shop() : null; } catch (e) { return null; } }
  // Leaving the page in the middle of a pause must not leave the channel waiting.
  window.addEventListener("unload", function () { wait(false); }, false);
  function wait(on) {
    if (on) {
      try { if (typeof isConnectingPage === "function" && isConnectingPage()) return; } catch (e) {}
      var s = nativeShop();
      try { if (s && "beginWaiting" in s) { s.beginWaiting(); waiting = true; } } catch (e) {}
    } else if (waiting) {
      waiting = false;
      try { nativeShop().endWaiting(); } catch (e) {}
    }
  }

  // html.CLASS{filter; cursor:wait} while fx.js has the class on.
  function classLook(name, decls) {
    var white = filtered(parseFilter(prop(decls, "filter")), WHITE), waits = prop(decls, "cursor") === "wait";
    return {
      start: function () { if (!isWhite(white)) setBg(name, css(white)); if (waits) wait(true); },
      stop: function () { setBg(name, ""); if (waits) wait(false); }
    };
  }

  // ---- each day, from its definition --------------------------------------------------
  var looks = {};
  function lookFor(def) {
    var text = def.css || "", parts = [], cls = {}, m, re, decls;
    // html{filter}: the white page through the filter.
    var chain = pageFilter(text), white = filtered(chain, WHITE);
    // html::after / ::before: a vignette over the page, or a bar.
    re = /html::(after|before)\{([^}]*)\}/g;
    while ((m = re.exec(text))) {
      decls = m[2];
      var v = /radial-gradient\(ellipse at center,rgba\(0,0,0,0\) ([\d.]+)%,rgba\((\d+),(\d+),(\d+),([\d.]+)\) 100%\)/.exec(prop(decls, "background"));
      if (v) parts.push(vignette(chain, +v[1], [+v[2], +v[3], +v[4], +v[5]]));
      else if (prop(decls, "height")) parts.push(bar(decls));
    }
    // Animations: on the page all day, or while fx.js sets a class on <html>.
    re = /(?:^|\})([^{}@]+)\{([^{}]*animation:[^{}]*)\}/g;
    while ((m = re.exec(text))) {
      var sel = m[1], c = /^html\.([\w-]+) /.exec(sel), anim = animation(text, m[2], def.name + ":" + sel);
      if (!anim) continue;
      if (c) cls[c[1]] = anim; else parts.push(anim);
    }
    // html.CLASS{...}: what fx.js shows while the class is on.
    re = /html\.([\w-]+)\{([^}]*)\}/g;
    while ((m = re.exec(text))) cls[m[1]] = classLook(m[1], m[2]);
    // The glitch values fx.js hands over: the page moves, and its filter
    // (with fx.js's CSS variables filled in) is what the white page becomes.
    var glitchFilter = "";
    if ((m = /filter:([^;}]*var\(--sbg[^;}]*)/.exec(text))) glitchFilter = m[1];
    return {
      white: white, parts: parts, cls: cls, glitchFilter: glitchFilter,
      start: function () {
        if (!isWhite(white)) setBg(def.name, css(white));
        for (var i = 0; i < parts.length; i++) parts[i].start();
      },
      stop: function () {
        setBg(def.name, "");
        for (var i = 0; i < parts.length; i++) parts[i].stop();
        for (var k in cls) if (cls.hasOwnProperty(k)) cls[k].stop();
      }
    };
  }
  // ==== a channel that draws the effects itself (wiifx-shim.js, shroomFXNative) ====
  // Everything here is what the browser does with fx.js's CSS, sent to the
  // channel as one "L|" look: the html filter as passes (each cross-channel
  // function starts a pass, per-channel ones follow it, each clamped), the
  // page's filter and transform, the vignette and the bars, over the whole TV.
  function M3(fn, a) {
    var b, k, s;
    if (fn === "grayscale") { b = 1 - Math.min(1, a); return [0.2126 + 0.7874 * b, 0.7152 - 0.7152 * b, 0.0722 - 0.0722 * b, 0.2126 - 0.2126 * b, 0.7152 + 0.2848 * b, 0.0722 - 0.0722 * b, 0.2126 - 0.2126 * b, 0.7152 - 0.7152 * b, 0.0722 + 0.9278 * b]; }
    if (fn === "sepia") { b = 1 - Math.min(1, a); return [0.393 + 0.607 * b, 0.769 - 0.769 * b, 0.189 - 0.189 * b, 0.349 - 0.349 * b, 0.686 + 0.314 * b, 0.168 - 0.168 * b, 0.272 - 0.272 * b, 0.534 - 0.534 * b, 0.131 + 0.869 * b]; }
    if (fn === "saturate") return [0.213 + 0.787 * a, 0.715 - 0.715 * a, 0.072 - 0.072 * a, 0.213 - 0.213 * a, 0.715 + 0.285 * a, 0.072 - 0.072 * a, 0.213 - 0.213 * a, 0.715 - 0.715 * a, 0.072 + 0.928 * a];
    if (fn === "hue-rotate") {
      k = Math.cos(a * DEG); s = Math.sin(a * DEG);
      return [0.213 + k * 0.787 - s * 0.213, 0.715 - k * 0.715 - s * 0.715, 0.072 - k * 0.072 + s * 0.928,
        0.213 - k * 0.213 + s * 0.143, 0.715 + k * 0.285 + s * 0.140, 0.072 - k * 0.072 - s * 0.283,
        0.213 - k * 0.213 - s * 0.787, 0.715 - k * 0.715 + s * 0.715, 0.072 + k * 0.928 + s * 0.072];
    }
    return null;
  }
  var ID3 = [1, 0, 0, 0, 1, 0, 0, 0, 1];
  function q12(v) { return Math.round(v * 4096); }
  // [[fn, value], ...] -> "M,scope,...;D,scope,k,off;..."
  function passes(chain, scope) {
    var out = [], started = false, i, fn, a, m, k, off;
    for (i = 0; i < chain.length; i++) {
      fn = chain[i][0]; a = chain[i][1];
      m = M3(fn, a);
      if (m) { out.push("M," + scope + "," + map(m, q12).join(",") + ",0,0,0"); started = true; continue; }
      if (fn === "brightness") { k = a; off = 0; }
      else if (fn === "contrast") { k = a; off = 0.5 - 0.5 * a; }
      else if (fn === "invert") { a = Math.min(1, a); k = 1 - 2 * a; off = a; }
      else if (fn === "opacity") continue;
      else continue;
      if (!started) { out.push("M," + scope + "," + map(ID3, q12).join(",") + ",0,0,0"); started = true; }
      out.push("D," + scope + "," + q12(k) + "," + q12(off));
    }
    return out;
  }
  function map(a, f) { var o = [], i; for (i = 0; i < a.length; i++) o.push(f(a[i])); return o; }

  // CSS transforms as matrices [a, b, c, d, e, f] (x' = a x + c y + e).
  // (Not "mul": that is the colour matrix above, in the same scope.)
  function tmul(m, n) {
    return [m[0] * n[0] + m[2] * n[1], m[1] * n[0] + m[3] * n[1], m[0] * n[2] + m[2] * n[3], m[1] * n[2] + m[3] * n[3],
      m[0] * n[4] + m[2] * n[5] + m[4], m[1] * n[4] + m[3] * n[5] + m[5]];
  }
  function fnMatrix(name, v) {
    var t;
    if (name === "rotate") { t = v[0] * DEG; return [Math.cos(t), Math.sin(t), -Math.sin(t), Math.cos(t), 0, 0]; }
    if (name === "skewX") return [1, 0, Math.tan(v[0] * DEG), 1, 0, 0];
    if (name === "skewY") return [1, Math.tan(v[0] * DEG), 0, 1, 0, 0];
    if (name === "skew") return [1, Math.tan((v[1] || 0) * DEG), Math.tan(v[0] * DEG), 1, 0, 0];
    if (name === "scale") return [v[0], 0, 0, v.length > 1 ? v[1] : v[0], 0, 0];
    if (name === "scaleX") return [v[0], 0, 0, 1, 0, 0];
    if (name === "scaleY") return [1, 0, 0, v[0], 0, 0];
    if (name === "translate") return [1, 0, 0, 1, v[0], v.length > 1 ? v[1] : 0];
    if (name === "translateX") return [1, 0, 0, 1, v[0], 0];
    if (name === "translateY") return [1, 0, 0, 1, 0, v[0]];
    return [1, 0, 0, 1, 0, 0];
  }
  // "rotate(-1.2deg) skewX(1deg)" -> [["rotate", [-1.2]], ["skewX", [1]]]
  // (a filter amount in % as a fraction, as parseFilter reads it)
  function fnList(text) {
    var out = [], re = /([a-zA-Z-]+)\(([^)]*)\)/g, m, v, i;
    while ((m = re.exec(text || ""))) {
      v = m[2].split(",");
      for (i = 0; i < v.length; i++) v[i] = (parseFloat(v[i]) || 0) / (/%\s*$/.test(v[i]) ? 100 : 1);
      out.push([m[1], v]);
    }
    return out;
  }
  function listMatrix(list) {
    var m = [1, 0, 0, 1, 0, 0], i;
    for (i = 0; i < list.length; i++) m = tmul(m, fnMatrix(list[i][0], list[i][1]));
    return m;
  }
  // 2D matrix decomposition and blending, as browsers interpolate transforms
  // whose function lists don't match.
  function decompose(m) {
    var r0 = [m[0], m[1]], r1 = [m[2], m[3]], sx, sy, skew, det = m[0] * m[3] - m[1] * m[2];
    sx = Math.sqrt(r0[0] * r0[0] + r0[1] * r0[1]);
    r0 = [r0[0] / sx, r0[1] / sx];
    skew = r0[0] * r1[0] + r0[1] * r1[1];
    r1 = [r1[0] - skew * r0[0], r1[1] - skew * r0[1]];
    sy = Math.sqrt(r1[0] * r1[0] + r1[1] * r1[1]);
    r1 = [r1[0] / sy, r1[1] / sy];
    skew /= sy;
    if (det < 0) { sx = -sx; r0 = [-r0[0], -r0[1]]; }
    return { tx: m[4], ty: m[5], sx: sx, sy: sy, skew: skew, angle: Math.atan2(r0[1], r0[0]) };
  }
  function blend(a, b, q) {
    var da = b.angle - a.angle;
    while (da > PI) da -= 2 * PI;
    while (da < -PI) da += 2 * PI;
    var t = a.angle + da * q, c = Math.cos(t), s = Math.sin(t);
    var m = [c, s, -s, c, a.tx + (b.tx - a.tx) * q, a.ty + (b.ty - a.ty) * q];
    m = tmul(m, [1, 0, a.skew + (b.skew - a.skew) * q, 1, 0, 0]);
    return tmul(m, [a.sx + (b.sx - a.sx) * q, 0, 0, a.sy + (b.sy - a.sy) * q, 0, 0]);
  }
  var IDENT = { rotate: [0], skewX: [0], skewY: [0], skew: [0, 0], scale: [1, 1], scaleX: [1], scaleY: [1], translate: [0, 0], translateX: [0], translateY: [0] };
  function sameFns(a, b) {
    if (a.length !== b.length) return false;
    for (var i = 0; i < a.length; i++) if (a[i][0] !== b[i][0]) return false;
    return true;
  }
  function lerpList(a, b, q) {
    var out = [], i, j, v;
    for (i = 0; i < a.length; i++) {
      v = [];
      for (j = 0; j < Math.max(a[i][1].length, b[i][1].length); j++) {
        var x = j < a[i][1].length ? a[i][1][j] : (IDENT[a[i][0]] || [0])[j] || 0, y = j < b[i][1].length ? b[i][1][j] : (IDENT[b[i][0]] || [0])[j] || 0;
        v.push(x + (y - x) * q);
      }
      out.push([a[i][0], v]);
    }
    return out;
  }
  // @keyframes NAME -> [[offset, declarations], ...]
  function frameDecls(text, name) {
    var body = block(text, "@keyframes " + name), out = [], re = /([\d.%,\s]+)\{([^}]*)\}/g, m, offs, i;
    while ((m = re.exec(body))) {
      offs = m[1].split(",");
      for (i = 0; i < offs.length; i++) out.push([parseFloat(offs[i]) / 100, m[2]]);
    }
    out.sort(function (x, y) { return x[0] - y[0]; });
    return out;
  }
  // A property's value at p (0..1) of an animation, as a function list.
  function sampleList(frames, prop0, ease, p) {
    for (var i = 1; i < frames.length; i++) {
      if (p <= frames[i][0]) {
        var a = fnList(prop(frames[i - 1][1], prop0)), b = fnList(prop(frames[i][1], prop0)), q = ease((p - frames[i - 1][0]) / ((frames[i][0] - frames[i - 1][0]) || 1));
        if (sameFns(a, b)) return { list: lerpList(a, b, q) };
        if (prop0 === "transform") return { matrix: blend(decompose(listMatrix(a)), decompose(listMatrix(b)), q) };
        return { list: q < 0.5 ? a : b };
      }
    }
    return { list: fnList(prop(frames[frames.length - 1][1], prop0)) };
  }
  // [["saturate", [1.2]], ...] -> [["saturate", 1.2], ...]
  function filterChain(list) { var o = [], i; for (i = 0; i < list.length; i++) o.push([list[i][0], list[i][1][0]]); return o; }
  function hexCol(s) {
    var m = /rgba?\(\s*([\d.]+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)\s*(?:,\s*([\d.]+))?/.exec(s), h, v;
    function h2(n) { n = Math.max(0, Math.min(255, Math.round(n))); return (n < 16 ? "0" : "") + n.toString(16); }
    if (m) return h2(+m[1]) + h2(+m[2]) + h2(+m[3]) + h2(m[4] ? +m[4] * 255 : 255);
    if ((h = /#([0-9a-f]{3,6})/i.exec(s))) {
      v = h[1].length === 3 ? h[1].charAt(0) + h[1].charAt(0) + h[1].charAt(1) + h[1].charAt(1) + h[1].charAt(2) + h[1].charAt(2) : h[1];
      return v.toLowerCase() + "ff";
    }
    return "00000000"; /* transparent */
  }

  function nativeMode() {
    var send = window.shroomFXNative, scr = window.shroomFXScreen, W = scr.width, H = 456;
    var active = {}, classOn = {}, classAt = {}, vars = null, last = "", lastSent = 0, timer = null, waitCls = null;
    function animsOf(text) {
      var out = [], re = /(?:^|\})([^{}@]+)\{([^{}]*animation:[^{}]*)\}/g, m, a, c;
      while ((m = re.exec(text))) {
        a = /^\s*(\w+)\s+([\d.]+)(m?s)\s+(cubic-bezier\([^)]*\)|[a-z-]+)\s+(infinite|\d+)/.exec(prop(m[2], "animation"));
        if (!a) continue;
        c = /^html\.([\w-]+) /.exec(m[1]);
        out.push({ frames: frameDecls(text, a[1]), ms: +a[2] * (a[3] === "s" ? 1000 : 1), ease: timing(a[4]), count: a[5] === "infinite" ? 0 : +a[5],
          prop: /filter:/.test(block(text, "@keyframes " + a[1])) ? "filter" : "transform", cls: c ? c[1] : null });
      }
      return out;
    }
    var t0 = new Date().getTime();
    function look() {
      var now = new Date().getTime(), all = [], page = [], tf = null, recs = [], i, k, def, text, m, re, an, p, s;
      for (i = 0; i < FX.effects.length; i++) {
        def = FX.effects[i];
        if (!active[def.name]) continue;
        text = def.css || "";
        // html{filter}, replaced by html.CLASS{filter} while fx.js has the class on
        var cf = null;
        re = /html\.([\w-]+)\{([^}]*)\}/g;
        while ((m = re.exec(text))) if (classOn[m[1]] && prop(m[2], "filter")) cf = parseFilter(prop(m[2], "filter"));
        all = all.concat(cf || pageFilter(text));
        an = animsOf(text);
        for (k = 0; k < an.length; k++) {
          var A = an[k], start = A.cls ? classAt[A.cls] : t0;
          if (A.cls && !classOn[A.cls]) continue;
          var el = now - start;
          if (A.count && el >= A.count * A.ms) continue;
          s = sampleList(A.frames, A.prop, A.ease, (el % A.ms) / A.ms);
          if (A.prop === "filter") all = all.concat(filterChain(s.list));
          else tf = s.matrix || listMatrix(s.list);
        }
        // glitch: fx.js's CSS variables in the frames' transform and filter
        if (vars && /var\(--sbg/.test(text)) {
          var fill = function (str) { return str.replace(/var\(--sbg(\w),\s*([^)]*)\)/g, function (x, key, d) { var u = /[a-z%]+$/.exec(d); return vars[key] + (u ? u[0] : ""); }); };
          if ((m = /transform:([^;}]*var\(--sbg[^;}]*)/.exec(text))) tf = listMatrix(fnList(fill(m[1])));
          if ((m = /filter:([^;}]*var\(--sbg[^;}]*)/.exec(text))) page = page.concat(parseFilter(fill(m[1])));
        }
        // html::after / ::before: the vignette or bars
        re = /html::(after|before)\{([^}]*)\}/g;
        while ((m = re.exec(text))) {
          var decls = m[2], bg = prop(decls, "background"), v = /radial-gradient\(ellipse at center,rgba\(0,0,0,0\) ([\d.]+)%,(rgba?\([^)]*\)) 100%\)/.exec(bg);
          if (v) { recs.push("V," + hexCol(v[2]) + "," + Math.round(+v[1] / 100 * 4096)); continue; }
          var h = parseFloat(prop(decls, "height")) || 0, bottom = parseFloat(prop(decls, "bottom")) || 0, border = prop(decls, "border-top"), bw = border ? parseFloat(border) || 0 : 0;
          if (!h) continue;
          var y1 = H - bottom, y0 = y1 - h, P16 = function (n) { return Math.round(n * 16); };
          if (bw) recs.push("B,0," + P16(y0 - bw) + "," + P16(W) + "," + P16(y0) + "," + hexCol(border) + "," + hexCol(border));
          if ((p = /^repeating-linear-gradient\(90deg,(.*)\)$/.exec(bg))) {
            var st = stops(p[1]), period = st[st.length - 1][1], x, j;
            for (x = 0; period > 0 && x < W; x += period) for (j = 1; j < st.length; j++) {
              if (st[j - 1][0] !== "transparent" && st[j - 1][0] === st[j][0] && st[j][1] > st[j - 1][1])
                recs.push("B," + P16(x + st[j - 1][1]) + "," + P16(y0) + "," + P16(Math.min(W, x + st[j][1])) + "," + P16(y1) + "," + hexCol(st[j][0]) + "," + hexCol(st[j][0]));
            }
          } else if ((p = /^linear-gradient\((.*)\)$/.exec(bg))) {
            st = stops(p[1]);
            recs.push("B,0," + P16(y0) + "," + P16(W) + "," + P16(y1) + "," + hexCol(st[0][0]) + "," + hexCol(st[st.length - 1][0]));
          } else if (bg) recs.push("B,0," + P16(y0) + "," + P16(W) + "," + P16(y1) + "," + hexCol(bg) + "," + hexCol(bg));
        }
      }
      var out = passes(all, "g").concat(passes(page, "p"));
      if (tf) out.push("T," + q12(tf[0]) + "," + q12(tf[1]) + "," + q12(tf[2]) + "," + q12(tf[3]) + "," + Math.round(tf[4] * 16) + "," + Math.round(tf[5] * 16));
      return "L|" + out.concat(recs).join(";");
    }
    function tick() {
      var s = look(), now = new Date().getTime(), c = window.shroomFXRecording;
      if (s !== last || now - lastSent > 1000) { send(s); last = s; lastSent = now; }
      // fx.js took its canvas away: the particles stop
      if (c && !c.parentNode) { send("P|"); window.shroomFXRecording = null; }
    }
    function run() {
      if (!timer) {
        timer = setInterval(tick, 40);
        // The channel keeps the last page's falling things. When the day changed
        // since (snow on 1 January), nothing here would ever clear them.
        if (!window.shroomFXRecording) send("P|");
      }
      tick();
    }
    return {
      apply: function (a) { var n; active = {}; for (n in a) if (a.hasOwnProperty(n) && a[n]) active[n] = true; run(); },
      cls: function (c, onOff) {
        var i, m, def;
        classOn[c] = onOff;
        if (onOff) classAt[c] = new Date().getTime();
        // html.CLASS{cursor:wait}: the channel's waiting state, as without the
        // renderer. The class that began it ends it, even if its day is off by then.
        if (!onOff) { if (waitCls === c) { waitCls = null; wait(false); } }
        else for (i = 0; i < FX.effects.length; i++) {
          def = FX.effects[i];
          if (!active[def.name]) continue;
          m = new RegExp("html\\." + c + "\\{([^}]*)\\}").exec(def.css || "");
          if (m && prop(m[1], "cursor") === "wait") { waitCls = c; wait(true); }
        }
        tick();
      },
      vars: function (v) { vars = v; tick(); }
    };
  }
  var NATIVE = window.shroomFXNative && window.shroomFXScreen ? nativeMode() : null;

  var on = {};
  window.shroomFXHook = function (kind, a, b) {
    var name, l, k;
    if (kind === "canvas") { if (window.shroomFXCanvas) window.shroomFXCanvas(a); return; }
    if (!document.body) return;
    if (NATIVE) {
      if (kind === "apply") NATIVE.apply(a);
      else if (kind === "class") NATIVE.cls(a, b);
      else if (kind === "vars") NATIVE.vars(a);
      return;
    }
    if (kind === "apply") {
      for (var i = 0; i < FX.effects.length; i++) {
        name = FX.effects[i].name;
        if (!looks[name]) looks[name] = lookFor(FX.effects[i]);
        if (a[name] && !on[name]) { on[name] = true; looks[name].start(); }
        else if (!a[name] && on[name]) { on[name] = false; looks[name].stop(); }
      }
    } else if (kind === "class") {
      for (name in on) if (on.hasOwnProperty(name) && on[name] && (l = looks[name]).cls[a]) { if (b) l.cls[a].start(); else l.cls[a].stop(); }
    } else if (kind === "vars") {
      nudge("sbg", +a.x, +a.y);
      for (name in on) {
        if (on.hasOwnProperty(name) && on[name] && (l = looks[name]).glitchFilter) {
          k = l.glitchFilter.replace(/var\(--sbg(\w),\s*([^)]*)\)/g, function (all, key, def) { var u = /[a-z%]+$/.exec(def); return a[key] + (u ? u[0] : ""); });
          var c = filtered(parseFilter(k), WHITE);
          setBg("sbg", isWhite(c) ? "" : css(c));
        }
      }
    }
  };
})();
