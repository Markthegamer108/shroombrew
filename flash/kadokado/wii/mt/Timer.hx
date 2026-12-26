package mt;
// Keeps a game at its speed when frames are late: tmod is 1 at 40 pictures a second.
class Timer {
	public static var wantedFPS = 40.0;
	public static var tmod = 1.0;
	public static var deltaT = 0.025;
	public static var frameCount = 0;
	static var old = 0.0;
	static var smooth = 1.0;
	public static function update() {
		frameCount++;
		var now : Float = flash.Lib.getTimer();
		if( old == 0 ) old = now - 25;
		deltaT = (now - old) / 1000;
		old = now;
		if( deltaT > 0.5 ) deltaT = 1 / wantedFPS;
		smooth = smooth * 0.95 + 0.05 * deltaT * wantedFPS;
		tmod = smooth;
	}
	public static function fps() : Float { return wantedFPS / tmod; }
}
