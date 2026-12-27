class Setup {
	public static var NAME = "Hexile";
	public static var SAVE = "hexile";
	public static var HOW = "Point at an empty hex and press A\nto send your soldiers there.\nWeaker neighbors join your side.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast mt.bumdum.Sprite];
	}
}
