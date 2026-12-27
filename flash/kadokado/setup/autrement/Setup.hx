class Setup {
	public static var NAME = "Autrement";
	public static var SAVE = "autrement";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Bloc, cast Game, cast Stamp, cast mt.bumdum.Sprite];
	}
}
