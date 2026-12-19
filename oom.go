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

func wasOOMKilled(c Container) bool {
	if c.LastState.Terminated == nil {
		return false
	}
	return c.LastState.Terminated.Reason == "OOMKilled"
}
