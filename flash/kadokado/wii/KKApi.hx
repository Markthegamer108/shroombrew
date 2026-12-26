// Stands in for Motion Twin's KadoKado loader, which kept the score on their
// server. This one keeps it on the console. Part of an adaptation shared under
// CC BY-NC-SA 4.0, like the games themselves.
typedef KKConst = Int;

class KKApi {
	public static var score = 0;
	public static var over = false;
	public static function reset() { score = 0; over = false; }

	public static function available() : Bool { return true; }
	public static function isLocal() : Bool { return false; }
	public static function saveScore( params : Dynamic ) : Void {}
	public static function setScore( s : KKConst ) : Void { score = s; }
	public static function addScore( s : KKConst ) : KKConst { if( !over ) score += s; return score; }
	public static function getScore() : KKConst { return score; }
	public static function gameOver( params : Dynamic ) : Void { over = true; }
	public static function const( v : Int ) : KKConst { return v; }
	public static function aconst( a : Array<Int> ) : Array<KKConst> { return a; }
	public static function cadd( a : KKConst, b : KKConst ) : KKConst { return a + b; }
	public static function cmult( a : KKConst, b : KKConst ) : KKConst { return a * b; }
	public static function val( c : KKConst ) : Int { return c; }
	public static function flagCheater() : Void {}
	public static function registerButton( but : flash.MovieClip ) : Void {}
	public static function processing( b : Bool ) : Void {}
	public static function getPeriod() : Int { return 0; }
	public static function t( s : String ) : String { return s; }
}
