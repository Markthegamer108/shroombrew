class Setup {
	public static var NAME = "Logico";
	public static var SAVE = "logico";
	public static var HOW = "Point at colored marbles\nand press A to select them.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Ball, cast Cs, cast Game, cast mt.bumdum.Sprite];
	}
}
