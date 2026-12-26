// Stands in for Motion Twin's KadoKado loader, which kept the score on their
// server. This one keeps it on the console. Part of an adaptation shared under
// CC BY-NC-SA 4.0, like the games themselves.
class KKApi {
	static var score = 0;
	static var over = false;
	static function reset() { score = 0; over = false; }

	static function available() : bool { return true; }
	static function isLocal() : bool { return false; }
	static function saveScore( params : 'a ) : void {}
	static function setScore( s : KKConst ) : void { score = Std.cast(s); }
	static function addScore( s : KKConst ) : KKConst { var x : int = Std.cast(s); if( !over ) score += x; return Std.cast(score); }
	static function getScore() : KKConst { return Std.cast(score); }
	static function gameOver( params : 'a ) : void { over = true; }
	static function const( v : int ) : KKConst { return Std.cast(v); }
	static function aconst( a : Array<int> ) : Array<KKConst> { return Std.cast(a); }
	static function cadd( a : KKConst, b : KKConst ) : KKConst { var x : int = Std.cast(a); var y : int = Std.cast(b); return Std.cast(x + y); }
	static function cmult( a : KKConst, b : KKConst ) : KKConst { var x : int = Std.cast(a); var y : int = Std.cast(b); return Std.cast(x * y); }
	static function val( c : KKConst ) : int { return Std.cast(c); }
	static function flagCheater() : void {}
	static function registerButton( but : MovieClip ) : void {}
	static function processing( flag : bool ) : void {}
}
