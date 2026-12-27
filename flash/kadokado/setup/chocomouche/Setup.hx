class Setup {
	public static var NAME = "Chocomouche";
	public static var SAVE = "chocomouche";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Slot, cast mt.bumdum.Sprite];
	}
}
