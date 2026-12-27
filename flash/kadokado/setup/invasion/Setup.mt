class Setup {
	static var NAME = "Invasion";
	static var SAVE = "invasion";
	static var HOW = "Press A on an empty square to place a soldier.\nWhen your line is longer, point at that side\nof an enemy and press A to attack.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "WIDTH", v : null},
			{c : Std.cast(Const), f : "HEIGHT", v : null},
			{c : Std.cast(Const), f : "SIZE", v : null},
			{c : Std.cast(Const), f : "DX", v : null},
			{c : Std.cast(Const), f : "DY", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_CASES", v : null},
			{c : Std.cast(Const), f : "PLAN_PERSO", v : null},
			{c : Std.cast(Const), f : "PLAN_CURSOR", v : null},
			{c : Std.cast(Const), f : "PLAN_FX", v : null},
			{c : Std.cast(Const), f : "SATT", v : null},
			{c : Std.cast(Const), f : "SDEF", v : null},
			{c : Std.cast(Const), f : "SNOATT", v : null},
			{c : Std.cast(Const), f : "SNODEF", v : null},
			{c : Std.cast(Const), f : "SMARK", v : null},
			{c : Std.cast(Const), f : "SDEF_FIRST", v : null},
			{c : Std.cast(Const), f : "PROBAS_MONSTERS", v : null},
			{c : Std.cast(Const), f : "HERO_DEATH_POINTS", v : null},
			{c : Std.cast(Const), f : "HERO_KEEP_POINTS", v : null},
			{c : Std.cast(Const), f : "MONSTER_POINTS", v : null},
			{c : Std.cast(Const), f : "MONSTER_KEEP_POINTS", v : null},
			{c : Std.cast(Const), f : "GROUP_BONUS", v : null},
			{c : Std.cast(Game), f : "PLACE", v : null},
			{c : Std.cast(Game), f : "ATTACK", v : null},
			{c : Std.cast(Game), f : "END", v : null},
			{c : Std.cast(Game), f : "EXIT", v : null},
			{c : Std.cast(Game), f : "ANIM", v : null}];
	}
}
