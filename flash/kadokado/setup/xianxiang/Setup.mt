class Setup {
	static var NAME = "Xianxiang";
	static var SAVE = "xianxiang";
	static var HOW = "Point at matching tiles\nand press A to connect them.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "LVL_WIDTH", v : null},
			{c : Std.cast(Const), f : "LVL_HEIGHT", v : null},
			{c : Std.cast(Const), f : "DOWNE_X", v : null},
			{c : Std.cast(Const), f : "DOWNE_Y", v : null},
			{c : Std.cast(Const), f : "CARD_WIDTH", v : null},
			{c : Std.cast(Const), f : "CARD_HEIGHT", v : null},
			{c : Std.cast(Const), f : "auto", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_CARD", v : null},
			{c : Std.cast(Const), f : "PLAN_PATH", v : null},
			{c : Std.cast(Const), f : "PLAN_MATCH", v : null},
			{c : Std.cast(Const), f : "PLAN_FX", v : null},
			{c : Std.cast(Const), f : "NTURNS", v : null},
			{c : Std.cast(Const), f : "COLOR_ALPHA", v : null},
			{c : Std.cast(Const), f : "POINTS_ENCODE", v : null},
			{c : Std.cast(Const), f : "COLORS", v : null}];
	}
}
