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

func findOOMKillsIn(statuses []corev1.ContainerStatus, namespace, podName string) []OOMKill {
	var oomKills []OOMKill

	for _, status := range statuses {
		if wasOOMKilled(status) {
			oomKills = append(oomKills, OOMKill{
				Namespace: namespace,
				Pod:       podName,
				Container: status.Name,
			})
		}
	}

	return oomKills
}

func findOOMKills(p corev1.Pod) []OOMKill {
	containerKills := findOOMKillsIn(p.Status.ContainerStatuses, p.Namespace, p.Name)
	initKills := findOOMKillsIn(p.Status.InitContainerStatuses, p.Namespace, p.Name)

	return append(containerKills, initKills...)
}
