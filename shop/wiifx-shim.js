/* What shop/fx.js needs that the Wii Shop Channel's Opera 9.30 doesn't have.
   The server sends this, fx.js and shop/wiifx.js to the console as one script.
   Keep it ES3. Measured on the console: canvas works (arc, rotate, translate,
   save/restore, drawImage, gradients, rgba colours); it lacks ellipse,
   fillText and getImageData, and arc throws unless all six arguments are
   given. There is no MutationObserver, Array.from or document.head. */
(function () {
  window.shroomWii = true;
  // compat.js keeps the channel's own objects in shroomNativeAPI. The archived
  // checkout pages (/wii-install/..., the download page) don't load it, so
  // without this the effects fell back to drawing behind the page there and
  // the special-day music got no more of its song.
  if (!window.shroomNativeAPI) {
    try {
      window.shroomNativeAPI = {
        shop: typeof wiiShop !== "undefined" ? wiiShop : null,
        ec: typeof ECommerceInterface !== "undefined" ? ECommerceInterface : null
      };
    } catch (e) {}
  }
  try { if (!document.head) document.head = document.getElementsByTagName("head")[0]; } catch (e) {}

  // fx.js reverses text with Array.from(string), by characters.
  if (!Array.from) {
    Array.from = function (s) {
      var out = [], i = 0, c;
      s = String(s);
      while (i < s.length) {
        c = s.charCodeAt(i);
        if (c >= 0xD800 && c <= 0xDBFF && i + 1 < s.length) { out.push(s.substr(i, 2)); i += 2; }
        else { out.push(s.charAt(i)); i++; }
      }
      return out;
    };
  }

  // fx.js watches pages for new text on the reversed-text day. Here it looks
  // again every second instead; it skips text it has already reversed.
  if (!window.MutationObserver) {
    window.MutationObserver = function (callback) {
      var timer = null;
      this.observe = function (target) {
        if (timer) return;
        timer = setInterval(function () { callback([{ type: "childList", target: target, addedNodes: [target] }]); }, 1000);
      };
      this.disconnect = function () { clearInterval(timer); timer = null; };
    };
  }

  // ---- a channel that draws the effects itself --------------------------------
  // A Shroombrew Wii Shop Channel with the special-day renderer
  // (tools-src/channelfx) takes strings in shop.setWallpaper() and answers with
  // the screen's width (608 on 4:3, 832 on 16:9); an older one throws. Then the
  // effects cover the whole TV, above the page, as fx.js draws them over the
  // browser window.
  var shopObj = null, width = 0;
  try {
    var S = window.shroomNativeAPI && shroomNativeAPI.shop;
    if (S) { shopObj = new S(); width = shopObj.setWallpaper("?"); }
  } catch (e) { width = 0; }
  if (typeof width === "number" && width >= 608) {
    window.shroomFXScreen = { width: width, height: 456, left: (width - 608) / 2 };
    window.shroomFXNative = function (s) { try { shopObj.setWallpaper(s); } catch (e) {} };
  }

  // fx.js's canvas, recorded instead of drawn: every shape becomes a sprite
  // ("S,kind,frame,x,y,w,h,rotation,rrggbbaa", 1/16 px and 1/1000 rad) and
  // each frame goes to the channel when fx.js clears the canvas for the next.
  function hex2(n) { n = Math.max(0, Math.min(255, Math.round(n))); return (n < 16 ? "0" : "") + n.toString(16); }
  function colour(s) {
    var m = /rgba?\(\s*([\d.]+)\s*,\s*([\d.]+)\s*,\s*([\d.]+)\s*(?:,\s*([\d.]+)\s*)?\)/.exec(s || ""), h;
    if (m) return hex2(+m[1]) + hex2(+m[2]) + hex2(+m[3]) + hex2(m[4] === undefined || m[4] === "" ? 255 : +m[4] * 255);
    if ((h = /^#([0-9a-f]{6})$/i.exec(s || ""))) return h[1].toLowerCase() + "ff";
    if ((h = /^#([0-9a-f])([0-9a-f])([0-9a-f])$/i.exec(s || ""))) return (h[1] + h[1] + h[2] + h[2] + h[3] + h[3]).toLowerCase() + "ff";
    return "000000ff";
  }
  function recorder(ctx) {
    var m = [1, 0, 0, 1, 0, 0], stack = [], path = [], out = [], R = Math.round;
    function pt(x, y) { return [m[0] * x + m[2] * y + m[4], m[1] * x + m[3] * y + m[5]]; }
    function rot() { return Math.atan2(m[1], m[0]); }
    function scl() { return Math.sqrt(m[0] * m[0] + m[1] * m[1]); }
    function sprite(kind, frame, c, w, h, r, col) {
      out.push("S," + kind + "," + frame + "," + R(c[0] * 16) + "," + R(c[1] * 16) + "," + R(w * 16) + "," + R(h * 16) + "," + R(r * 1000) + "," + col);
    }
    ctx.canvas.style.display = "none";
    window.shroomFXRecording = ctx.canvas; // shop/wiifx.js clears the channel's copy when it goes
    ctx.save = function () { stack.push(m.slice(0)); };
    ctx.restore = function () { if (stack.length) m = stack.pop(); };
    ctx.translate = function (x, y) { m[4] += m[0] * x + m[2] * y; m[5] += m[1] * x + m[3] * y; };
    ctx.rotate = function (a) {
      var c = Math.cos(a), s = Math.sin(a), a0 = m[0], a1 = m[1], a2 = m[2], a3 = m[3];
      m[0] = a0 * c + a2 * s; m[1] = a1 * c + a3 * s; m[2] = a2 * c - a0 * s; m[3] = a3 * c - a1 * s;
    };
    ctx.scale = function (x, y) { m[0] *= x; m[1] *= x; m[2] *= y; m[3] *= y; };
    ctx.beginPath = function () { path = []; };
    ctx.moveTo = function (x, y) { path.push(["m", pt(x, y)]); };
    ctx.lineTo = function (x, y) { path.push(["l", pt(x, y)]); };
    ctx.arc = function (x, y, r) { path.push(["e", pt(x, y), r * scl(), r * scl(), rot()]); };
    ctx.ellipse = function (x, y, rx, ry, a) { path.push(["e", pt(x, y), rx * scl(), ry * scl(), rot() + a]); };
    ctx.fill = function () {
      var col = colour(ctx.fillStyle);
      for (var i = 0; i < path.length; i++) if (path[i][0] === "e") sprite("d", 0, path[i][1], 2 * path[i][2], 2 * path[i][3], path[i][4], col);
    };
    ctx.stroke = function () {
      var col = colour(ctx.strokeStyle), lw = (ctx.lineWidth || 1) * scl(), p = null;
      for (var i = 0; i < path.length; i++) {
        var q = path[i][1];
        if (path[i][0] === "l" && p) {
          var dx = q[0] - p[0], dy = q[1] - p[1];
          sprite("q", 0, [(p[0] + q[0]) / 2, (p[1] + q[1]) / 2], Math.sqrt(dx * dx + dy * dy), lw, Math.atan2(dy, dx), col);
        }
        p = q;
      }
    };
    ctx.fillRect = function (x, y, w, h) { sprite("q", 0, pt(x + w / 2, y + h / 2), w * scl(), h * scl(), rot(), colour(ctx.fillStyle)); };
    ctx.drawImage = function (img, x, y, w, h) {
      var f = /coin(\d)\.png/.exec(img && img.src || "");
      if (f) sprite("c", +f[1] - 1, pt(x + w / 2, y + h / 2), w * scl(), h * scl(), rot(), "ffffffff");
    };
    ctx.fillText = function (text, x, y) {
      var f = /(\d+)px/.exec(ctx.font || ""), size = f ? +f[1] : 0, row = text === "♪" ? 0 : text === "♫" ? 1 : -1;
      if (row < 0 || size < 14 || size > 22) return;
      // the glyph's 24x26 cell has the text origin at (1, 21)
      sprite("n", size - 14 + row * 9, pt(x + 11, y - 8), 24 * scl(), 26 * scl(), rot(), colour(ctx.fillStyle));
    };
    ctx.clearRect = function () { window.shroomFXNative("P|" + out.join(";")); out = []; };
  }

  // The music notes fx.js writes with fillText: the same glyphs drawn ahead of
  // time (tools-src/wiifx/sprites.py), 14-22px, one column per size.
  var notes = new Image();
  notes.src = "/shroombrew-wiifx/notes.png";
  window.shroomFXCanvas = function (ctx) {
    if (window.shroomFXNative) { recorder(ctx); return; }
    var arc = ctx.arc;
    // fx.js's canvas is width:100% of the screen; this Opera takes 100% of
    // the body (16px narrower) for a fixed element, so give it the pixels.
    try {
      ctx.canvas.style.width = (window.innerWidth || 608) + "px";
      ctx.canvas.style.height = (window.innerHeight || 456) + "px";
    } catch (e) {}
    ctx.arc = function (x, y, r, a0, a1, ccw) { return arc.call(ctx, x, y, r, a0, a1, !!ccw); };
    // Points around the ellipse. (Scaling an arc doesn't work here: this Opera
    // applies the transform when the path is filled, not when it is built.)
    if (!ctx.ellipse) {
      ctx.ellipse = function (x, y, rx, ry, rotation, a0, a1) {
        var n = 24, c = Math.cos(rotation), s = Math.sin(rotation), i, a, px, py;
        for (i = 0; i <= n; i++) {
          a = a0 + (a1 - a0) * i / n;
          px = x + rx * Math.cos(a) * c - ry * Math.sin(a) * s;
          py = y + rx * Math.cos(a) * s + ry * Math.sin(a) * c;
          if (i) ctx.lineTo(px, py); else ctx.moveTo(px, py);
        }
      };
    }
    if (!ctx.fillText) {
      ctx.fillText = function (text, x, y) {
        var m = /(\d+)px/.exec(ctx.font || ""), size = m ? +m[1] : 0;
        var row = text === "♪" ? 0 : text === "♫" ? 1 : -1;
        if (row < 0 || size < 14 || size > 22 || !notes.complete || !notes.width) return;
        ctx.drawImage(notes, (size - 14) * 24, row * 26, 24, 26, x - 1, y - 21, 24, 26);
      };
    }
  };
})();
