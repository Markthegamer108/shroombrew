class Setup {
	public static var NAME = "Kanji Gaiden";
	public static var SAVE = "kanjigaiden";
	public static var HOW = "Left and Right: move\nB: throw";
	public static var POINTER = false;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Monkey, cast Plan, cast Sprite, cast mt.bumdum.Sprite];
	}
}
