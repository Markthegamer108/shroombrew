class Setup {
	static var NAME = "Popcorn";
	static var SAVE = "popcorn";
	static var HOW = "Left and Right: move\nB: jump   +: confirm";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Boss), f : "FR_END_STD", v : null},
			{c : Std.cast(Boss), f : "FR_START_LAUNCH", v : null},
			{c : Std.cast(Boss), f : "FR_END_LAUNCH", v : null},
			{c : Std.cast(Boss), f : "LIFE", v : null},
			{c : Std.cast(Boss), f : "MARGIN", v : null},
			{c : Std.cast(Corn), f : "FRAME_MAX", v : null},
			{c : Std.cast(Corn), f : "RAY", v : null},
			{c : Std.cast(Cs), f : "mcw", v : null},
			{c : Std.cast(Cs), f : "mch", v : null},
			{c : Std.cast(Cs), f : "HEIGHT", v : null},
			{c : Std.cast(Cs), f : "MARGIN", v : null},
			{c : Std.cast(Cs), f : "COMBO", v : null},
			{c : Std.cast(Cs), f : "SCORE_BOSS", v : null},
			{c : Std.cast(Cs), f : "SCORE_HIT", v : null},
			{c : Std.cast(Cs), f : "DIR", v : null},
			{c : Std.cast(Cs), f : "CM_GREY", v : null},
			{c : Std.cast(Cs), f : "CM_STD", v : null},
			{c : Std.cast(Cs), f : "game", v : null},
			{c : Std.cast(Game), f : "LIMIT", v : null},
			{c : Std.cast(Game), f : "DP_DOWNE", v : null},
			{c : Std.cast(Game), f : "DP_BG", v : null},
			{c : Std.cast(Game), f : "DP_DECOR", v : null},
			{c : Std.cast(Game), f : "DP_CORN", v : null},
			{c : Std.cast(Game), f : "DP_PIOU", v : null},
			{c : Std.cast(Game), f : "DP_PART", v : null},
			{c : Std.cast(Game), f : "TOLERANCE", v : null},
			{c : Std.cast(Game), f : "DEBUG", v : null},
			{c : Std.cast(Game), f : "SCROLL_DECAL", v : null},
			{c : Std.cast(Hero), f : "WALK_FRAME_MAX", v : null},
			{c : Std.cast(Hero), f : "FLIGHT_CONTROL", v : null},
			{c : Std.cast(Hero), f : "RAY", v : null},
			{c : Std.cast(Hero), f : "SP_FRICT", v : null},
			{c : Std.cast(Hero), f : "ACC", v : null},
			{c : Std.cast(Hero), f : "CLIMB_MAX", v : null},
			{c : Std.cast(Hero), f : "CLIMB_SPEED", v : null},
			{c : Std.cast(RoundBouncer), f : "RAY", v : null},
			{c : Std.cast(RoundBouncer), f : "mList", v : null}];
	}
}
