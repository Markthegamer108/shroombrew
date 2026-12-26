class Setup {
	public static var NAME = "Atlanteine";
	public static var SAVE = "atlanteine";
	public static var HOW = "+Control Pad: roll and push stones\nReach the way out in time\nand stay out of the water";
	public static var POINTER = false;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Game, cast Ghost, cast mt.bumdum.Sprite];
	}
}
