class Setup {
	public static var NAME = "Synapses";
	public static var SAVE = "synapses";
	public static var HOW = "Point and press A to link nodes\nand send the pulse flying.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Layer, cast mt.bumdum.Sprite];
	}
}
