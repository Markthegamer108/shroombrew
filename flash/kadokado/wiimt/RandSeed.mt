// The archive lacks this class: numbers that repeat for the same seed.
class RandSeed {
	var s : int;
	function new() { s = 1; }
	function setSeed( n : int ) { s = (n % 2147483646) + 1; if( s < 1 ) s = 1; }
	function random( max : int ) : int { s = (s * 16807) % 2147483647; return s % max; }
}
