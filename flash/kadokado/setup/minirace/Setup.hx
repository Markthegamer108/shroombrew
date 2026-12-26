class Setup {
	public static var NAME = "Mini-Race";
	public static var SAVE = "minirace";
	public static var HOW = "Hold B to go faster\nLet go before the bends";
	public static var POINTER = false;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Car, cast Cs, cast Game, cast Part, cast Tracker, cast mt.bumdum.Sprite];
	}
}
