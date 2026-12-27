class Setup {
	static var NAME = "Magmax";
	static var SAVE = "magmax";
	static var HOW = "+Control Pad: move\nB: fire or action";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_HERO", v : null},
			{c : Std.cast(Const), f : "PLAN_MONSTER", v : null},
			{c : Std.cast(Const), f : "PLAN_TIR", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null},
			{c : Std.cast(Const), f : "PLAN_BONUS", v : null},
			{c : Std.cast(Const), f : "BONUS", v : null},
			{c : Std.cast(Const), f : "BONUS_POINTS", v : null},
			{c : Std.cast(Const), f : "MONSTER_POINTS", v : null},
			{c : Std.cast(Const), f : "COMBOS", v : null}];
	}
}
