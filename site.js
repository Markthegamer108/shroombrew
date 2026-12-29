/* One page for the whole site: index.html holds a <template id="p-NAME"> per
   page and PAGES below starts it. Addresses are /NAME, with options after ?
   (/status?down). Following a link between pages swaps the template in place
   instead of loading a new page, so the music keeps playing. #fxdate=... is a
   preview for shroombrew-fx.js and is left alone. */
(function () {
  function $(id) { return document.getElementById(id); }
  function el(tag, cls, text) {
    var e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined && text !== null) e.textContent = text;
    return e;
  }
  var gamesWaiting = null;
  // games.js (the whole catalog, ~1 MB) is only fetched by the pages that list titles.
  function withGames(cb) {
    if (window.gameslist) return cb();
    if (gamesWaiting) return gamesWaiting.push(cb);
    gamesWaiting = [cb];
    var s = document.createElement("script");
    s.src = App.base + "/oss/serv/games.js";
    s.onload = function () { var w = gamesWaiting; gamesWaiting = null; for (var i = 0; i < w.length; i++) w[i](); };
    document.head.appendChild(s);
  }

  // The shop sets long titles in two lines; lists show them in one.
  function fullTitle(g) { return g.title2 ? g.title1 + " " + g.title2 : g.title1 || ""; }

  var PAGES = {
    index: { title: "i_title", start: function () { importantInfo($("info")); } },

    // The install guide: one step at a time. Buttons with data-go open a step;
    // /install?wii, /install?dolphin, /install?3ds, ... open that platform directly,
    // /install?platform the list of platforms (that is where the old /wad goes).
    install: {
      title: "install_h",
      start: function (params) {
        var steps = { start: 1, backup: 1, platform: 1, wii: 1, vwii: 1, dolphin: 1, "3ds": 1, dsi: 1 };
        var platforms = { wii: 1, vwii: 1, dolphin: 1, "3ds": 1, dsi: 1 };
        function go(step, keepScroll) {
          var all = document.querySelectorAll("#wz .wz-step");
          for (var i = 0; i < all.length; i++) all[i].style.display = all[i].getAttribute("data-step") === step ? "" : "none";
          var href = "/install" + (platforms[step] ? "?" + step : "");
          if (href !== location.pathname + location.search) history.replaceState(null, "", href + location.hash);
          if (!keepScroll) window.scrollTo(0, 0);
        }
        var first = "start";
        // An emulator shares its console's step.
        if (params.azahar) first = "3ds";
        if (params.melonds) first = "dsi";
        for (var p in params) if (steps[p]) first = p;
        go(first, true);
        var wz = $("wz");
        if (wz) wz.addEventListener("click", function (e) {
          var b = e.target && e.target.closest ? e.target.closest("[data-go]") : null;
          if (!b || !steps[b.getAttribute("data-go")]) return;
          e.preventDefault();
          go(b.getAttribute("data-go"));
        });
      }
    },

    cards: {
      title: "k_title",
      start: function () {
        var KEY = "shroombrewCards", NEXT = "shroombrewNextCard", linked = false, self = this;
        function load() { try { return JSON.parse(localStorage.getItem(KEY) || "[]"); } catch (e) { return []; } }
        function save(list) { try { localStorage.setItem(KEY, JSON.stringify(list.slice(0, 25))); } catch (e) {} }
        function remove(code) { save(load().filter(function (c) { return c.code !== code; })); render(); }
        function render() {
          var box = $("cards"); if (!box) return; App.clear(box);
          load().forEach(function (c) {
            var pts = c.points || 1000;
            var d = document.createElement("div"); d.className = "card"; d.setAttribute("data-pts", pts);
            var face = document.createElement("div"); face.className = "face";
            var s = document.createElement("small"); s.textContent = I18N.t("k_card"); face.appendChild(s);
            var p = document.createElement("span"); p.className = "pts"; p.textContent = pts; face.appendChild(p);
            var n = document.createElement("div"); n.className = "num"; n.textContent = c.code; face.appendChild(n);
            d.appendChild(face);
            var body = document.createElement("div"); body.className = "body";
            var row = document.createElement("div"); row.className = "row";
            var cp = document.createElement("button"); cp.textContent = I18N.t("k_copy");
            cp.onclick = function () { App.copyText(c.code.replace(/ /g, ""), function () { cp.textContent = I18N.t("k_copied"); setTimeout(function () { cp.textContent = I18N.t("k_copy"); }, 1500); }); };
            row.appendChild(cp);
            if (linked) {
              var add = document.createElement("button"); add.className = "main"; add.textContent = I18N.t("k_addnow");
              add.onclick = function () {
                add.disabled = true;
                App.call("POST", "cards/redeem", { code: c.code }, function (st, r) {
                  if (st === 200) { App.say(I18N.t("k_added", { n: r.added })); remove(c.code); }
                  else { App.say(App.errText(r), true); if (r.key === "er_card_bad") remove(c.code); else add.disabled = false; }
                });
              };
              row.appendChild(add);
            }
            body.appendChild(row);
            d.appendChild(body); box.appendChild(d);
          });
        }
        function tick() {
          var left = 0, b = $("make");
          if (!b) return;
          try { left = Math.ceil((parseInt(localStorage.getItem(NEXT) || "0", 10) - Date.now()) / 1000); } catch (e) {}
          if (left > 0) { b.disabled = true; $("timer").textContent = I18N.t("k_wait", { n: left }); }
          else { b.disabled = false; $("timer").textContent = ""; }
        }
        function wait(sec) {
          try { localStorage.setItem(NEXT, String(Date.now() + sec * 1000)); } catch (e) {}
          tick();
        }
        $("make").onclick = function () {
          $("make").disabled = true;
          var pts = parseInt($("cardValue").value, 10) || 1000;
          App.call("POST", "cards/generate", { points: pts }, function (st, d) {
            if (st === 200) {
              var list = load(); list.unshift({ code: d.code, points: d.points || pts, at: Date.now() }); save(list);
              render(); $("msg").className = ""; // the new card itself is the result
              wait(d.cooldown || 15);
            } else {
              App.say(App.errText(d), true);
              wait(st === 429 ? Math.min(d.retryAfter || 15, 3600) : 5);
            }
          });
        };
        App.call("GET", "me", null, function (st, d) {
          linked = st === 200 && d.linked;
          if ($("linkhint")) $("linkhint").style.display = linked ? "none" : "block";
          render();
        });
        render(); tick();
        self.timer = setInterval(tick, 500);
        I18N.onChange = render;
      },
      stop: function () { clearInterval(this.timer); }
    },

    link: {
      title: "lk_title",
      start: function () {
        function show(linked) { $("form").style.display = linked ? "none" : "block"; $("done").style.display = linked ? "block" : "none"; }
        $("go").onclick = function () {
          $("go").disabled = true;
          App.call("POST", "link", { code: $("code").value }, function (st, d) {
            if (!$("go")) return;
            $("go").disabled = false;
            if (st === 200) { App.say(I18N.t("lk_ok")); $("code").value = ""; show(true); }
            else App.say(App.errText(d), true);
          });
        };
        $("code").onkeydown = function (e) { if (e.keyCode === 13) $("go").onclick(); };
        $("out").onclick = function () { App.call("POST", "unlink", {}, function () { $("msg").className = ""; if ($("form")) show(false); }); };
        App.call("GET", "me", null, function (st, d) { if ($("form")) show(st === 200 && d.linked); });
      }
    },

    friends: {
      title: "f_title",
      start: function (params) {
        var data = null;
        function btn(label, fn) { var b = document.createElement("button"); b.className = "sm"; b.textContent = label; b.onclick = fn; b.style.marginRight = "6px"; return b; }
        function giftRow(g, incoming) {
          var p = document.createElement("p");
          var s = document.createElement("b"); s.textContent = g.name; p.appendChild(s);
          p.appendChild(document.createTextNode(" (" + g.price + ") " + I18N.t(incoming ? "f_from" : "f_to") + " " + g.other + (g.message ? ' - "' + g.message + '" ' : " ")));
          p.appendChild(document.createElement("br"));
          var act = function (action) { return function () { App.call("POST", "gift/" + action, { id: g.id }, function (st, d) { if (st === 200) load(); else App.say(App.errText(d), true); }); }; };
          if (incoming) { p.appendChild(btn(I18N.t("f_accept"), act("accept"))); p.appendChild(btn(I18N.t("f_decline"), act("decline"))); }
          else p.appendChild(btn(I18N.t("f_cancel"), act("cancel")));
          return p;
        }
        function empty(el, key) { var e = document.createElement("p"); e.className = "muted"; e.textContent = I18N.t(key); el.appendChild(e); }
        function render() {
          if (!data || !$("code")) return;
          $("code").textContent = data.code;
          $("tier").textContent = data.tier || I18N.t("f_none");
          $("refs").textContent = data.referrals;
          $("points").textContent = data.points;
          $("redeemBox").style.display = data.referred ? "none" : "block";
          var inc = $("incoming"), out = $("outgoing"), up = $("updates");
          App.clear(inc); App.clear(out); App.clear(up);
          if (!data.incoming.length) empty(inc, "f_nogifts");
          data.incoming.forEach(function (g) { inc.appendChild(giftRow(g, true)); });
          if (!data.outgoing.length) empty(out, "f_nogifts");
          data.outgoing.forEach(function (g) { out.appendChild(giftRow(g, false)); });
          if (!data.updates.length) empty(up, "f_noupdates");
          data.updates.forEach(function (u) {
            var p = document.createElement("p"); p.appendChild(document.createTextNode(u.name + " (v" + u.installed + " → v" + u.latest + ") "));
            var a = document.createElement("a"); a.href = App.base + "/download/" + encodeURIComponent(u.slug); a.textContent = I18N.t("f_update_btn"); p.appendChild(a); up.appendChild(p);
          });
        }
        function load() {
          App.call("GET", "me", null, function (st, d) {
            if (!$("main")) return;
            if (st === 200 && d.linked) { $("needlink").style.display = "none"; $("main").style.display = "block"; data = d; render(); }
            else { $("main").style.display = "none"; $("needlink").style.display = "block"; }
          });
        }
        function fillApps() {
          var sel = $("gapp"); if (!sel) return; App.clear(sel);
          var o = document.createElement("option"); o.value = ""; o.textContent = I18N.t("f_choose"); sel.appendChild(o);
          var list = (window.gameslist || []).filter(function (g) { return g.id && g.link && g.link.indexOf("/download/") === 0; }).sort(function (a, b) { return fullTitle(a).localeCompare(fullTitle(b)); });
          list.forEach(function (g) { var op = document.createElement("option"); op.value = g.link.slice(10); op.textContent = fullTitle(g); sel.appendChild(op); });
          if (params.gift) sel.value = params.gift;
        }
        $("copy").onclick = function () { App.copyText($("code").textContent, function () { $("copy").textContent = I18N.t("f_copied"); setTimeout(function () { if ($("copy")) $("copy").textContent = I18N.t("f_copy"); }, 1500); }); };
        $("redeem").onclick = function () {
          App.call("POST", "referral", { code: $("rcode").value }, function (st, d) {
            if (st === 200) { App.say(I18N.t("f_done", { n: d.reward })); load(); } else App.say(App.errText(d), true);
          });
        };
        $("gsend").onclick = function () {
          App.call("POST", "gift/send", { to: $("gcode").value, slug: $("gapp").value, message: $("gmsg").value }, function (st, d) {
            if (st === 200) { App.say(I18N.t("f_sent")); $("gmsg").value = ""; load(); } else App.say(App.errText(d), true);
          });
        };
        fillApps(); load();
        withGames(fillApps);
        I18N.onChange = function () { fillApps(); render(); };
      }
    },

    history: {
      title: "h_title",
      start: function () {
        var hist = [];
        function label(r) { var s = I18N.t("h_" + r.reason); return s === "h_" + r.reason ? r.reason : s; }
        function render() {
          var body = $("rows"); if (!body) return; App.clear(body);
          $("empty").style.display = hist.length ? "none" : "block";
          hist.forEach(function (r) {
            var tr = document.createElement("tr"), a = document.createElement("td"), b = document.createElement("td"), c = document.createElement("td"), d = document.createElement("td");
            a.textContent = new Date(r.at).toLocaleString();
            b.textContent = label(r) + (r.ref && r.reason !== "card" && r.reason !== "referral_bonus" ? " (" + r.ref + ")" : "");
            c.textContent = (r.delta > 0 ? "+" : "") + r.delta; c.className = r.delta > 0 ? "ok" : "bad";
            d.textContent = r.balance;
            tr.appendChild(a); tr.appendChild(b); tr.appendChild(c); tr.appendChild(d); body.appendChild(tr);
          });
        }
        App.needLink(function (me) {
          if (!$("main")) return;
          $("main").style.display = "block"; $("points").textContent = me.points;
          App.call("GET", "history", null, function (st, d) { if (st === 200) { hist = d.history || []; render(); } else App.say(App.errText(d), true); });
        }, function () { if ($("needlink")) $("needlink").style.display = "block"; });
        I18N.onChange = render;
      }
    },

    titles: {
      title: "t_title",
      start: function () {
        var G = [], STEP = 300, shown = STEP, gs = $("genre"), LICENSED = { "Virtual Console": 1, WiiWare: 1, DLC: 1, Channels: 1, Flash: 1 };
        function norm(s) { return String(s || "").toLowerCase().replace(/[^a-z0-9]/g, ""); }
        function mb(b) { return b ? (b / 1048576 < 1 ? (b / 1024).toFixed(0) + " KB" : (b / 1048576).toFixed(1) + " MB") : ""; }
        function slugOf(g) { return g.link && g.link.indexOf("/download/") === 0 ? g.link.slice(10) : ""; }
        // Licensed titles carry their shop section in genre and the real genre in
        // displayGenre; homebrew uses genre for its own category (games, utilities...).
        function sectionOf(g) { return LICENSED[g.genre] ? g.genre : "Homebrew"; }
        function genreOf(g) { var d = LICENSED[g.genre] ? g.displayGenre : g.genre; return d ? d.charAt(0).toUpperCase() + d.slice(1) : ""; }
        // "Puzzle, Adventure" counts as both genres.
        function genresOf(g) { return genreOf(g).split(/\s*[,\/]\s*/); }
        function fillGenres() {
          var se = $("section").value, keep = gs.value, seen = {}, names = [];
          while (gs.options.length > 1) gs.removeChild(gs.options[1]);
          G.forEach(function (g) {
            if (se && sectionOf(g) !== se) return;
            genresOf(g).forEach(function (n) { if (n && !seen[n]) { seen[n] = 1; names.push(n); } });
          });
          names.sort().forEach(function (v) { var e = document.createElement("option"); e.value = v; e.textContent = v; gs.appendChild(e); });
          gs.value = seen[keep] ? keep : "";
        }
        function render() {
          if (!$("q")) return;
          var q = norm($("q").value), se = $("section").value, ge = gs.value, s = $("sort").value;
          var L = G.filter(function (g) {
            if (se && sectionOf(g) !== se) return false;
            if (ge && genresOf(g).indexOf(ge) < 0) return false;
            return !q || norm(fullTitle(g) + g.publisher + g.console + genreOf(g) + g.description).indexOf(q) > -1;
          });
          L.sort(function (a, b) {
            if (s === "new") return (b.releaseUnix || 0) - (a.releaseUnix || 0);
            if (s === "old") return (a.releaseUnix || 0) - (b.releaseUnix || 0);
            if (s === "small") return (a.size || 0) - (b.size || 0);
            if (s === "big") return (b.size || 0) - (a.size || 0);
            return fullTitle(a).localeCompare(fullTitle(b));
          });
          var tb = document.querySelector("#t tbody"); tb.innerHTML = "";
          L.slice(0, shown).forEach(function (g) {
            var tr = document.createElement("tr");
            [fullTitle(g), g.console, genreOf(g), g.publisher, g.points == null ? "" : String(g.points), g.date, mb(g.size)].forEach(function (v) { var td = document.createElement("td"); td.textContent = v || ""; tr.appendChild(td); });
            var td = document.createElement("td");
            if (g.link) {
              var a = document.createElement("a"); a.href = (g.link.charAt(0) === "/" ? App.base : "") + g.link; a.textContent = I18N.t("t_download"); td.appendChild(a);
              var sl = slugOf(g);
              if (sl) { td.appendChild(document.createTextNode(" | ")); var b = document.createElement("a"); b.href = Route.href("friends", "gift=" + encodeURIComponent(sl)); b.textContent = I18N.t("t_gift"); td.appendChild(b); }
            }
            tr.appendChild(td); tb.appendChild(tr);
          });
          $("count").textContent = I18N.t("t_count", { n: L.length });
          var m = $("more"); App.clear(m);
          if (L.length > shown) {
            m.appendChild(document.createTextNode(I18N.t("t_more", { n: shown }) + " "));
            var moreBtn = el("button", "btn", I18N.t("t_show_more"));
            moreBtn.type = "button";
            moreBtn.addEventListener("click", function () { shown += STEP; render(); });
            m.appendChild(moreBtn);
          }
        }
        function resetRender() { shown = STEP; render(); }
        $("q").addEventListener("input", resetRender);
        $("section").addEventListener("change", function () { shown = STEP; fillGenres(); render(); });
        gs.addEventListener("change", resetRender);
        $("sort").addEventListener("change", resetRender);
        $("q").focus();
        withGames(function () {
          if (!$("genre")) return;
          G = window.gameslist.filter(function (g) { return g.id; });
          fillGenres();
          render();
        });
        I18N.onChange = render;
      }
    },

    support: {
      title: "s_title",
      start: function () {
        var SPECIFIC = { 204034: 1, 204035: 1, 204036: 1, 204058: 1, 201022: 1, 205100: 1, 205502: 1, 205151: 1, 205958: 1, 209600: 1, 209601: 1, 209557: 1, 109139: 1, 51330: 1, 51331: 1 };
        var last = null, sb = null, sbLang = "";
        // Shroombrew's own codes (lang/codes-xx.json): which of Nintendo's numbers each stands for, and its text.
        function sbFor(n) {
          for (var i = 0; sb && i < sb.rules.length; i += 3) if (n >= sb.rules[i + 1] && n <= sb.rules[i + 2]) return String(sb.rules[i]);
          return "";
        }
        function loadCodes(lang) {
          var x = new XMLHttpRequest();
          x.open("GET", "/lang/codes-" + lang + ".json", true);
          x.onreadystatechange = function () {
            if (x.readyState !== 4) return;
            var d = null;
            try { d = x.status === 200 ? JSON.parse(x.responseText) : null; } catch (e) {}
            if (!d) { if (lang !== "en") loadCodes("en"); return; }
            sb = d;
            list();
            show();
          };
          x.send();
        }
        function list() {
          var dl = $("codes") && $("codes").querySelector("dl");
          if (!dl) return;
          dl.innerHTML = "";
          Object.keys(sb.text).forEach(function (c) {
            var t = document.createElement("dt"), d = document.createElement("dd");
            t.textContent = "SB-" + c; d.textContent = sb.text[c];
            dl.appendChild(t); dl.appendChild(d);
          });
        }
        function explain(c) {
          var n = parseInt(c, 10), own = /^\d{3}$/.test(c) ? c : sbFor(n), more = "";
          if (/^\d{3}$/.test(c)) return sb && sb.text[c] ? ["bad", sb.text[c], "SB-" + c] : ["muted", I18N.t("e_unknown"), "SB-" + c];
          if (SPECIFIC[n]) more = I18N.t("e_" + n);
          else if (n >= 204700 && n <= 204800) more = I18N.t("e_http", { n: n - 204300 });
          else if (own) more = sb.text[own];
          else if (n >= 205000 && n <= 205999) more = I18N.t("e_backend");
          if (more) return ["bad", more, own ? "SB-" + own + " (" + c + ")" : c];
          return ["muted", I18N.t("e_unknown"), c];
        }
        function show() {
          if (last === null || !$("res")) return;
          var e = explain(last), b = document.createElement("b"), s = document.createElement("span");
          b.textContent = e[2]; s.className = e[0]; s.textContent = e[1];
          var r = $("res"); r.innerHTML = ""; r.appendChild(b); r.appendChild(document.createTextNode(": ")); r.appendChild(s);
        }
        function redraw() {
          if (sbLang !== I18N.lang()) { sbLang = I18N.lang(); loadCodes(sbLang); }
          show();
        }
        $("go").onclick = function () { var c = $("code").value.replace(/\(.*/, "").replace(/\D/g, ""); if (!c) { last = null; $("res").innerHTML = ""; return; } last = c; show(); };
        $("code").onkeydown = function (e) { if (e.keyCode === 13) $("go").onclick(); };
        redraw();
        $("clean").onclick = function () {
          var v = $("card").value.replace(/[^A-Za-z0-9]/g, "");
          $("cardout").textContent = v.length === 16 ? v : I18N.t("s_card_err", { n: v.length });
        };
        I18N.onChange = redraw;
      }
    },

    // The privacy notice (GDPR Art. 13): one whole text per language instead of
    // strings. English is in the page, the others are lang/privacy-xx.html;
    // English is shown if that file is missing.
    privacy: {
      title: "pv_title",
      start: function () {
        var view = $("view"), self = this;
        function english() {
          App.clear(view);
          view.appendChild(document.importNode($("p-privacy").content, true));
        }
        function draw() {
          var lang = I18N.lang();
          if (lang === "en") return english();
          App.clear(view);
          var x = new XMLHttpRequest();
          App.busy(1);
          x.open("GET", "/lang/privacy-" + lang + ".html", true);
          x.onreadystatechange = function () {
            if (x.readyState !== 4) return;
            App.busy(-1);
            if (current !== self || I18N.lang() !== lang) return;
            if (x.status === 200) view.innerHTML = x.responseText; else english();
          };
          x.send();
        }
        draw();
        I18N.onChange = draw;
      }
    },

    status: {
      title: "st_title",
      // The same data as Alphonse's /status: the uptime monitor on the shop
      // server, checked every minute. /status?down shows what an outage looks like.
      start: function (params) {
        var self = this, sim = !!params.down, data = null, failed = false, pending = null;
        var RANK = { operational: 0, under_maintenance: 0, degraded_performance: 1, partial_outage: 2, major_outage: 3 };
        function T(k, v) { return I18N.t(k, v); }
        function day(date) { return date.toLocaleDateString(I18N.lang(), { year: "numeric", month: "short", day: "numeric" }); }
        function time(seconds) { return new Date(seconds * 1000).toLocaleTimeString(I18N.lang(), { hour: "2-digit", minute: "2-digit" }); }
        function num(value, digits) { return Number(value).toLocaleString(I18N.lang(), { minimumFractionDigits: digits, maximumFractionDigits: 2 }); }
        function state(name) { return el("span", "st-state st-c-" + name, T("st_c_" + name)); }

        // The monitor writes its names and reports in English. A language file
        // can translate them (st_g_, st_n_, st_h_, st_i_, st_b_, st_w_, see
        // de.json); anything without a translation is shown as it came.
        function said(key, original, vars) { var s = T(key, vars); return s === key ? original : s; }
        function compName(id, original) { return said("st_n_" + id, original); }
        function why(detail) {
          var m;
          if (!detail) return "";
          if (/no port answers/.test(detail)) detail = said("st_w_ports", detail);
          else if (/refused/i.test(detail)) detail = said("st_w_refused", detail);
          else if (/timed out/i.test(detail)) detail = said("st_w_timeout", detail);
          else if ((m = /^slow \((\d+) ms\)$/.exec(detail))) detail = said("st_w_slow", detail, { n: m[1] });
          else if (detail === "no answer") detail = said("st_w_answer", detail);
          else if (detail === "unexpected response") detail = said("st_w_unexpected", detail);
          else if (/different address/.test(detail)) detail = said("st_w_address", detail);
          else if (/connection closed/.test(detail)) detail = said("st_w_closed", detail);
          return " (" + detail + ")";
        }
        function incTitle(inc) {
          var m = /^(.*) (outage|partly unavailable|slow)$/.exec(inc.name);
          if (!m) return inc.name;
          var key = { outage: "st_i_down", "partly unavailable": "st_i_partial", slow: "st_i_slow" }[m[2]];
          return said(key, inc.name, { name: compName(inc.component, m[1]) });
        }
        function incText(inc, body) {
          var m = /^Automatic monitoring noticed that (.*) (is not responding|is partly unavailable|is running slowly)(?: \((.*)\))?\. (?:We are|M is) looking into it\.$/.exec(body);
          if (m) {
            var key = { "is not responding": "st_b_down", "is partly unavailable": "st_b_partial", "is running slowly": "st_b_slow" }[m[2]];
            return said(key, body, { name: compName(inc.component, m[1]), why: why(m[3]) });
          }
          m = /^(.*) is working normally again\.$/.exec(body);
          return m ? said("st_b_ok", body, { name: compName(inc.component, m[1]) }) : body;
        }

        function component(c) {
          var status = sim ? "major_outage" : c.status, row = el("div", "st-comp"), top = el("div", "st-ctop");
          var name = el("span", "st-cname", compName(c.id, c.name));
          if (c.description) name.title = said("st_h_" + c.id, c.description);
          top.appendChild(name);
          top.appendChild(state(status));
          row.appendChild(top);
          var bars = el("div", "st-bars");
          for (var i = 0; i < c.days.length; i++) {
            var d = c.days[i], bar = el("span", "st-day st-d-" + (sim && i === c.days.length - 1 ? "outage" : d.status));
            bar.title = day(new Date(d.date + "T12:00:00")) + " · " +
              (d.status === "nodata" ? T("st_nodata") : T("st_dayup", { n: num(d.uptime, 0) }));
            bars.appendChild(bar);
          }
          row.appendChild(bars);
          var legend = el("div", "st-legend");
          var ago = el("span", "st-ago", "");
          ago.setAttribute("data-d90", T("st_ago", { n: 90 }));
          ago.setAttribute("data-d60", T("st_ago", { n: 60 }));
          ago.setAttribute("data-d30", T("st_ago", { n: 30 }));
          legend.appendChild(ago);
          legend.appendChild(el("span", "st-up", c.uptime_90d === null ? T("st_nodata") : T("st_uptime", { n: num(c.uptime_90d, 2) })));
          legend.appendChild(el("span", null, T("st_today")));
          row.appendChild(legend);
          return row;
        }

        function incidents(root) {
          root.appendChild(el("h2", "st-past", T("st_past")));
          var list = data.incidents || [], today = new Date();
          for (var i = 0; i < 15; i++) {
            var when = new Date(today.getFullYear(), today.getMonth(), today.getDate() - i), box = el("div", "st-pday");
            box.appendChild(el("h3", null, day(when)));
            var found = list.filter(function (inc) { return new Date(inc.created * 1000).toDateString() === when.toDateString(); });
            if (!found.length) box.appendChild(el("p", "muted", T(i === 0 ? "st_none_today" : "st_none")));
            found.forEach(function (inc) {
              var item = el("div", "st-inc st-i-" + inc.impact);
              item.appendChild(el("div", "st-iname", incTitle(inc)));
              (inc.updates || []).forEach(function (u) {
                var line = el("p", "st-upd");
                line.appendChild(el("b", null, T("st_u_" + u.status)));
                line.appendChild(document.createTextNode(" - " + incText(inc, u.body) + " "));
                line.appendChild(el("small", "muted", time(u.at)));
                item.appendChild(line);
              });
              box.appendChild(item);
            });
            root.appendChild(box);
          }
        }

        function render() {
          var root = $("st");
          if (!root) return;
          App.clear(root);
          if (!data) {
            root.appendChild(el("div", "st-banner " + (failed ? "st-critical" : "st-wait"), T(failed ? "st_unreach" : "st_checking")));
            if (failed) root.appendChild(el("p", "muted", T("st_unreach_p")));
            return;
          }
          var indicator = sim ? "critical" : data.status.indicator;
          root.appendChild(el("div", "st-banner st-" + indicator, T(sim ? "st_sim_banner" : "st_ind_" + indicator)));
          (data.notices || []).forEach(function (n) {
            if (!n.title) return;
            var box = el("div", "st-notice");
            box.appendChild(el("b", null, n.title));
            if (n.body) box.appendChild(el("p", null, n.body));
            root.appendChild(box);
          });
          data.groups.forEach(function (g) {
            var box = el("div", "st-group"), head = el("button", "st-ghead"), worst = "operational";
            head.type = "button";
            g.components.forEach(function (c) { if (RANK[c.status] > RANK[worst]) worst = c.status; });
            head.appendChild(el("span", "st-gname", said("st_g_" + g.name.toLowerCase().replace(/[^a-z]/g, ""), g.name)));
            head.appendChild(state(sim ? "major_outage" : worst));
            head.onclick = function () { box.className = /closed/.test(box.className) ? "st-group" : "st-group closed"; };
            box.appendChild(head);
            var list = el("div", "st-comps");
            g.components.forEach(function (c) { list.appendChild(component(c)); });
            box.appendChild(list);
            root.appendChild(box);
          });
          incidents(root);
          var help = el("p", "st-foot"), toSupport = el("a", null, T("st_help"));
          toSupport.href = Route.href("support");
          help.appendChild(toSupport);
          root.appendChild(help);
          var foot = el("p", "muted", T("st_updated", { time: time(data.page.updated) }) + " ");
          var demo = el("a", null, T(sim ? "st_sim_off" : "st_sim_on"));
          demo.href = Route.href("status", sim ? "" : "down");
          foot.appendChild(demo);
          root.appendChild(foot);
        }

        function load() {
          if (pending) pending.abort();
          var x = new XMLHttpRequest();
          pending = x;
          App.busy(1);
          x.open("GET", (App.base || "") + "/status.json", true);
          x.timeout = 10000;
          x.onreadystatechange = function () {
            if (x.readyState !== 4) return;
            App.busy(-1);
            if (pending !== x) return;
            pending = null;
            var d = null;
            try { if (x.status === 200) d = JSON.parse(x.responseText); } catch (e) {}
            if (d && d.groups) data = d;
            failed = !d;
            render();
          };
          x.send();
        }
        self.timer = setInterval(function () { if (!document.hidden) load(); }, 60000);
        self.visible = function () { if (!document.hidden) load(); };
        document.addEventListener("visibilitychange", self.visible);
        self.abort = function () { if (pending) { var x = pending; pending = null; x.abort(); } };
        render();
        load();
        I18N.onChange = render;
      },
      stop: function () {
        clearInterval(this.timer);
        document.removeEventListener("visibilitychange", this.visible);
        this.abort();
      }
    }
  };

  // ---- Important Info -------------------------------------------------------
  // The box from the Wii Shop Channel's start page. news.json lists updates,
  // newest first; anything from the last 7 days wears the shop's NEW badge.
  // The shop's welcome is always the last row, as on the shop.
  var INFO_SHOWN = 4;
  function pick(value) {
    if (value && typeof value === "object") return value[I18N.lang()] || value.en || "";
    return value || "";
  }
  function importantInfo(root) {
    if (!root) return;
    var x = new XMLHttpRequest();
    App.busy(1);
    x.open("GET", "/news.json", true);
    x.onreadystatechange = function () {
      if (x.readyState !== 4) return;
      App.busy(-1);
      var list = [];
      try { if (x.status === 200) list = JSON.parse(x.responseText); } catch (e) {}
      if (document.body.contains(root)) draw(root, list);
    };
    x.send();
  }
  function draw(root, list) {
    var all = false, older = null;
    function render() {
      App.clear(root);
      root.className = "ii";
      root.appendChild(el("div", "ii-head", I18N.t("ii_title")));
      var ul = el("ul", "ii-list");
      function add(title, text, when, isNew, link) {
        var li = el("li"), row = el("button", "ii-row"), badge = el("span", "ii-n"), body = el("div", "ii-body");
        row.type = "button";
        if (isNew) {
          var gif = el("img");
          gif.src = App.base + "/oss/oss/common/images/banner/NEW_en.gif";
          gif.alt = I18N.t("ii_new");
          badge.appendChild(gif);
        }
        row.appendChild(badge);
        row.appendChild(el("span", "ii-title", title));
        if (when) body.appendChild(el("span", "ii-when", when.toLocaleDateString(I18N.lang(), { year: "numeric", month: "long", day: "numeric" })));
        body.appendChild(document.createTextNode(text));
        if (link) {
          var more = el("a", null, " " + I18N.t("ii_more"));
          more.href = link;
          body.appendChild(more);
        }
        row.setAttribute("aria-expanded", "false");
        row.onclick = function () {
          var open = li.className !== "open";
          li.className = open ? "open" : "";
          row.setAttribute("aria-expanded", open ? "true" : "false");
        };
        li.appendChild(row);
        li.appendChild(body);
        ul.appendChild(li);
      }
      list.forEach(function (item, i) {
        if (!all && i >= INFO_SHOWN) return;
        var when = new Date(item.date + "T00:00:00"), age = (new Date().getTime() - when.getTime()) / 86400000;
        add(pick(item.title), pick(item.body), when, age < 7 && age > -1, item.link);
      });
      // The shop's W_02 for its welcome line: the same three texts.
      add(I18N.t("w_news_1"), I18N.t("w_news_2") + " " + I18N.t("n_body"), null, false, null);
      root.appendChild(ul);
      if (list.length > INFO_SHOWN) {
        if (!older) {
          older = el("button", "ii-older");
          older.type = "button";
          older.onclick = function () { all = !all; render(); };
          root.parentNode.insertBefore(older, root.nextSibling);
        }
        older.textContent = I18N.t(all ? "ii_fewer" : "ii_older");
      }
    }
    render();
    I18N.onChange = render;
  }

  // ---- Wii sounds ------------------------------------------------------------
  // The shop's "decide" sound on every button and link. The gear menu can turn
  // it off (stored as sbSounds).
  var decide = null;
  function soundsOn() { try { return localStorage.getItem("sbSounds") !== "0"; } catch (e) { return true; } }
  document.addEventListener("click", function (e) {
    var t = e.target && e.target.closest ? e.target.closest("a[href],button,.btn,summary,label") : null;
    if (!t || t.disabled || !soundsOn()) return;
    if (!decide) {
      decide = new Audio((App.base || "") + "/snd/decide.mp3");
      decide.volume = 0.5;
    }
    try {
      decide.currentTime = 0;
      var p = decide.play();
      if (p && p["catch"]) p["catch"](function () {});
    } catch (err) {}
  }, true);

  // ---- addresses ---------------------------------------------------------------
  var Route = window.ShroomRoute = {
    href: function (name, query) { return "/" + name + (query ? "?" + query : ""); }
  };
  function fxHash() { return /^#fxdate=/.test(location.hash) ? location.hash : ""; }
  function address() {
    var name = location.pathname.replace(/^\/+|\/+$|\.html$/g, "") || "index", params = {};
    var parts = location.search.replace(/^\?/, "").split("&");
    for (var i = 0; i < parts.length; i++) {
      if (!parts[i]) continue;
      var kv = parts[i].split("=");
      params[decodeURIComponent(kv[0])] = kv.length > 1 ? decodeURIComponent(kv[1]) : "1";
    }
    return { name: name, params: params };
  }

  var current = null;
  // Also called when the language changes (i18n.js apply).
  function docTitle() {
    if (current) document.title = "Shroombrew - " + I18N.t(current === PAGES.index ? "i_doc" : current.title);
  }
  I18N.onApply = docTitle;
  function route() {
    var here = address(), name = here.name, params = here.params;
    // Unknown names (or a bare #fxdate=... preview) show the start page.
    if (!PAGES[name] || !$("p-" + name)) name = "index";
    if (current && current.stop) current.stop();
    I18N.onChange = null;
    current = PAGES[name];
    var view = $("view");
    App.clear(view);
    view.appendChild(document.importNode($("p-" + name).content, true));
    $("nav").setAttribute("data-page", name);
    // the title sheet's eight columns get a wider page (style.css .wrap.wide)
    var wrap = document.querySelector(".wrap");
    if (wrap) wrap.className = name === "titles" ? "wrap wide" : "wrap";
    $("title").setAttribute("data-i18n", current.title);
    $("msg").className = "";
    I18N.refresh();
    docTitle();
    if (current.start) current.start(params);
    window.scrollTo(0, 0);
  }
  function follow(e) {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
    var a = e.target && e.target.closest ? e.target.closest("a[href]") : null;
    if (!a || a.target || a.hasAttribute("download")) return;
    var href = a.getAttribute("href"), m = /^\/([a-z]*)(\?[^#]*)?$/.exec(href);
    if (!m || !PAGES[m[1] || "index"]) return;
    e.preventDefault();
    if (href !== location.pathname + location.search) history.pushState(null, "", href + fxHash());
    route();
  }
  function boot() {
    // Old addresses: #cards and #status&down become /cards and /status?down,
    // the old status.html#down becomes /status?down, cards.html becomes /cards.
    var old = /^#([a-z]+)((?:&[^#]*)?)$/.exec(location.hash);
    if (old && old[1] === "wad") history.replaceState(null, "", "/install?platform");
    else if (old && PAGES[old[1]]) history.replaceState(null, "", "/" + old[1] + (old[2] ? "?" + old[2].slice(1) : ""));
    else if (old && old[1] === "down" && address().name === "status") history.replaceState(null, "", "/status?down");
    else if (/\.html$/.test(location.pathname)) history.replaceState(null, "", location.pathname.replace(/(index)?\.html$/, "") + location.search + location.hash);
    I18N.ready(route);
  }
  document.addEventListener("click", follow);
  window.addEventListener("popstate", route);
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", boot); else boot();
})();
