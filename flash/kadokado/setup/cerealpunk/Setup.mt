class Setup {
	static var NAME = "Cereal Punk";
	static var SAVE = "cerealpunk";
	static var HOW = "Left and Right: move\nUp: grab   Down: drop";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "WIDTH", v : null},
			{c : Std.cast(Const), f : "HEIGHT", v : null},
			{c : Std.cast(Const), f : "PIERRE_LIFE", v : null},
			{c : Std.cast(Const), f : "DX", v : null},
			{c : Std.cast(Const), f : "DY", v : null},
			{c : Std.cast(Const), f : "YLIMIT", v : null},
			{c : Std.cast(Const), f : "NLEGS", v : null},
			{c : Std.cast(Const), f : "BULLE", v : null},
			{c : Std.cast(Const), f : "PIERRE", v : null},
			{c : Std.cast(Const), f : "GOLD", v : null},
			{c : Std.cast(Const), f : "C100", v : null},
			{c : Std.cast(Const), f : "C1000", v : null},
			{c : Std.cast(Const), f : "C5000", v : null},
			{c : Std.cast(Const), f : "BONUS1", v : null},
			{c : Std.cast(Const), f : "BONUS2", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_HERO", v : null},
			{c : Std.cast(Const), f : "PLAN_LEGUME", v : null},
			{c : Std.cast(Const), f : "PLAN_POP", v : null},
			{c : Std.cast(Const), f : "PLAN_INTERF", v : null},
			{c : Std.cast(Hero), f : "WAIT", v : null},
			{c : Std.cast(Hero), f : "WAIT_LOCK", v : null},
			{c : Std.cast(Hero), f : "JUMP", v : null},
			{c : Std.cast(Hero), f : "END_JUMP", v : null},
			{c : Std.cast(Hero), f : "TAKE", v : null},
			{c : Std.cast(Hero), f : "END_TAKE", v : null},
			{c : Std.cast(Hero), f : "PUT", v : null},
			{c : Std.cast(Hero), f : "END_PUT", v : null}];
	}
}
