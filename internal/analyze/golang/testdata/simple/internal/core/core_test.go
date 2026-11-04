package core

import "testing"

func testHelper() int { return helper() }

func TestRun(t *testing.T) {
	var r Runner
	r.Run()
	_ = testHelper()
}
