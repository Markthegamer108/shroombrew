class Setup {
	public static var NAME = "Choco Mouche";
	public static var SAVE = "chocomouche";
	public static var HOW = "Point at chocolate squares\nand press A to clear them.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Slot, cast mt.bumdum.Sprite];
	}
}
