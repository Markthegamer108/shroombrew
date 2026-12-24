// For browsers only (reference_site.go): the page around the shop frame draws the dotted
// rules out to the edges of a wide window. Its rows ran underneath the frame,
// which cut a dot in half on each side. They now start exactly where the shop
// page's own row of 75 dots (4px to 604px) ends, and only beside rows the page has.
(function () {
  var box = document.getElementById('dots');
  if (!box || typeof window.content_finished_loading !== 'function') return;
  var rows = box.querySelectorAll('.dot');
  box.style.zIndex = 1;
  box.style.pointerEvents = 'none';
  for (var i = 0; i < rows.length; i++) {
    if (rows[i].style.right) rows[i].style.right = '604px'; else rows[i].style.left = '604px';
  }
  function follow(frame) {
    var tops = [];
    try {
      var win = frame.contentWindow, own = win.document.querySelectorAll('.dot');
      for (var i = 0; i < own.length; i++) {
        var r = own[i].getBoundingClientRect(), s = win.getComputedStyle(own[i]), t = Math.round(r.top);
        if (r.height && s.visibility !== 'hidden' && /\S/.test(own[i].textContent) && tops.indexOf(t) < 0) tops.push(t);
      }
    } catch (e) { return; }
    box.style.display = 'block';
    for (var j = 0; j < rows.length; j++) {
      var top = tops[Math.floor(j / 2)];
      rows[j].style.display = top === undefined ? 'none' : 'block';
      if (top !== undefined) rows[j].style.top = top + 'px';
    }
  }
  var loaded = window.content_finished_loading;
  window.content_finished_loading = function (frame) {
    loaded(frame);
    follow(frame);
  };
})();
