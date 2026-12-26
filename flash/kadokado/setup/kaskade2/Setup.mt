class Setup {
	static var NAME = "Kaskade 2";
	static var SAVE = "kaskade2";
	static var HOW = "Point at blocks of one color\nand press A. Big groups score more,\nbut your turns are limited";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Bille), f : "COS", v : null},
			{c : Std.cast(Bille), f : "SIN", v : null},
			{c : Std.cast(Bille), f : "INV_COS", v : null},
			{c : Std.cast(Bille), f : "INV_SIN", v : null},
			{c : Std.cast(Const), f : "MAXCOLORS", v : null},
			{c : Std.cast(Const), f : "WIDTH", v : null},
			{c : Std.cast(Const), f : "HEIGHT", v : null},
			{c : Std.cast(Const), f : "BILLE_RAY", v : null},
			{c : Std.cast(Const), f : "LVL_WIDTH", v : null},
			{c : Std.cast(Const), f : "LVL_HEIGHT", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_BILLE", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null},
			{c : Std.cast(Const), f : "PLAN_OVER", v : null},
			{c : Std.cast(Const), f : "DELTA_X", v : null},
			{c : Std.cast(Const), f : "DELTA_Y", v : null},
			{c : Std.cast(Const), f : "C100", v : null},
			{c : Std.cast(Const), f : "NCOUPS", v : null},
			{c : Std.cast(Game), f : "replaySeed", v : null},
			{c : Std.cast(Game), f : "replay", v : null},
			{c : Std.cast(Game), f : "replayIdx", v : null}];
	}
}
