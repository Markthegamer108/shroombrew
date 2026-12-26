// Title, score bar, game over and replay around a KadoKado game (see KKApi.mt).
class Wii {
	static var box : MovieClip;
	static var bar : MovieClip;
	static var panel : MovieClip;
	static var fields : Array<TextField>;
	static var wait = 0;
	static var held = true;
	static var clicked = false;
	static var best = 0;
	static var shown = -1;
	static var age = 0;
	static var saved : Array<{c : Setup, f : String, v : Setup}>;

	static function first() {
		downcast(Std.getRoot()).onEnterFrame = null;
		downcast(Stage).scaleMode = "showAll";
		downcast(Std.getRoot())._focusrect = false;
		best = downcast(SharedObject.getLocal(Setup.SAVE).data).best;
		if( !(best > 0) ) best = 0;
		var l = { onMouseDown : fun() { Wii.clicked = true; }, onMouseUp : fun() {}, onMouseMove : fun() {}, onMouseWheel : fun(n) {} };
		Mouse.addListener(l);
		start();
		message(Setup.NAME, "by Motion Twin", Setup.HOW, "Press A to start");
		downcast(Std.getRoot()).onEnterFrame = tick;
	}
	static function start() {
		var root = Std.getRoot();
		if( box != null ) box.removeMovieClip();
		KKApi.reset();
		// The games were loaded afresh for every round, so their static values
		// are put back to how they started before a new one.
		if( saved == null ) {
			saved = Setup.list();
			for( var i=0; i<saved.length; i++ ) saved[i].v = copy(Std.getVar(downcast(saved[i].c), saved[i].f));
		} else for( var i=0; i<saved.length; i++ ) Std.setVar(downcast(saved[i].c), saved[i].f, copy(saved[i].v));
		box = Std.createEmptyMC(root, 1);
		Manager.init(box);
		if( bar == null ) {
			bar = Std.createEmptyMC(root, 2);
			rect(bar, 0, 300, 300, 20, 0x1C2B12, 100);
			fields = [text(bar, 1, 6, 301, 140, 14, "left", 0xFFFFFF), text(bar, 2, 154, 301, 140, 14, "right", 0xC8DDB4)];
		}
		shown = -1;
	}
	static function copy( v : Setup ) : Setup {
		if( downcast(v).splice == null ) return v;
		var a : Array<Setup> = downcast(v);
		var r : Array<Setup> = new Array();
		for( var i=0; i<a.length; i++ ) r[i] = copy(a[i]);
		return Std.cast(r);
	}
	static function tick() {
		// the Wii loads the save in the background, so the best score arrives a moment after the start
		if( age < 100 && ++age % 10 == 0 ) {
			var kept = downcast(SharedObject.getLocal(Setup.SAVE).data).best;
			if( kept > best ) { best = kept; shown = -1; }
		}
		if( shown != KKApi.score ) {
			shown = KKApi.score;
			fields[0].text = "Score " + shown;
			fields[1].text = "Best " + ((best > shown) ? best : shown);
		}
		var down = clicked || Key.isDown(Key.SPACE) || Key.isDown(Key.ENTER);
		clicked = false;
		var press = down && !held;
		held = down;
		if( panel != null ) {
			if( wait > 0 ) wait--;
			else if( press ) {
				panel.removeMovieClip();
				panel = null;
				if( !Setup.POINTER ) Mouse.hide();
				if( KKApi.over ) start();
			}
			return;
		}
		Manager.main();
		if( KKApi.over ) {
			if( ++wait > 50 ) {
				wait = 15;
				if( KKApi.score > best ) {
					best = KKApi.score;
					var so = SharedObject.getLocal(Setup.SAVE);
					downcast(so.data).best = best;
					so.flush();
				}
				message("Game over", "Score " + KKApi.score, "Best " + best, "Press A to play again");
			}
		} else wait = 0;
	}
	static function message( title, line, small, button ) {
		Mouse.show();
		panel = Std.createEmptyMC(Std.getRoot(), 3);
		rect(panel, 0, 0, 300, 300, 0x000000, 45);
		rect(panel, 30, 70, 240, 166, 0xFFFFFF, 100);
		rect(panel, 33, 73, 234, 160, 0x4E8A1F, 100);
		text(panel, 1, 33, 82, 234, 26, "center", 0xFFFFFF).text = title;
		text(panel, 2, 33, 118, 234, 15, "center", 0xFFFFFF).text = line;
		text(panel, 3, 33, 144, 234, 13, "center", 0xE4F2D6).text = small;
		text(panel, 4, 33, 206, 234, 15, "center", 0xFFE98A).text = button;
	}
	static function rect( mc : MovieClip, x, y, w, h, col, alpha ) {
		mc.beginFill(col, alpha);
		mc.moveTo(x, y); mc.lineTo(x + w, y); mc.lineTo(x + w, y + h); mc.lineTo(x, y + h); mc.lineTo(x, y);
		mc.endFill();
	}
	static function text( mc : MovieClip, d, x, y, w, size, align, col ) : TextField {
		var t = Std.createTextField(mc, d);
		t._x = x; t._y = y; t._width = w; t._height = size * 3.6;
		t.selectable = false;
		t.multiline = true;
		var f = t.getNewTextFormat();
		f.font = "_sans"; f.size = size; f.color = col; f.bold = true; f.align = align;
		t.setNewTextFormat(f);
		return t;
	}
}
