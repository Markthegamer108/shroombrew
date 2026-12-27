class Setup {
	public static var NAME = "Cosmo-Crash";
	public static var SAVE = "cosmocrash";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Hero, cast Plat, cast Shuttle, cast mt.bumdum.Sprite];
	}
}
