// Starts Hammerfest on the console. It replaces Motion Twin's web page and
// loader, which kept the player's progress on their server: the items found,
// the quests they complete and what those unlock are now saved on the console.
// Adaptation shared under CC BY-NC-SA 4.0, like the game itself.
class Wii {
	static var root : MovieClip;
	static var game : MovieClip;
	static var screen : MovieClip;
	static var inst : GameManager;
	static var ended = false;
	static var held = true;
	static var pick = 0;
	static var rows : Array<{text : TextField, box : MovieClip, run : void -> void, label : String}>;
	static var musics : Array<Sound>;
	static var fr = false;
	static var es = false;
	static var mode = "solo";
	static var so : SharedObject;
	static var save : { best : int, level : int, time : int, items : String, off : String, music : bool, seen : bool };
	static var items : Hash<int>;
	static var names = ["xml_adventure","xml_tutorial","xml_shareware","xml_time","xml_multitime","xml_soccer","xml_hof","xml_deepnight","xml_hiko","xml_ayame","xml_hk","xml_specialItems","xml_scoreItems","xml_portalLinks","xml_quests"];

	// what the finished quests give
	static var families : Array<String>;
	static var options : Array<String>;
	static var done : Array<String>;

	static function set( n : String, v : String ) { Std.setVar(root, n, v); }
	static function t( e : String, f : String, s : String ) : String {
		if( fr ) return f;
		if( es ) return s;
		return e;
	}

	static function first() {
		root = Std.getRoot();
		downcast(root)._focusrect = false;
		downcast(Stage).scaleMode = "showAll";
		var sys : MovieClip = Std.getGlobal("System");
		var l = string(downcast(sys).capabilities.language);
		fr = l.substr(0,2) == "fr";
		es = l.substr(0,2) == "es";
		set("$options", ""); set("$shake", "1"); set("$detail", "1"); set("$sound", "1"); set("$music", "1"); set("$volume", "100");
		Std.setGlobal("gameOver", over);
		Std.setGlobal("exitGame", exit);
		// the Wii loads a save in the background: ask now, read it half a second later
		SharedObject.getLocal("hammerfest");
		var wait = 0;
		downcast(root).onEnterFrame = fun() { if( ++wait > 20 ) Wii.ready(); };
	}

	static function ready() {
		so = SharedObject.getLocal("hammerfest");
		save = downcast(so.data);
		if( save.items == null ) { save.items = ""; save.best = 0; save.level = 0; save.time = 0; save.off = ","; save.music = true; }
		readItems();
		quests();
		musics = new Array();
		var tunes = ["tune_music","tune_boss","tune_hurry"];
		for( var i=0; i<tunes.length; i++ ) {
			musics[i] = new Sound(Std.createEmptyMC(root, 200+i));
			musics[i].attachSound(tunes[i]);
		}
		menu();
		downcast(root).onEnterFrame = tick;
	}

	// ---- progress

	static function readItems() {
		items = new Hash();
		var a = save.items.split(",");
		for( var i=0; i<a.length; i++ ) {
			var p = a[i].split(":");
			if( p.length == 2 ) items.set(p[0], Std.parseInt(p[1], 10));
		}
	}
	static function addItems( a : Array<int> ) {
		if( a == null ) return;
		for( var i=0; i<a.length; i++ ) if( a[i] > 0 ) {
			var n = items.get(string(i));
			if( n == null ) n = 0;
			items.set(string(i), n + a[i]);
		}
		var s = new Array();
		items.iter(fun(k,v : int) { s.push(k+":"+string(v)); });
		save.items = s.join(",");
	}
	static function quests() {
		families = ["0","7","1000","18"];
		options = new Array();
		done = new Array();
		var q = new Xml(Std.getVar(root, "xml_quests")).firstChild.firstChild;
		while( q != null ) {
			if( q.nodeName == "quest" ) {
				var ok = true;
				var n = q.firstChild;
				while( n != null ) {
					if( n.nodeName == "require" ) {
						var have = items.get(n.get("item"));
						if( have == null || have < Std.parseInt(n.get("qty"), 10) ) ok = false;
					}
					n = n.nextSibling;
				}
				if( ok ) {
					done.push(q.get("id"));
					n = q.firstChild;
					while( n != null ) {
						if( n.nodeName == "give" && n.get("family") != null ) families.push(n.get("family"));
						if( n.nodeName == "give" && n.get("option") != null ) options.push(n.get("option"));
						if( n.nodeName == "remove" ) families.remove(n.get("family"));
						n = n.nextSibling;
					}
				}
			}
			q = q.nextSibling;
		}
	}
	static function questTitle( id : String ) : String {
		var n = new Xml(lang()).firstChild.firstChild;
		while( n != null && n.nodeName != "quests" ) n = n.nextSibling;
		n = n.firstChild;
		while( n != null ) {
			if( n.nodeName == "quest" && n.get("id") == id ) return n.get("title");
			n = n.nextSibling;
		}
		return "";
	}
	static function lang() : String {
		return Std.getVar(root, fr ? "xml_lang_fr" : (es ? "xml_lang_es" : "xml_lang_en"));
	}

	// ---- screens

	static function clear() {
		screen.removeMovieClip();
		screen = Std.createEmptyMC(root, 99);
		screen.beginFill(0x000000, 100);
		screen.moveTo(0,0); screen.lineTo(420,0); screen.lineTo(420,520); screen.lineTo(0,520); screen.lineTo(0,0);
		screen.endFill();
		rows = new Array();
		pick = 0;
		held = true;
		Mouse.show();
	}
	static function line( y : int, size : int, col : int, s : String ) : TextField {
		return field(screen, 100 + y, 0, y, 420, size, col, s);
	}
	static function field( mc : MovieClip, d : int, x : int, y : int, w : int, size : int, col : int, s : String ) : TextField {
		var f = Std.createTextField(mc, d);
		f._x = x; f._y = y; f._width = w; f._height = size * 1.7;
		f.selectable = false;
		var k = f.getNewTextFormat();
		k.font = "_sans"; k.size = size; k.color = col; k.bold = true; k.align = "center";
		f.setNewTextFormat(k);
		f.text = s;
		return f;
	}
	static function row( y : int, label : String, run : void -> void ) {
		var b = Std.createEmptyMC(screen, 700 + rows.length);
		b._x = 60; b._y = y;
		b.beginFill(0x24507A, 100);
		b.moveTo(0,0); b.lineTo(300,0); b.lineTo(300,28); b.lineTo(0,28); b.lineTo(0,0);
		b.endFill();
		var i = rows.length;
		b.onRelease = run;
		b.onRollOver = fun() { Wii.pick = i; Wii.paint(); };
		rows.push({ text : field(b, 1, 0, 1, 300, 17, 0xFFFFFF, label), box : b, run : run, label : label });
		paint();
	}
	static function paint() {
		for( var i=0; i<rows.length; i++ ) {
			rows[i].box._alpha = (i == pick) ? 100 : 60;
			rows[i].text.textColor = (i == pick) ? 0xFFE98A : 0xFFFFFF;
		}
	}
	static function menu() {
		clear();
		var p = Std.attachMC(screen, "intro", 1);
		p._x = 0; p._y = 48;
		field(screen, 50, 0, 6, 420, 26, 0xFFFFFF, "Hammerfest");
		var y = 382;
		row(y, t("Adventure","Aventure","Aventura"), startSolo);
		if( hasTime() ) { y += 32; row(y, t("Time attack","Contre la montre","Contrarreloj"), startTime); }
		else { y += 32; row(y, t("Training","Apprentissage","Aprendizaje"), startTutorial); }
		y += 32; row(y, t("Quests and options","Quêtes et options","Misiones y opciones"), extras);
		line(488, 13, 0xBFD4E6, t("Best score ","Meilleur score ","Mejor puntuación ") + save.best + "     " + t("Level ","Niveau ","Nivel ") + save.level + "     by Motion Twin");
	}
	static function hasTime() : bool {
		for( var i=0; i<options.length; i++ ) if( options[i].substr(0,6) == "set_ta" ) return true;
		return false;
	}
	static function optionName( o : String ) : String {
		switch( o ) {
		case "mirror": return t("Mirror","Miroir","Espejo");
		case "nightmare": return t("Nightmare","Cauchemar","Pesadilla");
		case "ninja": return "Ninjutsu";
		case "bombexpert": return t("Unstable bombs","Explosifs instables","Explosivos inestables");
		}
		return null;
	}
	static function extras() {
		clear();
		line(14, 22, 0xFFFFFF, t("Quests and options","Quêtes et options","Misiones y opciones"));
		line(48, 14, 0xBFD4E6, t("Quests done: ","Quêtes terminées : ","Misiones completadas: ") + done.length + " / 76");
		var from = done.length - 9;
		if( from < 0 ) from = 0;
		for( var i=from; i<done.length; i++ ) line(74 + (i-from)*20, 13, 0xFFFFFF, questTitle(done[i]));
		if( done.length == 0 ) line(110, 13, 0xFFFFFF, t("Collect items in the adventure to finish quests.","Ramassez des objets pour terminer des quêtes.","Recoge objetos para completar misiones."));
		var y = 270;
		row(y, t("Music: ","Musique : ","Música: ") + yes(save.music), toggleMusic);
		for( var i=0; i<options.length; i++ ) if( optionName(options[i]) != null ) {
			y += 32;
			row(y, optionName(options[i]) + ": " + yes(isOn(options[i])), toggler(options[i]));
		}
		if( hasTime() ) { y += 32; row(y, t("Training","Apprentissage","Aprendizaje"), startTutorial); }
		row(470, t("Back","Retour","Volver"), menu);
	}
	static function yes( b : bool ) : String { return b ? t("on","oui","sí") : t("off","non","no"); }
	static function isOn( o : String ) : bool { return save.off.indexOf("," + o + ",", 0) >= 0; }
	static function toggler( o : String ) : void -> void {
		return fun() {
			if( Wii.isOn(o) ) Wii.save.off = Wii.save.off.split("," + o + ",").join(",");
			else Wii.save.off += o + ",";
			Wii.so.flush();
			var p = Wii.pick;
			Wii.extras();
			Wii.pick = p;
			Wii.paint();
		};
	}
	static function toggleMusic() { save.music = !save.music; so.flush(); extras(); }

	// ---- playing

	static function again() { start(mode); }
	static function startSolo() { start("solo"); }
	static function startTime() { start("timeattack"); }
	static function startTutorial() { start("tutorial"); }
	static function start( m : String ) {
		mode = m;
		set("$mode", m);
		set("$music", save.music ? "1" : "0");
		screen.removeMovieClip(); screen = null;
		Mouse.hide();
		ended = false;
		var o = new Array();
		for( var i=0; i<options.length; i++ ) if( optionName(options[i]) == null ) {
			if( m != "solo" || options[i].substr(0,4) != "set_" ) o.push(options[i]);
		} else if( isOn(options[i]) && m == "solo" ) o.push(options[i]);
		game = Std.createEmptyMC(root, 1);
		for( var i=0; i<names.length; i++ ) Std.setVar(game, names[i], Std.getVar(root, names[i]));
		inst = new GameManager(game, { rawLang : lang(), fl_local : false, families : families.join(","), options : o.join(","), musics : save.music ? musics : new Array() });
	}
	static function over( score : int, run : int, stats : { $reachedLevel : int, $item2 : Array<int> } ) {
		if( ended ) return;
		ended = true;
		var before = done;
		if( mode == "solo" ) {
			addItems(stats.$item2);
			quests();
			if( stats.$reachedLevel > save.level ) save.level = stats.$reachedLevel;
			if( score > save.best ) save.best = score;
		} else if( score < 3599999 && (score < save.time || !(save.time > 0)) ) save.time = score;
		so.flush();
		stop();
		clear();
		line(40, 28, 0xFFFFFF, t("Game over","Partie terminée","Fin de la partida"));
		if( mode == "solo" ) {
			line(92, 18, 0xFFE98A, t("Score ","Score ","Puntuación ") + score);
			line(120, 15, 0xBFD4E6, t("Best ","Record ","Récord ") + save.best);
			var y = 170;
			for( var i=0; i<done.length; i++ ) {
				var old = false;
				for( var j=0; j<before.length; j++ ) if( before[j] == done[i] ) old = true;
				if( !old && y < 380 ) {
					line(y, 14, 0x9BE38A, t("Quest done: ","Quête terminée : ","Misión completada: ") + questTitle(done[i]));
					y += 24;
				}
			}
		} else if( score < 3599999 ) {
			line(92, 18, 0xFFE98A, clock(score));
			line(120, 15, 0xBFD4E6, t("Best ","Record ","Récord ") + clock(save.time));
		}
		row(410, t("Play again","Rejouer","Jugar otra vez"), again);
		row(444, "Menu", menu);
		wait = 20;
	}
	static function clock( ms : int ) : String {
		var s = Math.floor(ms / 1000);
		var c = Math.floor((ms % 1000) / 10);
		return Math.floor(s / 60) + ":" + ((s % 60 < 10) ? "0" : "") + (s % 60) + "." + ((c < 10) ? "0" : "") + c;
	}
	static var wait = 0;
	static function exit( url, params ) {
		if( ended ) return;
		ended = true;
		stop();
		menu();
	}
	static function stop() {
		for( var i=0; i<musics.length; i++ ) musics[i].stop();
	}
	static function tick() {
		if( screen == null ) {
			inst.main();
			return;
		}
		if( game != null && ended ) {
			game.removeMovieClip();
			game = null;
			inst = null;
		}
		var k = 0;
		if( Key.isDown(Key.UP) ) k = 1;
		else if( Key.isDown(Key.DOWN) ) k = 2;
		else if( Key.isDown(Key.SPACE) ) k = 3;
		if( wait > 0 ) { wait--; return; }
		if( k != 0 && !held ) {
			if( k == 1 && pick > 0 ) { pick--; paint(); }
			if( k == 2 && pick < rows.length-1 ) { pick++; paint(); }
			if( k == 3 ) { held = true; rows[pick].run(); return; }
		}
		held = k != 0;
	}
}
