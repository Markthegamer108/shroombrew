package main

import (
	"os"
	"testing"
)

func TestDebugEnv(t *testing.T) {
	t.Logf("DIRECT_SD=%q NATIVE_EC=%q", os.Getenv("SHROOMBREW_DIRECT_SD"), os.Getenv("SHROOMBREW_NATIVE_EC"))
}