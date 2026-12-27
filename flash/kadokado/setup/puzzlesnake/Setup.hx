class Setup {
	public static var NAME = "PuzzleSnake";
	public static var SAVE = "puzzlesnake";
	public static var HOW = "";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Game, cast mt.bumdum.Sprite];
	}
}
