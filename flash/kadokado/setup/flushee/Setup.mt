class Setup {
	static var NAME = "Flushee";
	static var SAVE = "flushee";
	static var HOW = "Point at a row and press A\nto push your gem in.\nJoin 4 of one kind";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "LVL_WIDTH", v : null},
			{c : Std.cast(Const), f : "LVL_HEIGHT", v : null},
			{c : Std.cast(Const), f : "PLAN_GEM", v : null},
			{c : Std.cast(Const), f : "C1000", v : null},
			{c : Std.cast(Const), f : "CMULT", v : null},
			{c : Std.cast(Const), f : "PLAN_INTERF", v : null},
			{c : Std.cast(Const), f : "PLAN_PART_SHADE", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null},
			{c : Std.cast(Const), f : "NEXPLS", v : null},
			{c : Std.cast(Const), f : "NTOKENS", v : null},
			{c : Std.cast(Const), f : "MINUS_ONE", v : null},
			{c : Std.cast(Const), f : "SMALL_BONUS", v : null},
			{c : Std.cast(Const), f : "BIG_BONUS", v : null},
			{c : Std.cast(Const), f : "NGEMS", v : null},
			{c : Std.cast(Const), f : "ID_BONUS", v : null},
			{c : Std.cast(Const), f : "ID_TOKENS", v : null},
			{c : Std.cast(Const), f : "POSX", v : null},
			{c : Std.cast(Const), f : "POSY", v : null},
			{c : Std.cast(Const), f : "YFALAISE", v : null},
			{c : Std.cast(Gem), f : "MOVE", v : null},
			{c : Std.cast(Gem), f : "EXPLODE", v : null},
			{c : Std.cast(Gem), f : "GRAVITY", v : null},
			{c : Std.cast(Gem), f : "FALL", v : null}];
	}
}
