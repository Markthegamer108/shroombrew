class Setup {
	public static var NAME = "Cooking Lili";
	public static var SAVE = "cookinglili";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Const, cast Game, cast Girl, cast Level, cast mt.bumdum.Sprite];
	}
}
