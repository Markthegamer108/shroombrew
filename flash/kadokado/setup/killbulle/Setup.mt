class Setup {
	static var NAME = "Kill Bulle";
	static var SAVE = "killbulle";
	static var HOW = "Left and Right: move\nB: shoot bubbles";
	static var POINTER = false;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "PLAN_CORDE", v : null},
			{c : Std.cast(Const), f : "PLAN_GRAPIN", v : null},
			{c : Std.cast(Const), f : "PLAN_BONUS", v : null},
			{c : Std.cast(Const), f : "PLAN_HERO", v : null},
			{c : Std.cast(Const), f : "PLAN_BLOB", v : null},
			{c : Std.cast(Const), f : "WIDTH", v : null},
			{c : Std.cast(Const), f : "BLOB_PRODOWN", v : null},
			{c : Std.cast(Const), f : "MINY", v : null},
			{c : Std.cast(Const), f : "C20", v : null},
			{c : Std.cast(Const), f : "C5000", v : null},
			{c : Std.cast(Const), f : "BONUS_START_LEVEL", v : null},
			{c : Std.cast(Const), f : "BONUS_PRODOWN", v : null},
			{c : Std.cast(Grapin), f : "DOWNEY", v : null}];
	}
}
