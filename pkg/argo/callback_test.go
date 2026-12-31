package argo_test

import (
	"strings"
	"testing"

	"github.com/Foxcapades/Argonaut/pkg/argo"
)

func TestWithCallbackNoArguments(t *testing.T) {
	var called string
	argo.NewCommandBuilder().
		WithFlag(argo.NewFlagBuilder().WithShortForm('v').
			WithCallback(func() { called += "flag " })).
		WithCallback(func() { called += "command" }).
		MustParse([]string{"tool", "-v"})

	if called != "flag command" {
		t.Errorf("callback order = %q, want flag command", called)
	}

	called = ""
	argo.NewCommandTreeBuilder().
		WithCallback(func() { called += "tree " }).
		WithBranch(argo.NewCommandBranchBuilder("add").
			WithCallback(func() { called += "branch " }).
			WithLeaf(argo.NewCommandLeafBuilder("file").
				WithCallback(func() { called += "leaf" }))).
		MustParse([]string{"tool", "add", "file"})

	if called != "tree branch leaf" {
		t.Errorf("callback order = %q, want tree branch leaf", called)
	}
}

func TestWithCallbackNamedFunctions(t *testing.T) {
	type onFlag func()
	type onCommand func(argo.Command)
	var called bool
	var command argo.Command
	argo.NewCommandBuilder().
		WithFlag(argo.NewFlagBuilder().WithShortForm('v').
			WithCallback(onFlag(func() { called = true }))).
		WithCallback(onCommand(func(c argo.Command) { command = c })).
		MustParse([]string{"tool", "-v"})

	if !called || command == nil {
		t.Error("expected both named callbacks to run")
	}
}

func TestWithCallbackNil(t *testing.T) {
	for _, cb := range []any{nil, (func())(nil), (func(argo.Command))(nil)} {
		argo.NewCommandBuilder().
			WithCallback(func() { t.Error("replaced callback ran") }).
			WithCallback(cb).
			MustParse([]string{"tool"})
	}
}

func TestWithCallbackInvalid(t *testing.T) {
	for _, cb := range []any{1, func(argo.Flag) {}, func() error { return nil }} {
		_, err := argo.NewCommandBuilder().WithCallback(cb).Parse([]string{"tool"})
		if err == nil || !strings.Contains(err.Error(), "callback") {
			t.Errorf("callback %T: expected a callback error, got %v", cb, err)
		}
	}
}
