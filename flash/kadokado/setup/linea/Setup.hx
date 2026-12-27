class Setup {
	public static var NAME = "Linea";
	public static var SAVE = "linea";
	public static var HOW = "+Control Pad: move the line\nSteer clear of the walls.";
	public static var POINTER = false;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast mt.bumdum.Sprite];
	}
}
