class Setup {
	static var NAME = "Oursouinvader";
	static var SAVE = "oursouinvader";
	static var HOW = "+Control Pad: move\nB: shoot";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Bonus), f : "STATS", v : null},
			{c : Std.cast(Cs), f : "mcw", v : null},
			{c : Std.cast(Cs), f : "mch", v : null},
			{c : Std.cast(Cs), f : "SEC", v : null},
			{c : Std.cast(Cs), f : "MARGE", v : null},
			{c : Std.cast(Cs), f : "SCORE_FROG", v : null},
			{c : Std.cast(Cs), f : "SCORE_CRABE", v : null},
			{c : Std.cast(Cs), f : "SCORE_OCTO", v : null},
			{c : Std.cast(Cs), f : "SCORE_BOMBER", v : null},
			{c : Std.cast(Cs), f : "SCORE_OYSTER", v : null},
			{c : Std.cast(Cs), f : "SCORE_BOSS", v : null},
			{c : Std.cast(Cs), f : "SCORE_BONUS", v : null},
			{c : Std.cast(Cs), f : "game", v : null},
			{c : Std.cast(Game), f : "FL_CHEAT", v : null},
			{c : Std.cast(Game), f : "BASESPEED", v : null},
			{c : Std.cast(Game), f : "MAXSPEED", v : null},
			{c : Std.cast(Game), f : "MONSTERLEVELMAX", v : null},
			{c : Std.cast(Game), f : "MONSTERS", v : null},
			{c : Std.cast(Ship), f : "RAY", v : null},
			{c : Std.cast(Ship), f : "COOLDOWN", v : null}];
	}
}
