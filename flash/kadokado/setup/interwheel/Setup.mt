class Setup {
	static var NAME = "Interwheel";
	static var SAVE = "interwheel";
	static var HOW = "Point and press A or B\nto launch through the turning wheels.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Blob), f : "GROUND_SPEED", v : null},
			{c : Std.cast(Blob), f : "RAY", v : null},
			{c : Std.cast(Blob), f : "WEIGHT", v : null},
			{c : Std.cast(Blob), f : "JUMP", v : null},
			{c : Std.cast(Blob), f : "JUMP_SIDE_ANGLE", v : null},
			{c : Std.cast(Cs), f : "mcw", v : null},
			{c : Std.cast(Cs), f : "mch", v : null},
			{c : Std.cast(Cs), f : "SIDE", v : null},
			{c : Std.cast(Cs), f : "SPACE", v : null},
			{c : Std.cast(Cs), f : "LIFEW_WHEEL", v : null},
			{c : Std.cast(Cs), f : "START_WHEEL_ID", v : null},
			{c : Std.cast(Cs), f : "WMAX", v : null},
			{c : Std.cast(Cs), f : "DIF", v : null},
			{c : Std.cast(Cs), f : "WHEEL_SPEED_MIN", v : null},
			{c : Std.cast(Cs), f : "WHEEL_SPEED_MAX", v : null},
			{c : Std.cast(Cs), f : "WHEEL_SPEED_RANDOM", v : null},
			{c : Std.cast(Cs), f : "WHEEL_DIST_MIN", v : null},
			{c : Std.cast(Cs), f : "WHEEL_DIST_MAX", v : null},
			{c : Std.cast(Cs), f : "WHEEL_RAY_MIN", v : null},
			{c : Std.cast(Cs), f : "WHEEL_RAY_MAX", v : null},
			{c : Std.cast(Cs), f : "WHEEL_RAY_RANDOM", v : null},
			{c : Std.cast(Cs), f : "DIF_RANDOMIZER", v : null},
			{c : Std.cast(Cs), f : "WATER_TIMER", v : null},
			{c : Std.cast(Cs), f : "WATER_SPEED", v : null},
			{c : Std.cast(Cs), f : "WATER_SPEED_INC", v : null},
			{c : Std.cast(Cs), f : "DROWN_LIMIT", v : null},
			{c : Std.cast(Cs), f : "SCORE_PASTILLE", v : null},
			{c : Std.cast(Cs), f : "game", v : null},
			{c : Std.cast(Game), f : "DP_BG", v : null},
			{c : Std.cast(Game), f : "DP_SHADE", v : null},
			{c : Std.cast(Game), f : "DP_OIL", v : null},
			{c : Std.cast(Game), f : "DP_BLOB", v : null},
			{c : Std.cast(Game), f : "DP_WHEEL", v : null},
			{c : Std.cast(Game), f : "DP_STAR", v : null},
			{c : Std.cast(Game), f : "DP_PART", v : null},
			{c : Std.cast(Game), f : "DP_WATER", v : null},
			{c : Std.cast(Game), f : "DP_WPART", v : null},
			{c : Std.cast(Game), f : "DEBUG", v : null},
			{c : Std.cast(Wheel), f : "MINE_SPACE", v : null}];
	}
}
