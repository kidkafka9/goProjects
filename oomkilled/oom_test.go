package main

import (
	"encoding/json/v2"
	"os"
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestWasOOMKilled(t *testing.T) {
	tests := []struct {
		name   string
		status corev1.ContainerStatus
		want   bool
	}{
		{
			name: "oomkilled in last state",
			status: corev1.ContainerStatus{
				LastTerminationState: corev1.ContainerState{
					Terminated: &corev1.ContainerStateTerminated{
						Reason: "OOMKilled",
					},
				},
			},
			want: true,
		},
		{
			name: "running, never terminated",
			status: corev1.ContainerStatus{
				State: corev1.ContainerState{
					Running: &corev1.ContainerStateRunning{},
				},
			},
			want: false,
		},
		{
			name: "oomkilled in current state",
			status: corev1.ContainerStatus{
				State: corev1.ContainerState{
					Terminated: &corev1.ContainerStateTerminated{
						Reason: "OOMKilled",
					},
				},
			},
			want: true,
		},
		{
			name: "error with exit code 137",
			status: corev1.ContainerStatus{
				State: corev1.ContainerState{
					Terminated: &corev1.ContainerStateTerminated{
						Reason:   "Error",
						ExitCode: 137,
					},
				},
			},
			want: false,
		},
		{
			name: "oomkilled last time, error now",
			status: corev1.ContainerStatus{
				LastTerminationState: corev1.ContainerState{
					Terminated: &corev1.ContainerStateTerminated{
						Reason: "OOMKilled",
					},
				},
				State: corev1.ContainerState{
					Terminated: &corev1.ContainerStateTerminated{
						Reason:   "Error",
						ExitCode: 137,
					},
				},
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := wasOOMKilled(tt.status); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFindOOMKills(t *testing.T) {
	pod := corev1.Pod{
		Name:      "pod",
		Namespace: "test-namespace",
		Status: corev1.PodStatus{
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "container-oomkilled",
					State: corev1.ContainerState{
						Terminated: &corev1.ContainerStateTerminated{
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

func TestFindOOMKillsFromFixture(t *testing.T) {
	f, err := os.Open("testdata/pods.json")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer f.Close()

	var list corev1.PodList
	if err := json.UnmarshalRead(f, &list); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}

	var got []OOMKill
	for _, pod := range list.Items {
		got = append(got, findOOMKills(pod)...)
	}

	want := []OOMKill{
		{Namespace: "payments", Pod: "worker-7d9f", Container: "worker"},
		{Namespace: "data", Pod: "batch-import-x2k4p", Container: "importer"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFindOOMKillsInitContainer(t *testing.T) {
	pod := corev1.Pod{
		Name:      "pod",
		Namespace: "test-namespace",
		Status: corev1.PodStatus{
			InitContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "container-init-oomkilled",
					State: corev1.ContainerState{
						Terminated: &corev1.ContainerStateTerminated{
							Reason: "OOMKilled",
						},
					},
				},
			},
			ContainerStatuses: []corev1.ContainerStatus{
				{
					Name: "container",
					State: corev1.ContainerState{
						Waiting: &corev1.ContainerStateWaiting{
							Reason: "PodInitializing",
						},
					},
				},
			},
		},
	}

	got := findOOMKills(pod)
	want := []OOMKill{
		{Container: "container-init-oomkilled", Pod: "pod", Namespace: "test-namespace"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %+v, want %v", got, want)
	}
}
