class Setup {
	public static var NAME = "Razor";
	public static var SAVE = "razor";
	public static var HOW = "Left and Right: move the blade\nUp: slice monsters of one color\nLong slices score more";
	public static var POINTER = false;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast mt.bumdum.Sprite];
	}
}
