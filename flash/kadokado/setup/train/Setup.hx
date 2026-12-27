class Setup {
	public static var NAME = "train";
	public static var SAVE = "train";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Game, cast Gem, cast Levier, cast Loco, cast Man, cast ObjectManager, cast RailManager, cast SceneManager, cast Scroller, cast Station, cast mt.bumdum.Sprite];
	}
}
