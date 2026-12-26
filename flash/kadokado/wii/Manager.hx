// Title, score bar, game over and replay around a KadoKado game (see KKApi.hx).
class Manager {
	static inline var W = 300;
	static inline var H = 320;
	static var game : Game;
	static var box : flash.MovieClip;
	static var bar : flash.MovieClip;
	static var panel : flash.MovieClip;
	static var wait = 0;
	static var held = true;
	static var clicked = false;
	static var best = 0;
	static var shown = -1;
	static var age = 0;

	static function main() {
		var root = flash.Lib.current;
		flash.Stage.scaleMode = "showAll";
		untyped root._focusrect = false;
		best = Std.int(untyped flash.SharedObject.getLocal(Setup.SAVE).data.best);
		if( !(best > 0) ) best = 0;
		var l : Dynamic = {};
		l.onMouseDown = function() { clicked = true; };
		flash.Mouse.addListener(l);
		start();
		message(Setup.NAME, "by Motion Twin", Setup.HOW, "Press A to start");
		root.onEnterFrame = tick;
	}

	static function start() {
		var root = flash.Lib.current;
		if( box != null ) box.removeMovieClip();
		KKApi.reset();
		if( saved == null ) saved = remember() else restore();
		box = root.createEmptyMovieClip("box", 1);
		game = new Game(box);
		if( bar == null ) {
			bar = root.createEmptyMovieClip("bar", 2);
			rect(bar, 0, 300, W, 20, 0x1C2B12, 100);
			text(bar, "score", 6, 301, 140, 14, "left", 0xFFFFFF);
			text(bar, "best", 154, 301, 140, 14, "right", 0xC8DDB4);
		}
		shown = -1;
	}

	// The games were loaded afresh for every round, so their static values are
	// put back to how they started before a new one.
	static var saved : Array<Dynamic>;
	static function remember() {
		var all = new Array<Dynamic>();
		for( c in Setup.classes() ) {
			for( f in Type.getClassFields(c) ) {
				var v : Dynamic = Reflect.field(c, f);
				if( Reflect.isFunction(v) ) continue;
				all.push({ c : c, f : f, v : copy(v) });
			}
		}
		return all;
	}
	static function restore() {
		for( o in saved ) Reflect.setField(o.c, o.f, copy(o.v));
	}
	static function copy( v : Dynamic ) : Dynamic {
		if( !Std.is(v, Array) ) return v;
		var a : Array<Dynamic> = v;
		var r = new Array<Dynamic>();
		for( x in a ) r.push(copy(x));
		return r;
	}

	static function tick() {
		// the Wii loads the save in the background, so the best score arrives a moment after the start
		if( age < 100 && ++age % 10 == 0 ) {
			var kept = Std.int(untyped flash.SharedObject.getLocal(Setup.SAVE).data.best);
			if( kept > best ) { best = kept; shown = -1; }
		}
		if( shown != KKApi.score ) {
			shown = KKApi.score;
			set(bar, "score", "Score " + shown);
			set(bar, "best", "Best " + (best > shown ? best : shown));
		}
		var down = clicked || flash.Key.isDown(flash.Key.SPACE) || flash.Key.isDown(flash.Key.ENTER);
		clicked = false;
		var press = down && !held;
		held = down;
		if( panel != null ) {
			if( wait > 0 ) wait--;
			else if( press ) {
				panel.removeMovieClip();
				panel = null;
				if( !Setup.POINTER ) flash.Mouse.hide();
				if( KKApi.over ) start();
			}
			return;
		}
		mt.Timer.update();
		game.update();
		if( KKApi.over ) {
			if( ++wait > 50 ) {
				wait = 15;
				if( KKApi.score > best ) {
					best = KKApi.score;
					var so : Dynamic = untyped flash.SharedObject.getLocal(Setup.SAVE);
					so.data.best = best;
					so.flush();
				}
				message("Game over", "Score " + KKApi.score, "Best " + best, "Press A to play again");
			}
		} else wait = 0;
	}

	static function message( title, line, small, button ) {
		flash.Mouse.show();
		panel = flash.Lib.current.createEmptyMovieClip("panel", 3);
		rect(panel, 0, 0, W, 300, 0x000000, 45);
		rect(panel, 30, 70, 240, 166, 0xFFFFFF, 100);
		rect(panel, 33, 73, 234, 160, 0x4E8A1F, 100);
		text(panel, "a", 33, 82, 234, 26, "center", 0xFFFFFF);
		text(panel, "b", 33, 118, 234, 15, "center", 0xFFFFFF);
		text(panel, "c", 33, 144, 234, 13, "center", 0xE4F2D6);
		text(panel, "d", 33, 206, 234, 15, "center", 0xFFE98A);
		set(panel, "a", title); set(panel, "b", line); set(panel, "c", small); set(panel, "d", button);
	}

	static function rect( mc : flash.MovieClip, x : Float, y : Float, w : Float, h : Float, col, alpha ) {
		mc.beginFill(col, alpha);
		mc.moveTo(x, y); mc.lineTo(x + w, y); mc.lineTo(x + w, y + h); mc.lineTo(x, y + h); mc.lineTo(x, y);
		mc.endFill();
	}

	static function text( mc : flash.MovieClip, name, x, y, w, size, align, col ) {
		mc.createTextField(name, mc.getNextHighestDepth(), x, y, w, size * 3.6);
		var t : flash.TextField = Reflect.field(mc, name);
		t.selectable = false;
		t.multiline = true;
		var f = new flash.TextFormat("_sans", size, col, true);
		f.align = align;
		t.setNewTextFormat(f);
	}
	static function set( mc : flash.MovieClip, name, s : String ) {
		var t : flash.TextField = Reflect.field(mc, name);
		t.text = s;
	}
}
