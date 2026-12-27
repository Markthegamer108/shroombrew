class Setup {
	public static var NAME = "Autrement";
	public static var SAVE = "autrement";
	public static var HOW = "Point at a spot and press A\nto stamp the pattern on the board.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Bloc, cast Game, cast Stamp, cast mt.bumdum.Sprite];
	}
}
