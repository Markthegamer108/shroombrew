class Setup {
	public static var NAME = "Tubulo";
	public static var SAVE = "tubulo";
	public static var HOW = "Point at colored blocks and press A\nto clear matching pipes.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast mt.bumdum.Sprite];
	}
}
