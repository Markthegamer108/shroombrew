class Setup {
	static var NAME = "Quadrikolor";
	static var SAVE = "quadrikolor";
	static var HOW = "Aim with the pointer and press A.\nPress A again at the right speed.\nB: cancel and aim again.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "NBALLS", v : null},
			{c : Std.cast(Const), f : "BALL_RAY", v : null},
			{c : Std.cast(Const), f : "MIN_SPEED", v : null},
			{c : Std.cast(Const), f : "MAX_SPEED", v : null},
			{c : Std.cast(Const), f : "FRICTION", v : null},
			{c : Std.cast(Const), f : "SHIP_MASS", v : null},
			{c : Std.cast(Const), f : "BALL_MASS", v : null},
			{c : Std.cast(Const), f : "BOUNDS_COEF", v : null},
			{c : Std.cast(Const), f : "EPSILON", v : null},
			{c : Std.cast(Const), f : "SHIP_LIMIT", v : null},
			{c : Std.cast(Const), f : "LIMIT", v : null},
			{c : Std.cast(Const), f : "COLORS", v : null},
			{c : Std.cast(Const), f : "C5000", v : null},
			{c : Std.cast(Const), f : "POINTS", v : null},
			{c : Std.cast(Const), f : "MIN_Y", v : null},
			{c : Std.cast(Const), f : "PLAN_LINE", v : null},
			{c : Std.cast(Const), f : "PLAN_BALL", v : null},
			{c : Std.cast(Const), f : "PLAN_INTERF", v : null},
			{c : Std.cast(Const), f : "INIT_MIN_DIST", v : null},
			{c : Std.cast(Const), f : "MAX_CARBU", v : null},
			{c : Std.cast(Const), f : "INIT_CARBU", v : null},
			{c : Std.cast(Const), f : "MIN_LINE", v : null},
			{c : Std.cast(Const), f : "DELTA_LINE", v : null},
			{c : Std.cast(Game), f : "CHOOSE_WAY", v : null},
			{c : Std.cast(Game), f : "CHOOSE_SPEED", v : null},
			{c : Std.cast(Game), f : "IGNITION", v : null},
			{c : Std.cast(Game), f : "SIMULATE", v : null},
			{c : Std.cast(Game), f : "GAMEOVER", v : null},
			{c : Std.cast(Game), f : "FICHE", v : null}];
	}
}
