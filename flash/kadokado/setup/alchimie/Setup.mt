class Setup {
	static var NAME = "Alchimie";
	static var SAVE = "alchimie";
	static var HOW = "Left and Right: move\nDown: drop   Up or B: rotate";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "game", v : null},
			{c : Std.cast(Const), f : "WIDTH", v : null},
			{c : Std.cast(Const), f : "HEIGHT", v : null},
			{c : Std.cast(Const), f : "COIN_SIZE", v : null},
			{c : Std.cast(Const), f : "ID_COUNT", v : null},
			{c : Std.cast(Const), f : "EXPLODE_COUNT", v : null},
			{c : Std.cast(Const), f : "POS_X", v : null},
			{c : Std.cast(Const), f : "POS_Y", v : null},
			{c : Std.cast(Const), f : "POINTS", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_INTERF", v : null},
			{c : Std.cast(Const), f : "PLAN_COIN", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null}];
	}
}
