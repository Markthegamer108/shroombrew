class Setup {
	public static var NAME = "Train";
	public static var SAVE = "train";
	public static var HOW = "+Control Pad: move and switch\nB: shovel coal or change speed";
	public static var POINTER = false;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Game, cast Gem, cast Levier, cast Loco, cast Man, cast ObjectManager, cast RailManager, cast SceneManager, cast Scroller, cast Station, cast mt.bumdum.Sprite];
	}
}
