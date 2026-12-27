class Setup {
	static var NAME = "Kanji";
	static var SAVE = "kanji";
	static var HOW = "Left and Right: run\nUp or B: jump   Down: crouch";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "DEBUG", v : null},
			{c : Std.cast(Const), f : "PLAN_BONUS", v : null},
			{c : Std.cast(Const), f : "PLAN_HERO", v : null},
			{c : Std.cast(Const), f : "PLAN_JAMA", v : null},
			{c : Std.cast(Const), f : "MINX", v : null},
			{c : Std.cast(Const), f : "MAXX", v : null},
			{c : Std.cast(Const), f : "MAXY", v : null},
			{c : Std.cast(Const), f : "HERO_Y_DELTA", v : null},
			{c : Std.cast(Const), f : "BONUS_PRODOWN", v : null},
			{c : Std.cast(Const), f : "BONUS_PRODOWN_TBL", v : null},
			{c : Std.cast(Const), f : "JAMA_PRODOWN_TBL", v : null},
			{c : Std.cast(Const), f : "BONUS_POINTS", v : null},
			{c : Std.cast(Const), f : "BONUS_RAY2", v : null},
			{c : Std.cast(Const), f : "LEVEL_DELTA", v : null},
			{c : Std.cast(Const), f : "JAMA_PRODOWN", v : null},
			{c : Std.cast(Hero), f : "S_WAIT", v : null},
			{c : Std.cast(Hero), f : "S_MOVE", v : null},
			{c : Std.cast(Hero), f : "S_JUMP", v : null},
			{c : Std.cast(Jama), f : "CIGOGNE", v : null},
			{c : Std.cast(Jama), f : "BEE", v : null},
			{c : Std.cast(Jama), f : "SANGLIER", v : null}];
	}
}
