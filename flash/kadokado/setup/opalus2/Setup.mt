class Setup {
	static var NAME = "Opalus 2";
	static var SAVE = "opalus2";
	static var HOW = "Point at gems and press A\nto select and clear them.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Blob), f : "RANGE", v : null},
			{c : Std.cast(Blob), f : "TURN_SPEED", v : null},
			{c : Std.cast(Blob), f : "EPAISSEUR", v : null},
			{c : Std.cast(Blob), f : "FL_SHADE", v : null},
			{c : Std.cast(Cs), f : "mcw", v : null},
			{c : Std.cast(Cs), f : "mch", v : null},
			{c : Std.cast(Cs), f : "SIZE", v : null},
			{c : Std.cast(Cs), f : "GRID_MAX", v : null},
			{c : Std.cast(Cs), f : "DIR", v : null},
			{c : Std.cast(Cs), f : "PROB", v : null},
			{c : Std.cast(Cs), f : "SCORE_FALL", v : null},
			{c : Std.cast(Cs), f : "SCORE_BALL", v : null},
			{c : Std.cast(Cs), f : "SCORE_BONUS", v : null},
			{c : Std.cast(Cs), f : "PROB_SUM", v : null},
			{c : Std.cast(Cs), f : "TIME_EXPLODE", v : null},
			{c : Std.cast(Cs), f : "TIME_FALL", v : null},
			{c : Std.cast(Cs), f : "TURN", v : null},
			{c : Std.cast(Cs), f : "DEC_TURN", v : null},
			{c : Std.cast(Cs), f : "C1000", v : null},
			{c : Std.cast(Cs), f : "game", v : null},
			{c : Std.cast(Game), f : "DP_FRUIT", v : null},
			{c : Std.cast(Game), f : "DP_PART", v : null},
			{c : Std.cast(Game), f : "BLAST_TIME", v : null},
			{c : Std.cast(Game), f : "FALL_WAIT", v : null},
			{c : Std.cast(Game), f : "HAND_SPEED_COEF", v : null},
			{c : Std.cast(Game), f : "FL_ENLIGHT", v : null}];
	}
}
