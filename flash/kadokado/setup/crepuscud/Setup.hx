class Setup {
	public static var NAME = "Crepuscud";
	public static var SAVE = "crepuscud";
	public static var HOW = "Point at incoming missiles\nand press A to intercept them.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Missile, cast Patriot, cast mt.bumdum.Sprite];
	}
}
