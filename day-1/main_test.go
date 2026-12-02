package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestDustyShed(t *testing.T) {
	input, err := os.Open("testdata/example.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()

	cmd := exec.Command("go", "run", ".")
	cmd.Stdin = input

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}

	got := strings.TrimSpace(string(out))
	want := "186276"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
