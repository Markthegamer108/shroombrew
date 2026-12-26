class Setup {
	public static var NAME = "Digestomax";
	public static var SAVE = "digestomax";
	public static var HOW = "Left, Right, Down: walk and eat\nB: put back what you ate\nPut fruits of one color together";
	public static var POINTER = false;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast Cs, cast Game, cast Piou, cast mt.bumdum.Sprite];
	}
}
