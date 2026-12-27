class Setup {
	static var NAME = "Pioupiou";
	static var SAVE = "pioupiou";
	static var HOW = "Left and Right: move\nand keep hopping upward.";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "LVL_WIDTH", v : null},
			{c : Std.cast(Const), f : "LVL_HEIGHT", v : null},
			{c : Std.cast(Const), f : "BLK_WIDTH", v : null},
			{c : Std.cast(Const), f : "BLK_HEIGHT", v : null},
			{c : Std.cast(Const), f : "DELTA_X", v : null},
			{c : Std.cast(Const), f : "DELTA_Y", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_FX", v : null},
			{c : Std.cast(Const), f : "PLAN_HERO", v : null},
			{c : Std.cast(Const), f : "PLAN_BONUS", v : null},
			{c : Std.cast(Const), f : "PLAN_BLOCK", v : null},
			{c : Std.cast(Const), f : "BLK_SPEED", v : null},
			{c : Std.cast(Const), f : "BONUS_PRODOWN", v : null},
			{c : Std.cast(Const), f : "BONUS_PRODOWN_TBL", v : null},
			{c : Std.cast(Const), f : "BONUS_POINTS", v : null},
			{c : Std.cast(Hero), f : "FALLING", v : null},
			{c : Std.cast(Hero), f : "NORMAL", v : null},
			{c : Std.cast(Hero), f : "CLIMB_LEFT", v : null},
			{c : Std.cast(Hero), f : "CLIMB_RIGHT", v : null},
			{c : Std.cast(Hero), f : "END_CLIMB_LEFT", v : null},
			{c : Std.cast(Hero), f : "END_CLIMB_RIGHT", v : null},
			{c : Std.cast(Hero), f : "DEATH", v : null},
			{c : Std.cast(Kind), f : "MASK", v : null},
			{c : Std.cast(Kind), f : "BLOCK", v : null},
			{c : Std.cast(Kind), f : "BLOB", v : null}];
	}
}
