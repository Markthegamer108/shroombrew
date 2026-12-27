class Setup {
	static var NAME = "Drakhan";
	static var SAVE = "drakhan";
	static var HOW = "Point and press A to shoot.\nLeft and Right: turn the wheel.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Ball), f : "TENSE_LIMIT", v : null},
			{c : Std.cast(Ball), f : "TENSE_POWER", v : null},
			{c : Std.cast(Ball), f : "RECAL_SPEED", v : null},
			{c : Std.cast(Cs), f : "RAY", v : null},
			{c : Std.cast(Cs), f : "WW", v : null},
			{c : Std.cast(Cs), f : "HH", v : null},
			{c : Std.cast(Cs), f : "mcw", v : null},
			{c : Std.cast(Cs), f : "mch", v : null},
			{c : Std.cast(Cs), f : "GRID_RAY", v : null},
			{c : Std.cast(Cs), f : "WHEEL_RAY", v : null},
			{c : Std.cast(Cs), f : "LAUNCH_RAY", v : null},
			{c : Std.cast(Cs), f : "STEP_CONTROL", v : null},
			{c : Std.cast(Cs), f : "STEP_FLY", v : null},
			{c : Std.cast(Cs), f : "STEP_BLAST", v : null},
			{c : Std.cast(Cs), f : "STEP_FALL", v : null},
			{c : Std.cast(Cs), f : "STEP_SPAWN_CENTER", v : null},
			{c : Std.cast(Cs), f : "STEP_DEATH", v : null},
			{c : Std.cast(Cs), f : "DIR", v : null},
			{c : Std.cast(Cs), f : "COMBO_LIMIT", v : null},
			{c : Std.cast(Cs), f : "COLOR_START", v : null},
			{c : Std.cast(Cs), f : "COLOR_RYTHM", v : null},
			{c : Std.cast(Cs), f : "ICE_TURN_MIN", v : null},
			{c : Std.cast(Cs), f : "ICE_PROGRESSION", v : null},
			{c : Std.cast(Cs), f : "ICE_MIN", v : null},
			{c : Std.cast(Cs), f : "ICE_MAX", v : null},
			{c : Std.cast(Cs), f : "MU_TURN_MIN", v : null},
			{c : Std.cast(Cs), f : "MU_PROGRESSION", v : null},
			{c : Std.cast(Cs), f : "MU_MIN", v : null},
			{c : Std.cast(Cs), f : "MU_MAX", v : null},
			{c : Std.cast(Cs), f : "C1000", v : null},
			{c : Std.cast(Cs), f : "C2000", v : null},
			{c : Std.cast(Cs), f : "SCORE_COMBO_DOWNE", v : null},
			{c : Std.cast(Cs), f : "SCORE_COMBO_BONUS", v : null},
			{c : Std.cast(Cs), f : "SCORE_STAR", v : null},
			{c : Std.cast(Cs), f : "game", v : null},
			{c : Std.cast(Game), f : "DP_BALL", v : null},
			{c : Std.cast(Game), f : "DP_PART", v : null},
			{c : Std.cast(Game), f : "BLAST_TIME", v : null},
			{c : Std.cast(Game), f : "FALL_WAIT", v : null},
			{c : Std.cast(Game), f : "HAND_SPEED_COEF", v : null}];
	}
}
