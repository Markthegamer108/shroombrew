class Setup {
	static var NAME = "abcrevolution";
	static var SAVE = "abcrevolution";
	static var HOW = "";
	static var POINTER = true;
	static function list() : Array<{c : Setup, f : String, v : Setup}> {
		return [{c : Std.cast(Dico), f : "LENGTHS", v : null},
			{c : Std.cast(Dico), f : "WORDS", v : null},
			{c : Std.cast(Level), f : "NRAILS", v : null},
			{c : Std.cast(Level), f : "XMIN", v : null},
			{c : Std.cast(Level), f : "BASE_Y", v : null},
			{c : Std.cast(Score), f : "C1000", v : null},
			{c : Std.cast(Score), f : "C100", v : null},
			{c : Std.cast(Score), f : "C10", v : null},
			{c : Std.cast(Word), f : "SPEEDS", v : null}];
	}
}
