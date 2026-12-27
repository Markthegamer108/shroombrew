class Setup {
	public static var NAME = "Electrolink";
	public static var SAVE = "electrolink";
	public static var HOW = "Press A on a pipe to turn it.\nConnect the left side to the right\nbefore the time runs out.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast mt.bumdum.Sprite];
	}
}
