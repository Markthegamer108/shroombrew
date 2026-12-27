class Setup {
	public static var NAME = "Puzzle Snake";
	public static var SAVE = "puzzlesnake";
	public static var HOW = "Point at the matching fruit\nand press A to lead the snake.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Game, cast mt.bumdum.Sprite];
	}
}
