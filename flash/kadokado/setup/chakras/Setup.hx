class Setup {
	public static var NAME = "Chakras";
	public static var SAVE = "chakras";
	public static var HOW = "Press A when a chakra lights up.\nDo not press A on a black one.\nPress early for more points.";
	public static var POINTER = true;
	public static function classes() : Array<Class<Dynamic>> {
		return [cast mt.bumdum.Sprite];
	}
}
