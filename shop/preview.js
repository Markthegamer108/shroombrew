// For browsers only, on both addresses: sent after compat.js in the same script.
// The rest of the console for visitors without a Wii. The archived pages call
// these while they set themselves up, and one missing function stopped the page
// before its buttons and pictures were drawn. It answers like a registered Wii
// with nothing installed and an empty address book. Anything that would buy,
// move or send something reports "not supported" and never leaves the browser.
var shroomPageEC = typeof window.ec !== 'undefined' ? window.ec : null; // the page's own, with the parental control setting
function shroomPreviewEC(ec) {
  var status = 0;
  // The channel keeps session values for the whole visit, across pages.
  var kept = { isShopManEnabled: 'true' };
  try { var saved = JSON.parse(sessionStorage.getItem('shroomEC') || '{}'); for (var n in saved) kept[n] = saved[n]; } catch (e) {}
  ec.setSessionValue = function(key, value) {
    if (value === null || value === undefined) delete kept[key]; else kept[key] = String(value);
    try { sessionStorage.setItem('shroomEC', JSON.stringify(kept)); } catch (e) {}
  };
  ec.getSessionValue = function(key) {
    if (kept.hasOwnProperty(key)) return kept[key];
    return /^history\.[A-Z]/.test(key) ? '' : undefined; // pages search these without checking them
  };
  function add(name, f) { if (typeof ec[name] !== 'function') ec[name] = f; }
  function progress() {
    return { status: status, errCode: 0, errInfo: '', phase: 2, totalSize: 0, downloadedSize: 0 };
  }
  function answer(names, f) { for (var i = 0; i < names.length; i++) add(names[i], f); }
  answer(['setWebSvcUrls', 'setContentUrls', 'setParameter', 'setRegion', 'setLanguage', 'setCountry',
    'setAge', 'confirmCSS', 'reportCSS', 'cancelOperation'], function() { return 0; });
  answer(['checkDeviceStatus', 'refreshCachedBalance', 'checkRegistration', 'register', 'syncRegistration',
    'syncTickets'], function() { status = 0; return progress(); });
  answer(['purchaseTitle', 'purchaseGiftTitle', 'purchasePoints', 'acceptGiftTitle', 'downloadTitle',
    'transfer', 'unregister'], function() { status = -4002; return progress(); });
  add('getProgress', progress);
  add('getTitleInfo', function() { return -4050; }); // not owned
  answer(['getTitleInfos', 'getTicketInfos', 'getTransactionInfos'], function() {
    return { length: 0, get: function() { return null; } };
  });
  answer(['getWeakToken', 'pubKeyEncrypt', 'getPurchaseInfo'], function() { return ''; });
  add('checkParentalControlPassword', function() { return -4006; });
  add('getCachedBalance', function() {
    if (typeof window.shroombrewPoints === 'number') return window.shroombrewPoints;
    try { return Number(parent.points) || 0; } catch (e) { return 0; }
  });
  add('getDeviceInfo', function() {
    if (shroomPageEC && shroomPageEC.getDeviceInfo) return shroomPageEC.getDeviceInfo();
    return { blockSize: 16384, totalBlocks: 2000, usedBlocks: 0, freeBlocks: 2000, region: 'USA', language: 'en',
      country: 'US', isParentalControlEnabled: false, userAge: 20, netContentRestrictions: 0, isNeedTicketSync: false };
  });
}
if (navigator.userAgent.indexOf('Wii Shop Channel/') === -1 && navigator.userAgent.indexOf('Nintendo Wii') === -1) {
  if (typeof window.wiiNwc24 === 'undefined') window.wiiNwc24 = function() {
    this.sendable = true; this.mailErrNo = 0; this.errMsg = ''; this.myUserId = '';
    this.getFriendNum = function() { return 0; };
    this.getFriendInfo = function() { return ''; };
    this.isBusy = function() { return false; };
    this.dispError = function() {};
    this.sendGiftMailAsync = this.sendReturnMailAsync = function() {};
  };
  if (typeof window.wiiShop === 'undefined') window.wiiShop = function() {
    this.title = 'Wii Shop Channel'; this.menuBtn = 'Wii Menu'; this.retryBtn = 'Try Again';
    this.connecting = 'Connecting. Please wait...';
    this.beginWaiting = this.endWaiting = this.setWallpaper = this.enableHRP = this.disableHRP = this.error =
      this.retry = this.jumpDataMng = this.returnToUpdate = this.closeManual = this.setSCARank = function() {};
    this.returnToMenu = function() { top.location.href = '/'; };
  };
  // The console's keyboard hands back the finished text; the shop frame draws
  // its own and fills in the field that was selected.
  if (typeof window.wiiKeyboard === 'undefined') window.wiiKeyboard = function() {
    this.call = function(type, rows, secret, title) {
      var field = window.event && window.event.target;
      if (!field || typeof field.value !== 'string') field = document.activeElement;
      var draw = window.keyboard || (parent !== window && parent.keyboard);
      if (field && typeof field.value === 'string' && typeof draw === 'function') draw(field, title || '');
      return field && field.value || '';
    };
  };
  if (typeof window.wiiMii === 'undefined') window.wiiMii = function() {
    this.getMiiNum = function() { return 0; };
    this.isValidIcon = function() { return false; };
    this.getMiiName = function() { return ''; };
  };
  if (typeof window.wiiDlTask === 'undefined') window.wiiDlTask = function() {
    this.addDownloadTask = this.deleteDownloadTask = function() { return 0; };
    this.hasDeletedDLTask = function() { return true; };
  };
}
if (navigator.userAgent.indexOf('Wii Shop Channel/') === -1 && navigator.userAgent.indexOf('Nintendo Wii') === -1) {
  window.ECommerceInterface = function() { shroomPreviewEC(this); };
  if (shroomPageEC) shroomPreviewEC(shroomPageEC); // the shop's scripts use this one when the page has it
}
