class Setup {
	public static var NAME = "Travoltax";
	public static var SAVE = "travoltax";
	public static var HOW = "Left/Right/Down: move piece\nB or A: rotate and drop";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Game, cast Piece, cast mt.bumdum.Sprite];
	}
}
