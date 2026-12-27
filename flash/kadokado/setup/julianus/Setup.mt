class Setup {
	static var NAME = "Julianus";
	static var SAVE = "julianus";
	static var HOW = "Point to steer (or +Control Pad).\nPress A or B for action.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Bulle), f : "gravity", v : null},
			{c : Std.cast(Bulle), f : "border_pow", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_BULLE", v : null},
			{c : Std.cast(Const), f : "PLAN_HERO", v : null},
			{c : Std.cast(Const), f : "PLAN_PIC", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null},
			{c : Std.cast(Const), f : "MAXY", v : null},
			{c : Std.cast(Const), f : "SCORES", v : null},
			{c : Std.cast(Hero), f : "pow", v : null}];
	}
}
