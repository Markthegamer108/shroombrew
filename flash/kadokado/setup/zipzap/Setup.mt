class Setup {
	static var NAME = "Zip Zap";
	static var SAVE = "zipzap";
	static var HOW = "Point up/down (or Up and Down)\nPress A or B to pop balloons.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Ballon), f : "speed", v : null},
			{c : Std.cast(Ballon), f : "factor", v : null},
			{c : Std.cast(Ballon), f : "ray", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_BALLON", v : null},
			{c : Std.cast(Const), f : "PLAN_HERO", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null},
			{c : Std.cast(Const), f : "PLAN_INTERF", v : null},
			{c : Std.cast(Const), f : "POINTS", v : null},
			{c : Std.cast(Const), f : "LEVEL", v : null}];
	}
}
