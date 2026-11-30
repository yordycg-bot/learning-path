package iteration

import (
	"fmt"
	"testing"
)

func TestRepeat(t *testing.T) {
	t.Run("repeat 0 time", func(t *testing.T) {
		got := Repeat("a", 0)
		want := ""
		assertCorrectMessage(t, got, want)
	})
	t.Run("repeat 1 time", func(t *testing.T) {
		got := Repeat("a", 1)
		want := "a"
		assertCorrectMessage(t, got, want)
	})
	t.Run("repeat 3 times", func(t *testing.T) {
		got := Repeat("ab", 3)
		want := "ababab"
		assertCorrectMessage(t, got, want)
	})
	t.Run("repeat 5 times", func(t *testing.T) {
		got := Repeat("yor", 5)
		want := "yoryoryoryoryor"
		assertCorrectMessage(t, got, want)
	})
}

func assertCorrectMessage(t testing.TB, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func BenchmarkRepeat(b *testing.B) {
	//... setup ...
	for b.Loop() {
		//... code to measure ...
		Repeat("a", 5)
	}
	//... cleanup ...
}

func ExampleRepeat() {
	repeated := Repeat("y", 10)
	fmt.Println(repeated)
	// Output: yyyyyyyyyy
}
