class Setup {
	static var NAME = "Memopsy";
	static var SAVE = "memopsy";
	static var HOW = "Point at two cards and press A.\nFind all the matching pairs.\nA wrong pair costs a life";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Card), f : "cards", v : null},
			{c : Std.cast(Const), f : "NUMCARDS", v : null},
			{c : Std.cast(Const), f : "MAXLIFE", v : null},
			{c : Std.cast(Const), f : "STARTLIFE", v : null},
			{c : Std.cast(Const), f : "LEVELS", v : null},
			{c : Std.cast(Const), f : "inc", v : null},
			{c : Std.cast(Const), f : "PLAN_BG", v : null},
			{c : Std.cast(Const), f : "PLAN_FX", v : null},
			{c : Std.cast(Const), f : "PLAN_CARD", v : null},
			{c : Std.cast(Const), f : "PLAN_LIFE", v : null},
			{c : Std.cast(Const), f : "POINTS", v : null}];
	}
}
