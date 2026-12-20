package main

type Pod struct {
	Namespace  string
	Name       string
	Containers []Container
}

type Container struct {
	Name      string
	LastState State
	State     State
}

type State struct {
	Terminated *Terminated
}

type Terminated struct {
	ExitCode int
	Reason   string
}

type OOMKill struct {
	Namespace string
	Pod       string
	Container string
}

func isOOMKilled(s State) bool {
	return s.Terminated != nil && s.Terminated.Reason == "OOMKilled"
}

func wasOOMKilled(c Container) bool {
	return isOOMKilled(c.LastState) || isOOMKilled(c.State)
}

func findOOMKills(p Pod) []OOMKill {
	var oomKills []OOMKill

	for _, container := range p.Containers {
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
