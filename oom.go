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

func isOOMKilled(s State) bool {
	return s.Terminated != nil && s.Terminated.Reason == "OOMKilled"
}

func wasOOMKilled(c Container) bool {
	return isOOMKilled(c.LastState) || isOOMKilled(c.State)
}
