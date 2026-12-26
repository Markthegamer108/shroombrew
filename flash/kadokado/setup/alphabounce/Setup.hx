class Setup {
	public static var NAME = "Alphabounce";
	public static var SAVE = "alphabounce";
	public static var HOW = "Point to move the pad\nA or B: launch the ball";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Ball, cast Cs, cast Game, cast Option, cast Pad, cast ev.Javelot, cast ev.Quasar, cast mt.bumdum.Sprite];
	}
}
