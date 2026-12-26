package main

import "testing"

func TestES3ScriptsLeaveTextAlone(t *testing.T) {
	for in, want := range map[string]string{
		"let a = (2 ** n);\nconst b = a;":                            "var a = Math.pow(2, n);\nvar b = a;",
		"<p>let go before</p><script>let a=1;</script><p>let it</p>": "<p>let go before</p><script>var a=1;</script><p>let it</p>",
		"<p>let go</p>": "<p>let go</p>",
	} {
		if got := es3Scripts(in); got != want {
			t.Errorf("es3Scripts(%q) = %q, want %q", in, got, want)
		}
	}
}
