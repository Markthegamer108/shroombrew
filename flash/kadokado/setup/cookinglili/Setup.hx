class Setup {
	public static var NAME = "Cooking Lili";
	public static var SAVE = "cookinglili";
	public static var HOW = "Point at ingredients and press A\nto swap and match them.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Const, cast Game, cast Girl, cast Level, cast mt.bumdum.Sprite];
	}
}
