package main

import corev1 "k8s.io/api/core/v1"

type OOMKill struct {
	Namespace string
	Pod       string
	Container string
}

func isOOMKilled(s corev1.ContainerState) bool {
	return s.Terminated != nil && s.Terminated.Reason == "OOMKilled"
}

func wasOOMKilled(c corev1.ContainerStatus) bool {
	return isOOMKilled(c.LastTerminationState) || isOOMKilled(c.State)
}

func findOOMKills(p corev1.Pod) []OOMKill {
	var oomKills []OOMKill

	for _, container := range p.Status.ContainerStatuses {
		if wasOOMKilled(container) {
			oomKills = append(oomKills, OOMKill{
				Namespace: p.Namespace,
				Pod:       p.Name,
				Container: container.Name,
			})
		}
	}

	return oomKills
}
