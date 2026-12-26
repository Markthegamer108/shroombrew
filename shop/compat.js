// Browser/Wii bridge for the preserved Shop pages. Keep this script ES3-compatible.
// Capture the console's native objects before oss.js can replace them.
var shroomNativeAPI = {
  shop: typeof wiiShop !== 'undefined' ? wiiShop : null,
  ec: typeof ECommerceInterface !== 'undefined' ? ECommerceInterface : null
};
if (typeof window.trace !== 'function') window.trace = function() {};
// A Wii U in Wii mode (vWii) says so; the server hides what cannot run there.
try { if (shroomNativeAPI.shop && new shroomNativeAPI.shop().isCompatibleMode) document.cookie = 'shroombrew_vwii=1; path=/'; } catch (e) {}
// Opera 9.30 has no console, and oss.js's trace() calls console.log. On a console
// every trace() threw, which stopped the connecting page before it ever asked
// the server whether it was registered.
if (typeof window.console === 'undefined') window.console = { log: function() {}, info: function() {}, warn: function() {}, error: function() {} };
// The archived Wii Point Clicker stores its counters through the shell.
if (typeof window.getValue !== 'function') window.getValue = function(key) { try { return window[key]; } catch (e) { return null; } };
if (typeof window.setValue !== 'function') window.setValue = function(key, value) { try { window[key] = value; } catch (e) {} };
if (typeof window.points === 'undefined') window.points = 0;
// Opera 9.30 predates String.includes; buttons.js calls it inside setUnderButtonL,
// and the throw stopped page setup after the first button.
if (typeof String.prototype.includes !== 'function') String.prototype.includes = function(s, from) { return this.indexOf(s, from || 0) !== -1; };
if (typeof String.prototype.startsWith !== 'function') String.prototype.startsWith = function(s, from) { return this.indexOf(s, from || 0) === 0; };
if (typeof Array.prototype.indexOf !== 'function') {
  var shroomArrayIndexOf = function(s, from) {
    var len = this.length >>> 0;
    if (!len) return -1;
    var i = from ? Number(from) : 0;
    if (isNaN(i)) i = 0;
    if (i < 0) i = len + i;
    if (i < 0) i = 0;
    for (; i < len; i++) if (this[i] === s) return i;
    return -1;
  };
  try {
    Object.defineProperty(Array.prototype, 'indexOf', { value: shroomArrayIndexOf, writable: true, configurable: true, enumerable: false });
  } catch (e) { Array.prototype.indexOf = shroomArrayIndexOf; }
}
if (typeof Array.prototype.includes !== 'function') {
  var shroomArrayIncludes = function(s, from) {
    var len = this.length >>> 0;
    if (!len) return false;
    var i = from ? Number(from) : 0;
    if (isNaN(i)) i = 0;
    if (i < 0) i = len + i;
    if (i < 0) i = 0;
    for (; i < len; i++) if (this[i] === s) return true;
    return false;
  };
  try {
    Object.defineProperty(Array.prototype, 'includes', { value: shroomArrayIncludes, writable: true, configurable: true, enumerable: false });
  } catch (e) { Array.prototype.includes = shroomArrayIncludes; }
}
// The archived pages call setCursor, which only the desktop copy of oss.js defines;
// a declaration in oss.js replaces this stub where it exists.
if (typeof window.setCursor !== 'function') window.setCursor = function() {};
if (typeof window.URLSearchParams === 'undefined') {
  window.URLSearchParams = function(search) {
    this.values = {};
    var parts = String(search || '').replace(/^\?/, '').split('&');
    for (var i = 0; i < parts.length; i++) {
      var pair = parts[i].split('=');
      try {
        var key = decodeURIComponent(pair[0]);
        if (typeof this.values['$' + key] === 'undefined') this.values['$' + key] = decodeURIComponent((pair.slice(1).join('=') || '').replace(/\+/g, ' '));
      } catch (e) {}
    }
  };
  window.URLSearchParams.prototype.get = function(key) {
    var value = this.values['$' + key];
    return typeof value === 'undefined' ? null : value;
  };
  window.URLSearchParams.prototype.has = function(key) { return this.get(key) !== null; };
}
var shroomNativeClient = navigator.userAgent.indexOf('Wii Shop Channel/') !== -1 || navigator.userAgent.indexOf('Nintendo Wii') !== -1 || shroomNativeAPI.shop !== null;
var shroomNativeHandle = null;
if (shroomNativeClient && typeof wiiShop !== 'undefined') {
  try { shroomNativeHandle = new wiiShop(); } catch (e) {}
  // The channel's connection watchdog (error 209601) is armed once when the
  // first page has loaded and is cleared by reading .connecting. A page left
  // before the interval below fires never clears it, so read it on every
  // page load as well (the startup page runs this before the watchdog is armed).
  try { if (shroomNativeHandle) { var shroomInitialConnecting = shroomNativeHandle.connecting; } } catch (e) {}
  setInterval(function() { try { if (shroomNativeHandle) { var waiting = shroomNativeHandle.connecting; } } catch(e) {} }, 30000);
}
// The channel paints the widescreen margins itself. Its default wallpaper (0)
// is a blue gradient with two dotted rules that continue each page's own
// rules. W_01 has no rules, so it gets wallpaper 2, the same gradient without
// the dots, as Nintendo's W_01 did. The wallpaper belongs to the channel, not
// the page, so every other page puts the default back first thing; a page that
// wants another one (the manual viewer) still sets it later in initPage.
if (shroomNativeHandle) {
  try {
    if ('setWallpaper' in shroomNativeHandle) shroomNativeHandle.setWallpaper(location.pathname.indexOf('/W_01') !== -1 ? 2 : 0);
  } catch (e) {}
}
// The HOME Menu (with reset and power). The connecting pages switch it off,
// and Nintendo's pages switched it back on in initPageCommon(): off on the
// pages oss.js's isHRPDisablePage() lists (buying, downloading), on
// everywhere else. The captured pages have that call commented out, so after
// the first connecting page the HOME button only showed the "not now" icon
// for the rest of the session. Done here once the page's own onload has run.
// The download steps under /native-ec/ stand in for B_09/B_10: off there.
function shroomHomeMenu() {
  if (!shroomNativeHandle) return;
  try {
    var off;
    if (location.pathname.indexOf('/native-ec/') === 0) off = true;
    else if (typeof isHRPDisablePage === 'function') off = isHRPDisablePage();
    else return;
    if (off) shroomNativeHandle.disableHRP(); else shroomNativeHandle.enableHRP();
  } catch (e) {}
}
if (window.addEventListener) window.addEventListener('load', function() { setTimeout(shroomHomeMenu, 0); }, false);
else if (window.attachEvent) window.attachEvent('onload', function() { setTimeout(shroomHomeMenu, 0); });
// Opera 9.30 has no window.onerror either, so a script error on a console fails
// silently and the page just stops. Report errors from page setup and from the
// shop's operation callbacks (finishOp calls them by name) to the server, where
// the request shows up in the access log. At most 10 per page.
var shroomErrors = 0;
function shroomReportError(where, e) {
  if (!shroomNativeClient || ++shroomErrors > 10) return;
  try {
    var msg = (e && e.message) ? e.message : String(e);
    (new Image()).src = '/device/jserror?p=' + encodeURIComponent(location.pathname) +
      '&f=' + encodeURIComponent(where) + '&m=' + encodeURIComponent(msg.substring(0, 200));
  } catch (e2) {}
}
function shroomGuard(name) {
  var f = window[name];
  if (typeof f !== 'function' || f.shroomGuarded) return;
  var g = function() {
    try { return f.apply(this, arguments); } catch (e) { shroomReportError(name, e); throw e; }
  };
  g.shroomGuarded = true;
  window[name] = g;
}
function shroomGuardPage() {
  if (!shroomNativeClient) return;
  shroomGuard('initPage');
  for (var k in window) {
    try { if (/^on[A-Z]\w*Done$/.test(k)) shroomGuard(k); } catch (e) {}
  }
}
if (document.addEventListener) document.addEventListener('DOMContentLoaded', shroomGuardPage, false);
// Never install the desktop EC shim on a console: the channel provides the
// native ECommerceInterface before the page loads.
if (typeof window.ECommerceInterface === 'undefined' &&
    navigator.userAgent.indexOf('Wii Shop Channel/') === -1 &&
    navigator.userAgent.indexOf('Nintendo Wii') === -1) {
  window.ECommerceInterface = function() {
    var base = (typeof window.ec !== 'undefined' && window.ec) ? window.ec : null;
    if (base) {
      for (var k in base) {
        try { this[k] = base[k]; } catch (e) {}
      }
    }
    this.keys = [];
    this.values = [];
    this.setSessionValue = function(key, value) {
      var i = this.keys.indexOf(key);
      if (i >= 0) this.values[i] = value;
      else { this.keys.push(key); this.values.push(value); }
    };
    this.getSessionValue = function(key) {
      return this.values[this.keys.indexOf(key)];
    };
  };
}
if (typeof window.wiiSound === 'undefined' &&
    navigator.userAgent.indexOf('Wii Shop Channel/') === -1 &&
    navigator.userAgent.indexOf('Nintendo Wii') === -1) {
  window.wiiSound = function() {};
  window.wiiSound.prototype.playSE = function() {};
  window.wiiSound.prototype.playBGM = function() {};
}
// History entries kept by the shell are full URLs, so an absolute address must be
// used as it is; only a bare page name ("B_04.html?p=1") belongs under /oss/serv/.
function shroomResolve(url) {
  if (/^https?:\/\//i.test(url)) return url;
  return url.charAt(0) === '/' ? url : '/oss/serv/' + url;
}
function shroomNavigate(url) {
  if (!url) return;
  if (/^javascript:/i.test(url)) {
    try { window.eval(url.substring(11)); } catch (e) {}
    return;
  }
  if (parent !== window && typeof parent.shroomGoto === 'function') {
    parent.shroomGoto(url);
  } else {
    location.href = shroomResolve(url);
  }
}
function shroomBack() {
  if (parent !== window && parent.hist && parent.hist.length > 1) {
    var previous = parent.hist[parent.hist.length - 2];
    parent.hist.pop(); parent.hist.pop();
    shroomNavigate(previous);
  } else shroomNavigate('/oss/serv/W_03.html');
}
function shroomInstallBridge() {
  if (!window.shroomBridgeTraced) {
    window.shroomBridgeTraced = true;
    // The native Shop ignores input while it is waiting; release it once the page is ready.
    // Connecting pages keep their spinner: they stop it themselves when done.
    var connecting = false;
    try { connecting = typeof isConnectingPage === 'function' && isConnectingPage(); } catch (e) {}
    if (shroomNativeAPI.shop && !connecting) { try { new shroomNativeAPI.shop().endWaiting(); } catch (e) {} }
  }
  // Bracket form: "goto" is reserved in ES3, and using it after a dot stops the console's Opera parsing this file.
  if (typeof window.shroomGoto === 'function') window['goto'] = window.shroomGoto;
  window.showPage = function(url) { shroomNavigate(url); };
  window.showOldPage = window.showPage;
  window.showBack = shroomBack;
  window.showHome = function() { shroomNavigate('/oss/serv/W_03.html'); };
  // Shopping Guide: Nintendo's own Wii Shop Channel manual (showManual of
  // the shop's title). Its Back bar returns to the page it was opened from.
  window.shroomShowGuide = function() {
    try { document.cookie = 'sbManRet=' + encodeURIComponent(location.pathname + location.search) + '; path=/'; } catch (e) {}
    shroomNavigate('/manual?titleId=0001000248414241');
  };
  window.showHelp = window.shroomShowGuide;
  window.showPoints = function() { shroomNavigate('/points'); };
  window.showTransactions = function() { shroomNavigate('/activity'); };
  window.showSettings = function() { shroomNavigate('/settings'); };
  window.showOwnedTitles = function() { shroomNavigate('/downloaded'); };
  window.showWiiMenu = function() {
    if (shroomNativeClient && shroomNativeHandle) {
      try { shroomNativeHandle.returnToMenu(); return; } catch (e) {}
    }
    if (parent !== window) parent.location.href = '/';
    else location.href = '/';
  };
  var help = document.getElementById('helplink');
  if (help) {
    help.href = '/manual?titleId=0001000248414241';
    help.onclick = function() { shroomShowGuide(); return false; };
  }
  var manual = document.getElementById('ManualImageID');
  if (manual) manual.onclick = function(event) {
    if (event) event.cancelBubble=true;
    if (window.event) window.event.cancelBubble=true;
    shroomShowGuide(); return false;
  };
  if (typeof ec !== 'undefined' && ec) {
    try {
      ec.getCachedBalance = function() {
        return typeof shroombrewPoints === 'number' ? shroombrewPoints : 0;
      };
    } catch (e) {}
  }
  if (shroomNativeClient) { try { if (typeof snd !== 'undefined') snd.playBGM(); } catch (e) {} }
  var path = location.pathname;
  if (path.indexOf('/W_03.') !== -1) {
    // The main menu has Wii Menu on the left and Shopping Guide on the right.
    try {
      var underL = document.getElementById('underButtonL'), underR = document.getElementById('underButtonR');
      if (underL && underL.style.display === 'none') setUnderButtonL(true, 'Wii Menu', 'javascript:showWiiMenu()', 'wiiSelectSound()');
      if (underR && underR.style.display === 'none') setUnderButtonR(true, 'Shopping Guide', 'javascript:showHelp()', 'wiiSelectSound()');
    } catch (e) {}
    var links = document.getElementsByTagName('a');
    for (var i = 0; i < links.length; i++) {
      if ((links[i].getAttribute('href') || '').indexOf('platform=Wii') !== -1) {
        links[i].href = '/oss/serv/B_04.html?category=channels';
        links[i].onclick = function() { shroomNavigate(this.href); return false; };
      }
      var target = links[i].getAttribute('href') || '';
      // "javascript:shop.beginWaiting(1);showOwnedTitles()" stops at beginWaiting
      // on the console, so Titles You've Downloaded never opened.
      if (target.indexOf('showOwnedTitles') !== -1) {
        links[i].href = '/downloaded';
        links[i].onclick = function() { shroomNavigate(this.href); return false; };
      }
      // The text "Titles You've Downloaded" sits in a table cell wrapping the anchor.
      // Clicking the cell may not reach the anchor's onclick in Opera 9.30.
      if (links[i].textContent && links[i].textContent.indexOf("Downloaded") !== -1) {
        links[i].href = '/downloaded';
        links[i].onclick = function() { shroomNavigate(this.href); return false; };
      }
    }
  }
}
function shroomSetMusic(enabled) {
  if (shroomNativeClient) {
    try { if (typeof snd !== 'undefined' && snd) {
      if (enabled) snd.playBGM(); else if (snd.stopBGM) snd.stopBGM();
    } } catch (e) {}
    return;
  }
  try {
    var shell = parent === window ? window : parent;
    shell.musicvol = enabled ? 25 : 0;
    shell.setValue('musicvol', shell.musicvol);
    shell.theme1.pause(); shell.theme2.pause();
    if (enabled) {
      shell.shroomAudioUnlocked = true;
      shell.theme2.volume = .25; shell.theme2.loop = true;
      var playing = shell.theme2.play();
      if (playing && playing['catch']) playing['catch'](function() {});
    }
  } catch (e) {}
}
function shroomUnlockAudio() {
  if (shroomNativeClient) return;
  try {
    var shell = parent === window ? window : parent;
    shell.shroomAudioUnlocked = true;
    if (shell.musicvol > 0 && shell.theme1 && shell.theme2 && shell.theme1.paused && shell.theme2.paused) {
      shell.theme2.volume = shell.musicvol / 100;
      shell.theme2.loop = true;
      var playing = shell.theme2.play();
      if (playing && playing['catch']) playing['catch'](function() {});
    }
  } catch (e) {}
}
if (document.addEventListener) document.addEventListener('click', shroomUnlockAudio, false);
if (window.addEventListener) window.addEventListener('load', shroomInstallBridge, false);
else if (window.attachEvent) window.attachEvent('onload', shroomInstallBridge);
setTimeout(shroomInstallBridge, 50);
setTimeout(shroomInstallBridge, 1000);

// ---- Console registration ---------------------------------------------------
// Once per launch the shop client reports which console it is running on, so
// the server can find that console's wallet (points, purchases, friend code)
// and use its System Menu language. Identifiers are POSTed (never put in a
// URL) and the server keeps only a keyed hash. ES3 only.
function shroomRegisterDevice() {
  try {
    if (navigator.userAgent.indexOf('Wii Shop Channel/') === -1 && !shroomNativeAPI.ec) return;
    if (document.cookie.indexOf('shroombrew_reg=1') !== -1) return;
    if (window.shroomRegisterStarted) return;
    window.shroomRegisterStarted = true;
    var Ctor = shroomNativeAPI.ec;
    var ecObj = null;
    try { if (typeof ec !== 'undefined' && ec && ec.getDeviceInfo) ecObj = ec; } catch (e0) {}
    if (!ecObj && Ctor) ecObj = new Ctor();
    if (!ecObj || !ecObj.getDeviceInfo) { return; }
    var i = ecObj.getDeviceInfo();
    // A function expression: ES3 (the console's Opera) rejects declarations inside blocks.
    var f = function (k) { try { var v = i[k]; return (v === null || typeof v === 'undefined') ? '' : String(v); } catch (e1) { return ''; } };
    var body = 'd=' + encodeURIComponent(f('deviceId')) + '&s=' + encodeURIComponent(f('serial')) +
      '&w=' + encodeURIComponent(f('wirelessMACAddr')) + '&b=' + encodeURIComponent(f('bluetoothMACAddr')) +
      '&t=' + encodeURIComponent(f('deviceToken')) + '&a=' + encodeURIComponent(f('accountId')) + '&l=' + encodeURIComponent(f('language')) + '&c=' + encodeURIComponent(f('country')) + '&r=' + encodeURIComponent(f('region'));
    var x = new XMLHttpRequest();
    x.open('POST', '/device/register', true);
    x.setRequestHeader('Content-Type', 'application/x-www-form-urlencoded');
    x.onreadystatechange = function () {
      if (x.readyState !== 4) return;
      // Only mark this launch registered after the server has stored the
      // console->wallet mapping. Navigating away first used to abort the POST
      // and leave the sessions with no wallet cookie.
      if (x.status !== 200 || x.responseText.indexOf('"ok":1') === -1) {
        window.shroomRegisterStarted = false;
        return;
      }
      document.cookie = 'shroombrew_reg=1; path=/'; // session cookie: once per launch
      // The first page of a launch was built before we knew the language; once the
      // server confirms it, redraw this page one time in the right language.
      // Not on the connecting pages: they have a request of the console's own
      // under way, and reloading in the middle of it could leave the channel
      // waiting forever. The page after them is drawn in the right language.
      if (!/\/(CheckRegistered|CheckBalance|Register)\./i.test(location.pathname) &&
          x.responseText.indexOf('"changed":true') !== -1 && document.cookie.indexOf('shroombrew_rl=1') === -1) {
        document.cookie = 'shroombrew_rl=1; path=/';
        location.reload();
        return;
      }
      if (typeof window.shroomAfterRegister === 'function') window.shroomAfterRegister();
    };
    x.send(body);
  } catch (e) {}
}
setTimeout(shroomRegisterDevice, 30);
function shroomEscapeHTML(value) {
  return String(value == null ? '' : value).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;').replace(/'/g, '&#39;');
}
function shroomURLComponent(value) {
  return encodeURIComponent(String(value == null ? '' : value)).replace(/'/g, '%27').replace(/"/g, '%22');
}
function shroomConsoleBanner(i, name, count, img) {
  i = Number(i) || 0;
  var label = shroomEscapeHTML(name);
  var platform = shroomURLComponent(name);
  var image = String(img == null ? '' : img).replace(/[^A-Za-z0-9_]/g, '');
  var total = shroomEscapeHTML(count);
  if (image === 'NOT_FOUND') image = '';
  var logo = image ? '<img src="/oss/oss/ext/attributes/images/platform/Plat_' + image + '_E.gif" width="110" height="52" id="Logo0' + (i + 1) + '" />' : '<span style="display:block;width:110px;height:52px;line-height:52px;text-align:center;font-size:15px;font-weight:bold;color:#34beed;background:#fff;overflow:hidden">' + label + '</span>';
  var row = Math.floor(i / 2);
  var col = i % 2;
  return '<div id="banner0' + (i + 1) + '" style="position:absolute; left:' + (col * 244) + 'px; top:' + (1 + row * 92) + '.0px; width:244px; height:91px; z-index:5;"><img src="/oss/oss/common/images//banner/B_04_halfB_consolebannerE_a.png" width="244" height="91" id="Image0' + (i + 1) + '" /></div><div id="logo0' + (i + 1) + '" style="position:absolute; left:' + (11 + col * 244) + 'px; top:' + (9 + row * 92) + '.0px; width:110px; height:52px; z-index:6;">' + logo + '</div><div id="word0' + (i + 1) + '" style="position:absolute; left:' + (11 + col * 244) + 'px; top:' + (62 + row * 92) + '.0px; width:225px; height:20px; z-index:6; overflow: hidden;"><table width="100%" height="100%"><tr><td align="left" valign="top"><span class="contentsBlack">' + label + '</span></td></tr></table></div><div id="hit0' + (i + 1) + '-01" style="position:absolute; left:' + (122 + col * 244) + 'px; top:' + (25 + row * 92) + '.0px; width:76px; height:16px; z-index:6;"><table width="100%" height="100%"><tr><td align="right" valign="top"><span class="contentsBlack">Titles:</span></td></tr></table></div><div id="hit0' + (i + 1) + '-02" style="position:absolute; left:' + (198 + col * 244) + 'px; top:' + (25 + row * 92) + '.0px; width:31px; height:16px; z-index:6;"><table width="100%" height="100%"><tr><td align="right" valign="top"><span class="contentsBlack">' + total + '</span></td></tr></table></div><div id="spacer0' + (i + 1) + '" style="position:absolute; left:' + (col * 244) + 'px; top:' + (1 + row * 92) + '.0px; width:244px; height:91px; z-index:7;"><a href="javascript:showPage(\'B_04.html?p=1&vc=true&platform=' + platform + '\')"><img src="/oss/oss/common/images//spacer.gif" name="Image0' + (i + 1) + 's" width="244" height="91" border="0" id="Image0' + (i + 1) + 's" onmouseover="MM_swapImage(\'Image0' + (i + 1) + '\',\'\',\'/oss/oss/common/images//banner/B_04_halfB_consolebannerE_b.png\',1);snd.playSE( cSE_Forcus );" onmouseout="MM_swapImgRestore()" onclick="snd.playSE(cSE_Decide);" /></a></div>';
}
// The console's special-day effects (shop/wiifx.js). Browsers get shop/fx.js
// from the preview shell instead. This runs while the page is still being read,
// so document.write adds the script right here.
if (/Nintendo Wii/.test(navigator.userAgent) && !window.shroomFX) document.write('<script type="text/javascript" src="/shroombrew-wiifx.js"><\/script>');
