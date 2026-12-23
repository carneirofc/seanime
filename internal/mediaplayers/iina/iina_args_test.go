package iina

import (
	"testing"

	"github.com/rs/zerolog"
)

func TestCreateCmdKeepsFilePathPositional(t *testing.T) {
	logger := zerolog.Nop()
	m := &Iina{Logger: &logger}

	cmd, err := m.createCmd("--script=/tmp/x.lua")
	if err != nil {
		t.Fatal(err)
	}
	if got := cmd.Args[len(cmd.Args)-1]; got != "./--script=/tmp/x.lua" {
		t.Fatalf("file path became the option %q", got)
	}
}
