class Setup {
	static var NAME = "Bactery";
	static var SAVE = "bactery";
	static var HOW = "Point at a germ, then at another\nto swap them. Line up 3 or more\nof the same germ to clear them.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "PX", v : null},
			{c : Std.cast(Const), f : "PY", v : null},
			{c : Std.cast(Const), f : "WIDTH", v : null},
			{c : Std.cast(Const), f : "HEIGHT", v : null},
			{c : Std.cast(Const), f : "BSIZE", v : null},
			{c : Std.cast(Const), f : "C150", v : null},
			{c : Std.cast(Const), f : "C50", v : null},
			{c : Std.cast(Const), f : "C1000", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_UNDER", v : null},
			{c : Std.cast(Const), f : "PLAN_BLOCKS", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null},
			{c : Std.cast(Const), f : "PLAN_PANEL", v : null},
			{c : Std.cast(Const), f : "ID_BONUS", v : null},
			{c : Std.cast(Const), f : "ID_WALL", v : null},
			{c : Std.cast(Const), f : "ID_MONSTER", v : null}];
	}
}
