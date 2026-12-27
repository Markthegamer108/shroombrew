class Setup {
	public static var NAME = "Synapses";
	public static var SAVE = "synapses";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Layer, cast mt.bumdum.Sprite];
	}
}
