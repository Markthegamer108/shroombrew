class Setup {
	public static var NAME = "Onu";
	public static var SAVE = "onu";
	public static var HOW = "Point to aim the laser\nPress A to switch or fire.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Ball, cast Game, cast mt.bumdum.Sprite];
	}
}
