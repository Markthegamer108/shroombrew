class Setup {
	static var NAME = "Toymaniak";
	static var SAVE = "toymaniak";
	static var HOW = "Point at toys and slots\nand press A to sort them.";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Const), f : "RAIL_Y_DELTA", v : null},
			{c : Std.cast(Const), f : "RAIL_Y_DOWNE", v : null},
			{c : Std.cast(Const), f : "RAIL_END", v : null},
			{c : Std.cast(Const), f : "COLORS", v : null},
			{c : Std.cast(Const), f : "NELEMENTS", v : null},
			{c : Std.cast(Const), f : "BONUS_PLUS20", v : null},
			{c : Std.cast(Const), f : "BONUS_SPEED", v : null},
			{c : Std.cast(Const), f : "BONUS_X2", v : null},
			{c : Std.cast(Const), f : "GAMETIME", v : null},
			{c : Std.cast(Const), f : "MAXSPEED", v : null},
			{c : Std.cast(Const), f : "C10", v : null},
			{c : Std.cast(Const), f : "SPEED_DELTA", v : null},
			{c : Std.cast(Const), f : "PRODOWN", v : null},
			{c : Std.cast(Const), f : "PRODOWN_OPTIONS", v : null},
			{c : Std.cast(Toy), f : "TOYS", v : null}];
	}
}
