package main

type Pod struct {
	Metadata ObjectMeta `json:"metadata,omitzero"`
	Status   PodStatus  `json:"status"`
}

type ObjectMeta struct {
	Name      string `json:"name,omitempty"`
	Namespace string `json:"namespace,omitempty"`
}

type PodStatus struct {
	ContainerStatuses []ContainerStatus `json:"containerStatuses,omitempty"`
}

type ContainerStatus struct {
	Name      string         `json:"name,omitempty"`
	State     ContainerState `json:"state"`
	LastState ContainerState `json:"lastState"`
}

type ContainerState struct {
	Terminated *ContainerStateTerminated `json:"terminated,omitempty"`
}

type ContainerStateTerminated struct {
	Reason   string `json:"reason,omitempty"`
	ExitCode int    `json:"exitCode,omitempty"`
}

type OOMKill struct {
	Namespace string
	Pod       string
	Container string
}

type PodList struct {
	Items []Pod `json:"items"`
}

func isOOMKilled(s ContainerState) bool {
	return s.Terminated != nil && s.Terminated.Reason == "OOMKilled"
}

func wasOOMKilled(c ContainerStatus) bool {
	return isOOMKilled(c.LastState) || isOOMKilled(c.State)
}

func findOOMKills(p Pod) []OOMKill {
	var oomKills []OOMKill

	for _, container := range p.Status.ContainerStatuses {
		if wasOOMKilled(container) {
			oomKills = append(oomKills, OOMKill{
				Namespace: p.Metadata.Namespace,
				Pod:       p.Metadata.Name,
				Container: container.Name,
			})
		}
	}

	return oomKills
}
