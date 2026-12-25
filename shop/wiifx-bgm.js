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
  // This console's connection was too slow for the song a moment ago: the
  // shop's own theme is on the console already and needs no connection.
  if (document.cookie.indexOf("shroombrew_slow=1") !== -1) return;
  // Nov 19 plays every remix in order: the server joins them into one song.
  var choices = tracks.length > 1 ? ["album1119"] : shroomFXTrackChoices();
  if (choices.length > 1 && Math.random() < 0.5) choices = [choices[1], choices[0]];
  var track = null, i;
  for (i = 0; i < choices.length && !track; i++) if (q("M|" + choices[i]) === 1) track = choices[i];
  if (!track) return; // the shop's own music started before (another day's page)

  // Everything lives in this browser's small heap, so a piece is touched as
  // little as possible, and nothing here may stop the music for good: when the
  // browser runs out of memory it drops the running function halfway, so all
  // state is cleared before the work and the clock below notices a request
  // that never came back.
  var rate = q("?F"), busy = false, since = 0, failures = 0, wait = 0, request = null, stopped = false, loaded = false, slow = 0;
  var LOW = 8 * rate;   // below this much music, pieces come before anything else
  var CALM = 4000;      // otherwise a new page loads its pictures first
  var born = new Date().getTime(), quietUntil = born + 15000;
  function now() { return new Date().getTime(); }
  function drop() {
    var x = request;
    request = null;
    busy = false;
    if (x) {
      try { x.onreadystatechange = x.onerror = x.onabort = null; } catch (e) {}
      try { x.abort(); } catch (e) {}
    }
  }
  // A weak connection has to carry the pages first: a piece (59 KB) that isn't
  // there after 3.5 seconds while the page still loads, or two slow ones in a
  // row later on, end the song for an hour. Otherwise the shop ends in 209600
  // (timeout).
  function tooSlow() {
    stopped = true;
    drop();
    try { document.cookie = "shroombrew_slow=1; path=/; max-age=3600; expires=" + new Date(now() + 3600000).toUTCString(); } catch (e) {}
  }
  function fail() {
    drop();
    failures++;
    wait = now() + Math.min(15000, 500 * Math.pow(2, Math.min(failures - 1, 5)));
  }
  // Only the length and the ends are looked at. A copy of the piece or a
  // pattern run over all of it, once a second, fills the browser's small heap
  // until the next page ends in 209592 (out of memory).
  function validBody(t, next, n) {
    var prefix = "A|" + next + "|";
    if (typeof t !== "string" || t.length !== prefix.length + Math.ceil(n * 2 / 3) * 4) return false;
    return t.substring(0, prefix.length) === prefix && /^[A-Za-z0-9+\/=]{8}$/.test(t.substring(t.length - 8));
  }
  function arrived(x, next, n) {
    if (request !== x || x.readyState !== 4) return;
    var ok = false, t = "";
    request = null;
    busy = false;
    try { ok = x.status === 200; if (ok) t = x.responseText; } catch (e) { ok = false; }
    try { x.onreadystatechange = x.onerror = x.onabort = null; } catch (e) {}
    if (ok && validBody(t, next, n)) {
      failures = wait = 0;
      slow = now() - since > 4000 ? slow + 1 : 0;
      q(t);
      if (slow > 1) tooSlow();
      else if (q("?N") - q("?P") < LOW) pump(); // catching up
    } else fail();
  }
  function pump() {
    var time = now(), play, next, room, origin, n, x;
    if (stopped) return;
    if (busy) {
      if (!loaded && time - since > 3500) tooSlow();
      else if (time - since > 12000 || time < since) { slow++; if (slow > 1) tooSlow(); else fail(); }
      return;
    }
    if (time < wait && wait - time < 20000) return;
    next = q("?N");
    play = q("?P");
    room = play + q("?R") - next;
    if (next < 0 || room < rate) return;
    if (time < quietUntil && next - play > LOW) return;
    origin = q("?O");
    if (origin < 0) origin = q("O|" + next);
    if (origin < 0 || origin > 4294967295 || Math.floor(origin) !== origin) { fail(); return; }
    // One second per piece (~59 KB of base64) and the server writes the
    // whole "A|next|..." command (a=), so the page never builds a second
    // copy: large strings piling up in the browser's small heap end a long
    // download with 209592 (out of memory).
    n = Math.min(room, rate);
    busy = true;
    since = time;
    try {
      x = new XMLHttpRequest();
      request = x;
      x.open("GET", "/shroombrew-bgm?t=" + track + "&r=" + rate + "&s=" + (next - origin) + "&n=" + n + "&a=" + next, true);
      x.onreadystatechange = function () { arrived(x, next, n); };
      x.onerror = x.onabort = function () { if (request === x) fail(); };
      x.send(null);
    } catch (e) { fail(); }
  }
  pump();
  setInterval(pump, 700);
  // A second clock, in case the browser gave up on the first one.
  setInterval(pump, 5000);
  if (window.addEventListener) {
    window.addEventListener("load", function () { loaded = true; quietUntil = now() + CALM; }, false);
    window.addEventListener("unload", function () { stopped = true; drop(); }, false);
  }
})();
