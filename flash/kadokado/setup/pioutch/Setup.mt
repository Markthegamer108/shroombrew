class Setup {
	static var NAME = "Pioutch";
	static var SAVE = "pioutch";
	static var HOW = "Left and Right: move\nB: use special power";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Game), f : "PLAN_BG1", v : null},
			{c : Std.cast(Game), f : "PLAN_PARTBIRD", v : null},
			{c : Std.cast(Game), f : "PLAN_BG2", v : null},
			{c : Std.cast(Game), f : "PLAN_CAISSE", v : null},
			{c : Std.cast(Game), f : "PLAN_HERO", v : null},
			{c : Std.cast(Game), f : "PLAN_PIOU", v : null},
			{c : Std.cast(Game), f : "PLAN_PART", v : null},
			{c : Std.cast(Game), f : "PLAN_BG3", v : null},
			{c : Std.cast(Game), f : "PLAN_INTERF", v : null},
			{c : Std.cast(Game), f : "SIMULTANOUS", v : null},
			{c : Std.cast(Game), f : "INIT_LIFE", v : null},
			{c : Std.cast(Game), f : "INIT_SPECIAL", v : null},
			{c : Std.cast(Game), f : "POINTS", v : null},
			{c : Std.cast(Game), f : "TYPE_PRODOWN", v : null},
			{c : Std.cast(Game), f : "ACC", v : null},
			{c : Std.cast(Game), f : "FRIC", v : null},
			{c : Std.cast(Game), f : "GRAVITY", v : null},
			{c : Std.cast(Game), f : "MINSPEED", v : null},
			{c : Std.cast(Game), f : "MAXSPEED", v : null},
			{c : Std.cast(Game), f : "PIOUSPEED", v : null},
			{c : Std.cast(Game), f : "REPEAT", v : null},
			{c : Std.cast(Game), f : "MINX", v : null},
			{c : Std.cast(Game), f : "MAXX", v : null},
			{c : Std.cast(Game), f : "MIDDLEX", v : null},
			{c : Std.cast(Game), f : "INIT_FRAMES", v : null},
			{c : Std.cast(Game), f : "MAXY", v : null},
			{c : Std.cast(Game), f : "HIGHY", v : null},
			{c : Std.cast(Game), f : "SAVEX", v : null},
			{c : Std.cast(Game), f : "SAVEY", v : null},
			{c : Std.cast(Game), f : "DOWNEGATE", v : null}];
	}
}
