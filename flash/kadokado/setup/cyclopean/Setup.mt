class Setup {
	static var NAME = "Cyclopean";
	static var SAVE = "cyclopean";
	static var HOW = "Left and Right: turn   Up/Down: zoom\nPoint and press A or B: shoot";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Ball), f : "RAY", v : null},
			{c : Std.cast(Ball), f : "WEIGHT", v : null},
			{c : Std.cast(Ball), f : "DASH_BOOST", v : null},
			{c : Std.cast(Bille), f : "TURN", v : null},
			{c : Std.cast(Bille), f : "RAY", v : null},
			{c : Std.cast(Bille), f : "WEIGHT", v : null},
			{c : Std.cast(Cs), f : "mcw", v : null},
			{c : Std.cast(Cs), f : "mch", v : null},
			{c : Std.cast(Cs), f : "LEVEL_SIDE", v : null},
			{c : Std.cast(Cs), f : "LEVEL_SIZE", v : null},
			{c : Std.cast(Cs), f : "MARGIN", v : null},
			{c : Std.cast(Cs), f : "SCORE_GREEN", v : null},
			{c : Std.cast(Cs), f : "SCORE_BONUS", v : null},
			{c : Std.cast(Cs), f : "SPAWN", v : null},
			{c : Std.cast(Cs), f : "TIME_MAX", v : null},
			{c : Std.cast(Cs), f : "BONUS_TIME", v : null},
			{c : Std.cast(Cs), f : "SCORE_LAP", v : null},
			{c : Std.cast(Cs), f : "SCORE_DOWNE", v : null},
			{c : Std.cast(Cs), f : "DIR", v : null},
			{c : Std.cast(Cs), f : "game", v : null},
			{c : Std.cast(Cs), f : "dm", v : null},
			{c : Std.cast(Cs), f : "AUTO_MODE", v : null},
			{c : Std.cast(Element), f : "RAY", v : null},
			{c : Std.cast(Element), f : "BUMP", v : null},
			{c : Std.cast(Game), f : "DEBUG", v : null},
			{c : Std.cast(Game), f : "DP_DOWNE", v : null},
			{c : Std.cast(Game), f : "DP_BG", v : null},
			{c : Std.cast(Game), f : "DP_DECOR", v : null},
			{c : Std.cast(Game), f : "DP_ELEMENT", v : null},
			{c : Std.cast(Game), f : "DP_PIOU", v : null},
			{c : Std.cast(Game), f : "DP_PART", v : null},
			{c : Std.cast(Game), f : "TOLERANCE", v : null},
			{c : Std.cast(Game), f : "CONTROL_TYPE", v : null},
			{c : Std.cast(RoundBouncer), f : "RAY", v : null},
			{c : Std.cast(RoundBouncer), f : "mList", v : null}];
	}
}
