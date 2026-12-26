class Setup {
	static var NAME = "Paradice";
	static var SAVE = "paradice";
	static var HOW = "Left and Right: turn the row of ice\nUp or B: push it up\nJoin blocks of one color";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Ball), f : "BDIR", v : null},
			{c : Std.cast(Cs), f : "mcw", v : null},
			{c : Std.cast(Cs), f : "mch", v : null},
			{c : Std.cast(Cs), f : "XMAX", v : null},
			{c : Std.cast(Cs), f : "YMAX", v : null},
			{c : Std.cast(Cs), f : "LIMIT_GAMEOVER", v : null},
			{c : Std.cast(Cs), f : "SQ", v : null},
			{c : Std.cast(Cs), f : "MD", v : null},
			{c : Std.cast(Cs), f : "ML", v : null},
			{c : Std.cast(Cs), f : "PLAY_LEVEL", v : null},
			{c : Std.cast(Cs), f : "FILL_LEVEL", v : null},
			{c : Std.cast(Cs), f : "COMBO_SIZE", v : null},
			{c : Std.cast(Cs), f : "PLAY_TIMER", v : null},
			{c : Std.cast(Cs), f : "DESTROY_TIMER", v : null},
			{c : Std.cast(Cs), f : "GROUND_CONTROL_SPEED", v : null},
			{c : Std.cast(Cs), f : "FL_DISPLAY_TIMER", v : null},
			{c : Std.cast(Cs), f : "C0", v : null},
			{c : Std.cast(Cs), f : "game", v : null},
			{c : Std.cast(Game), f : "DP_BG", v : null},
			{c : Std.cast(Game), f : "DP_BALL", v : null},
			{c : Std.cast(Game), f : "DP_GROUND", v : null},
			{c : Std.cast(Game), f : "DP_PART", v : null},
			{c : Std.cast(Game), f : "DP_CACHE", v : null},
			{c : Std.cast(Game), f : "CDIR", v : null},
			{c : Std.cast(Ground), f : "SPEED", v : null},
			{c : Std.cast(Ground), f : "SPECIAL_PROBA", v : null},
			{c : Std.cast(ScoreBubble), f : "TEXTCOLOR", v : null}];
	}
}
