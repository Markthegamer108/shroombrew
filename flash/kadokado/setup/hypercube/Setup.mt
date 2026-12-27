class Setup {
	static var NAME = "Hypercube";
	static var SAVE = "hypercube";
	static var HOW = "Point and press A to grab cubes.\nB: rotate or release.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Cs), f : "mcw", v : null},
			{c : Std.cast(Cs), f : "mch", v : null},
			{c : Std.cast(Cs), f : "SHAPE_SIZE", v : null},
			{c : Std.cast(Cs), f : "SHAPE_VOLUME", v : null},
			{c : Std.cast(Cs), f : "COMBO_MIN", v : null},
			{c : Std.cast(Cs), f : "PIECE_SPEED", v : null},
			{c : Std.cast(Cs), f : "PIECE_INTERVAL", v : null},
			{c : Std.cast(Cs), f : "TIMER_MAX", v : null},
			{c : Std.cast(Cs), f : "C100", v : null},
			{c : Std.cast(Game), f : "DP_BG", v : null},
			{c : Std.cast(Game), f : "DP_SCORE", v : null},
			{c : Std.cast(Game), f : "DP_GROUND", v : null},
			{c : Std.cast(Game), f : "DP_PIECES", v : null},
			{c : Std.cast(Game), f : "DP_PARTS", v : null},
			{c : Std.cast(Game), f : "DP_HAND", v : null},
			{c : Std.cast(Game), f : "SIZE", v : null},
			{c : Std.cast(Game), f : "DIR", v : null},
			{c : Std.cast(Game), f : "VANISH_SPEED", v : null},
			{c : Std.cast(Game), f : "PIECE_LIST", v : null}];
	}
}
