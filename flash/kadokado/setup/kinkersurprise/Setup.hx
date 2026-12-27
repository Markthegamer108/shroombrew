class Setup {
	public static var NAME = "Kinker Surprise";
	public static var SAVE = "kinkersurprise";
	public static var HOW = "Point at tiles and press A\nto select and clear matches.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Game, cast Rel, cast mt.bumdum.Sprite];
	}
}
