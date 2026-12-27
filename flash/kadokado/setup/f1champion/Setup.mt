class Setup {
	static var NAME = "F1 Champion";
	static var SAVE = "f1champion";
	static var HOW = "Left and Right: steer\nUp: accelerate";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "WIDTH", v : null},
			{c : Std.cast(Const), f : "HEIGHT", v : null},
			{c : Std.cast(Const), f : "MINSPEED", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_TRAIL", v : null},
			{c : Std.cast(Const), f : "PLAN_F1", v : null},
			{c : Std.cast(Const), f : "PLAN_OPTION", v : null},
			{c : Std.cast(Const), f : "PLAN_PART", v : null},
			{c : Std.cast(Const), f : "PLAN_INTERFACE", v : null},
			{c : Std.cast(Const), f : "CAR_SCALE", v : null},
			{c : Std.cast(Const), f : "SHADOW_X", v : null},
			{c : Std.cast(Const), f : "SHADOW_Y", v : null},
			{c : Std.cast(Const), f : "MAXLIFE", v : null},
			{c : Std.cast(Const), f : "OPTIONS_PROBA", v : null},
			{c : Std.cast(Const), f : "OPTIONS", v : null},
			{c : Std.cast(Game), f : "BONUS", v : null},
			{c : Std.cast(Level), f : "DELTA", v : null}];
	}
}
