package main

import (
	"slices"
	"testing"
)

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

func TestWasOOMKilledOtherReason(t *testing.T) {
	container := Container{
		Name: "container",
		LastState: State{
			Terminated: &Terminated{
				Reason:   "Error",
				ExitCode: 137,
			},
		},
	}
	if got, want := wasOOMKilled(container), false; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFindOOMKills(t *testing.T) {
	pod := Pod{
		Name:      "pod",
		Namespace: "test-namespace",
		Containers: []Container{
			{
				Name: "container-oomkilled",
				State: State{
					Terminated: &Terminated{
						Reason: "OOMKilled",
					},
				},
			},
			{
				Name: "container-healthy",
			},
		},
	}
	got := findOOMKills(pod)
	want := []OOMKill{
		{
			Container: "container-oomkilled",
			Namespace: "test-namespace",
			Pod:       "pod",
		},
	}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
