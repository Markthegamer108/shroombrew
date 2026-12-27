class Setup {
	public static var NAME = "Binary";
	public static var SAVE = "binary";
	public static var HOW = "Point at matching marbles\nand press A to clear them.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast mt.bumdum.Sprite];
	}
}
