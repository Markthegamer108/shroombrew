class Setup {
	public static var NAME = "Kinker Surprise";
	public static var SAVE = "kinkersurprise";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Game, cast Rel, cast mt.bumdum.Sprite];
	}
}
