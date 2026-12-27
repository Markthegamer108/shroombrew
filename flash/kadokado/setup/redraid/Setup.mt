class Setup {
	static var NAME = "Red Raid";
	static var SAVE = "redraid";
	static var HOW = "Point at a soldier and press A.\nPress A on the ground to send them.\nDrag to pick a group. B: the rest.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Ally), f : "sel", v : null},
			{c : Std.cast(Cs), f : "mcw", v : null},
			{c : Std.cast(Cs), f : "mch", v : null},
			{c : Std.cast(Cs), f : "game", v : null},
			{c : Std.cast(Cs), f : "C1", v : null},
			{c : Std.cast(Cs), f : "C15", v : null},
			{c : Std.cast(Cs), f : "C250", v : null},
			{c : Std.cast(Cs), f : "C500", v : null},
			{c : Std.cast(Cs), f : "C1500", v : null},
			{c : Std.cast(Cs), f : "C2000", v : null},
			{c : Std.cast(Cs), f : "C5000", v : null},
			{c : Std.cast(Cs), f : "RENFORT_STATS", v : null},
			{c : Std.cast(Cs), f : "SELECT_TRESHOLD", v : null},
			{c : Std.cast(Cs), f : "DIF_RATE", v : null},
			{c : Std.cast(Cs), f : "GAME_MODE", v : null},
			{c : Std.cast(Cs), f : "SELECT_MODE", v : null},
			{c : Std.cast(Cs), f : "SPACE_MODE", v : null},
			{c : Std.cast(Game), f : "DP_BG", v : null},
			{c : Std.cast(Game), f : "DP_GROUND", v : null},
			{c : Std.cast(Game), f : "DP_SHADOW", v : null},
			{c : Std.cast(Game), f : "DP_SELECTOR", v : null},
			{c : Std.cast(Game), f : "DP_BONUS", v : null},
			{c : Std.cast(Game), f : "DP_UNITS", v : null},
			{c : Std.cast(Game), f : "DP_PART", v : null},
			{c : Std.cast(Game), f : "DP_FLY", v : null},
			{c : Std.cast(Game), f : "DP_DRAW", v : null},
			{c : Std.cast(Game), f : "DP_INTERFACE", v : null},
			{c : Std.cast(Game), f : "RENFORT", v : null},
			{c : Std.cast(Grenade), f : "SPEED", v : null},
			{c : Std.cast(Grenade), f : "RAY", v : null},
			{c : Std.cast(Grenade), f : "DAMAGE", v : null},
			{c : Std.cast(Medic), f : "HEAL_RANGE", v : null},
			{c : Std.cast(Medic), f : "SEEK_RANGE", v : null},
			{c : Std.cast(Medic), f : "HEAL_RATE", v : null}];
	}
}
