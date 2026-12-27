class Setup {
	public static var NAME = "crepuscud";
	public static var SAVE = "crepuscud";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Missile, cast Patriot, cast mt.bumdum.Sprite];
	}
}
