class Setup {
	public static var NAME = "Tout-Caen";
	public static var SAVE = "toutcaen";
	public static var HOW = "Point and press A (or B)\nto dive and catch fish.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast mt.bumdum.Sprite];
	}
}
