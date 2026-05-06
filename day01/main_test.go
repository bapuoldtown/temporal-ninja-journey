package main

import "testing"

func TestGreet(t *testing.T) {
	got := Greet("Guri")
	want := "Hello, Guri — welcome to Go"
	if got != want {
		t.Errorf("Greet() = %q, want %q", got, want)
	}
}
