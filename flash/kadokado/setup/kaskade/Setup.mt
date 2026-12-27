class Setup {
	static var NAME = "Kaskade";
	static var SAVE = "kaskade";
	static var HOW = "Point at a group of two or more\nand press A to clear it.\nBigger groups score more.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Bille), f : "COS", v : null},
			{c : Std.cast(Bille), f : "SIN", v : null},
			{c : Std.cast(Bille), f : "INV_COS", v : null},
			{c : Std.cast(Bille), f : "INV_SIN", v : null},
			{c : Std.cast(Const), f : "WIDTH", v : null},
			{c : Std.cast(Const), f : "HEIGHT", v : null},
			{c : Std.cast(Const), f : "BILLE_RAY", v : null},
			{c : Std.cast(Const), f : "LVL_WIDTH", v : null},
			{c : Std.cast(Const), f : "LVL_HEIGHT", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_BILLE", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null},
			{c : Std.cast(Const), f : "C100", v : null},
			{c : Std.cast(Const), f : "MAX_ID", v : null},
			{c : Std.cast(Const), f : "DELTA_X", v : null},
			{c : Std.cast(Const), f : "DELTA_Y", v : null}];
	}
}
