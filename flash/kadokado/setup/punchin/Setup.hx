class Setup {
	public static var NAME = "Punchin'";
	public static var SAVE = "punchin";
	public static var HOW = "Left and Right: dodge\nB: punch\nHit right after a dodge to counter";
	public static var POINTER = false;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Afro, cast Boxer, cast Game, cast mt.bumdum.Sprite];
	}
}
