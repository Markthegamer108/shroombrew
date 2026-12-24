/* Special-day music on the console.
 *
 * shroombrew.org and the web shop play the day's song (shop/fx.js track());
 * the Wii Shop Channel can't play an mp3, so a Shroombrew channel with the
 * music patch (tools-src/channelfx/bgm.c, "?V" answers 3) plays it from a
 * ring buffer this script keeps filled. The song is armed before the page's
 * snd.playBGM() starts the shop's music (compat.js writes this script into
 * the head, initPage runs later), so on those days the channel starts the
 * song instead of its own theme. Every page of the session tops the ring up
 * from /shroombrew-bgm (mono 16-bit PCM, base64); when a page goes, the
 * channel keeps playing what it has and then plays silence until the next
 * page sends more. Ordinary days keep the shop's theme.
 */
(function () {
  if (window.shroomFXMusic) return;
  window.shroomFXMusic = true;
  var S = window.shroomNativeAPI && shroomNativeAPI.shop, shop = null;
  try { if (S) { shop = new S(); if (shop.setWallpaper("?V") !== 3) shop = null; } } catch (e) { shop = null; }
  if (!shop || !window.shroomFXTracks) return;
  function q(s) { try { return shop.setWallpaper(s); } catch (e) { return -1; } }

  var tracks = shroomFXTracks();
  if (!tracks || !tracks.length || tracks.join(",") === "theme1,theme2") return;
  // Nov 19 plays every remix in order: the server joins them into one song.
  var choices = tracks.length > 1 ? ["album1119"] : shroomFXTrackChoices();
  if (choices.length > 1 && Math.random() < 0.5) choices = [choices[1], choices[0]];
  var track = null, i;
  for (i = 0; i < choices.length && !track; i++) if (q("M|" + choices[i]) === 1) track = choices[i];
  if (!track) return; // the shop's own music started before (another day's page)

  var rate = q("?F"), busy = false, failures = 0, request = null, watchdog = null, retryTimer = null, stopped = false;
  function clearWatchdog() {
    if (watchdog !== null) { clearTimeout(watchdog); watchdog = null; }
  }
  function retry() {
    var delay = 500 * Math.pow(2, Math.min(failures - 1, 5));
    if (delay > 15000) delay = 15000;
    if (retryTimer !== null) clearTimeout(retryTimer);
    retryTimer = setTimeout(function () { retryTimer = null; pump(); }, delay);
  }
  function fail(x) {
    if (!busy || request !== x) return;
    busy = false;
    request = null;
    clearWatchdog();
    failures++;
    try { x.onreadystatechange = x.onerror = x.onabort = null; } catch (e) {}
    retry();
  }
  function validBody(t, next, n) {
    var prefix = "A|" + next + "|", data, bytes, i;
    if (typeof t !== "string" || t.substring(0, prefix.length) !== prefix) return false;
    data = t.substring(prefix.length);
    bytes = n * 2;
    if (data.length !== Math.ceil(bytes / 3) * 4) return false;
    if (!/^(?:[A-Za-z0-9+\/]{4})*(?:[A-Za-z0-9+\/]{2}==|[A-Za-z0-9+\/]{3}=)?$/.test(data)) return false;
    return true;
  }
  function pump() {
    if (busy || stopped) return;
    var next = q("?N"), room = q("?P") + q("?R") - next, origin = q("?O"), n, x, done = false;
    if (next < 0 || room < rate) return;
    if (origin < 0) origin = q("O|" + next);
    if (origin < 0 || origin > 4294967295 || Math.floor(origin) !== origin) { failures++; retry(); return; }
    // One second per piece (~59 KB of base64) and the server writes the
    // whole "A|next|..." command (a=), so the page never builds a second
    // copy: large strings piling up in the browser's small heap end a long
    // download with 209592 (out of memory).
    n = Math.min(room, rate);
    busy = true;
    try {
      x = new XMLHttpRequest();
      request = x;
      x.open("GET", "/shroombrew-bgm?t=" + track + "&r=" + rate + "&s=" + (next - origin) + "&n=" + n + "&a=" + next, true);
      x.onreadystatechange = function () {
        if (done || request !== x || x.readyState !== 4) return;
        done = true;
        clearWatchdog();
        if (x.status === 200 && validBody(x.responseText, next, n)) {
          var t = x.responseText;
          busy = false;
          request = null;
          failures = 0;
          q(t);
          t = null;
          pump();
        } else fail(x);
      };
      x.onerror = function () { if (!done) { done = true; fail(x); } };
      x.onabort = function () { if (!done) { done = true; fail(x); } };
      busy = true;
      watchdog = setTimeout(function () {
        if (done || request !== x) return;
        done = true;
        fail(x);
        try { x.abort(); } catch (e) {}
      }, 12000);
      x.send(null);
    } catch (e) { if (x) { done = true; fail(x); } else { busy = false; failures++; retry(); } }
  }
  pump();
  setInterval(pump, 700);
  if (window.addEventListener) window.addEventListener("unload", function () {
    stopped = true;
    if (retryTimer !== null) clearTimeout(retryTimer);
    clearWatchdog();
    if (request) { var old = request; request = null; busy = false; try { old.abort(); } catch (e) {} }
  }, false);
})();
