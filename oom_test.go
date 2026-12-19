package main

import "testing"

func TestWasOOMKilled(t *testing.T) {
	container := Container{
		Name: "container",
		LastState: State{
			Terminated: &Terminated{
				Reason: "OOMKilled",
			},
		},
	}

	if got, want := wasOOMKilled(container), true; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWasOOMKilledNeverTerminated(t *testing.T) {
	container := Container{
		Name: "container",
	}

	if got, want := wasOOMKilled(container), false; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWasOOMKilledNotRestarted(t *testing.T) {
	container := Container{
		Name: "container",
		State: State{
			Terminated: &Terminated{
				Reason: "OOMKilled",
			},
		},
	}
	if got, want := wasOOMKilled(container), true; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}
