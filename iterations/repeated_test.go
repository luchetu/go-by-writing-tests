package iteration

import "testing"

func TestRepeated(t *testing.T) {

	repated := Repeated("a")
	expected := "aaaaa"

	if repated != expected {
		t.Errorf("expected %q but got %q", expected, repated)
}
}

const repeatedCount = 5

func Repeated(character string) string {
	var repeated string
	for i := 0; i < repeatedCount; i++ {
		repeated += character
	}
	return repeated

}