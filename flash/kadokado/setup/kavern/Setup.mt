class Setup {
	static var NAME = "Kavern";
	static var SAVE = "kavern";
	static var HOW = "Left and Right: move\nDown: dig or drop";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "WIDTH", v : null},
			{c : Std.cast(Const), f : "HEIGHT", v : null},
			{c : Std.cast(Const), f : "BLOCK_SIZE", v : null},
			{c : Std.cast(Const), f : "LEGUMES_POINTS", v : null},
			{c : Std.cast(Const), f : "BONUS_PRODOWN", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_TERRE", v : null},
			{c : Std.cast(Const), f : "PLAN_BLOCKS", v : null},
			{c : Std.cast(Const), f : "PLAN_HERO", v : null},
			{c : Std.cast(Const), f : "PLAN_BONUS", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null},
			{c : Std.cast(Const), f : "PLAN_INTERF", v : null},
			{c : Std.cast(Const), f : "LIFE", v : null},
			{c : Std.cast(Hero), f : "NORMAL", v : null},
			{c : Std.cast(Hero), f : "FALLING", v : null},
			{c : Std.cast(Hero), f : "JUMPING", v : null},
			{c : Std.cast(Hero), f : "DEATH", v : null},
			{c : Std.cast(Hero), f : "A_WALK", v : null},
			{c : Std.cast(Hero), f : "A_BEC", v : null},
			{c : Std.cast(Hero), f : "A_FACE", v : null},
			{c : Std.cast(Hero), f : "A_CREUSE", v : null},
			{c : Std.cast(Hero), f : "A_DEATH", v : null},
			{c : Std.cast(Level), f : "EMPTY", v : null},
			{c : Std.cast(Level), f : "BLOCK", v : null},
			{c : Std.cast(Level), f : "EARTH", v : null},
			{c : Std.cast(Level), f : "FALLING", v : null},
			{c : Std.cast(Level), f : "BLOCKSPE", v : null}];
	}
}
