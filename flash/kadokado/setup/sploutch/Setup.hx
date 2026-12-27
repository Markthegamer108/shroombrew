class Setup {
	public static var NAME = "Sploutch";
	public static var SAVE = "sploutch";
	public static var HOW = "Point at slime drops and press A\nto pop matching chains.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Drop, cast Game, cast Slime, cast mt.bumdum.Sprite];
	}
}
