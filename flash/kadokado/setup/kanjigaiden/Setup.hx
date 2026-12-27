class Setup {
	public static var NAME = "Kanji_Gaiden";
	public static var SAVE = "kanjigaiden";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Monkey, cast Plan, cast Sprite, cast mt.bumdum.Sprite];
	}
}
