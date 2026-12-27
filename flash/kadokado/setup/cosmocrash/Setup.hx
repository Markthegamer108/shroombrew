class Setup {
	public static var NAME = "Cosmo Crash";
	public static var SAVE = "cosmocrash";
	public static var HOW = "Left and Right: steer\nUp: thrust";
	public static var POINTER = false;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Hero, cast Plat, cast Shuttle, cast mt.bumdum.Sprite];
	}
}
