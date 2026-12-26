class Setup {
	public static var NAME = "Spirale";
	public static var SAVE = "spirale";
	public static var HOW = "Point and press A to shoot.\nJoin marbles of one color before\nthey reach the end of the track";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Ball, cast Cs, cast Game, cast mt.bumdum.Sprite];
	}
}
