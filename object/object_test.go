package object

import "testing"

func TestVerseHashKey(t *testing.T) {
	hello1 := &Verse{Value: "Hello World"}
	hello2 := &Verse{Value: "Hello World"}
	diff1 := &Verse{Value: "My name is johnny"}
	diff2 := &Verse{Value: "My name is johnny"}
	if hello1.HashKey() != hello2.HashKey() {
		t.Errorf("verses with same content have different hash keys")
	}
	if diff1.HashKey() != diff2.HashKey() {
		t.Errorf("verses with same content have different hash keys")
	}
	if hello1.HashKey() == diff1.HashKey() {
		t.Errorf("verses with different content have same hash keys")
	}
}
