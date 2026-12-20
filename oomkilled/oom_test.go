package main

import (
	"encoding/json/v2"
	"slices"
	"strings"
	"testing"
)

func TestWasOOMKilled(t *testing.T) {
	container := ContainerStatus{
		Name: "container",
		LastState: ContainerState{Terminated: &ContainerStateTerminated{
			Reason: "OOMKilled",
		}},
	}

	if got, want := wasOOMKilled(container), true; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWasOOMKilledNeverTerminated(t *testing.T) {
	container := ContainerStatus{
		Name: "container",
	}

	if got, want := wasOOMKilled(container), false; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWasOOMKilledNotRestarted(t *testing.T) {
	container := ContainerStatus{
		Name: "container",
		State: ContainerState{Terminated: &ContainerStateTerminated{
			Reason: "OOMKilled",
		}},
	}

	if got, want := wasOOMKilled(container), true; got != want {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestWasOOMKilledOtherReason(t *testing.T) {
	container := ContainerStatus{
		Name: "container",
		LastState: ContainerState{
			Terminated: &ContainerStateTerminated{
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
		Metadata: ObjectMeta{
			Name:      "pod",
			Namespace: "test-namespace",
		},
		Status: PodStatus{
			ContainerStatuses: []ContainerStatus{
				{
					Name: "container-oomkilled",
					State: ContainerState{
						Terminated: &ContainerStateTerminated{
							Reason: "OOMKilled",
						},
					},
				},
				{
					Name: "container-healthy",
				},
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

func TestFindOOMKillsFromJSON(t *testing.T) {
	podListJSON := `{
  "items": [
    {
      "metadata": { "name": "worker-7d9f", "namespace": "payments" },
      "status": {
        "containerStatuses": [
          {
            "name": "worker",
            "lastState": { "terminated": { "reason": "OOMKilled", "exitCode": 137 } }
          }
        ]
      }
    }
  ]
}`

	list := PodList{}

	err := json.UnmarshalRead(strings.NewReader(podListJSON), &list)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(list.Items) != 1 {
		t.Fatalf("got %d items, want at least 1", len(list.Items))
	}

	got := findOOMKills(list.Items[0])
	want := []OOMKill{
		{
			Container: "worker",
			Namespace: "payments",
			Pod:       "worker-7d9f",
		},
	}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
