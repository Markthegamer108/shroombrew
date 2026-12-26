package mt.flash;
// An array without the original's cheat check.
class PArray<T> extends Array<T> {
	public var cheat : Bool;
	public function new() { super(); cheat = false; }
	public function set( pos : Int, v : T ) { this[pos] = v; }
}
