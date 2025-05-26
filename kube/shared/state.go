package shared

type Appstate int

const (
	StateLoading Appstate = iota
	StateKubeCtx
	StatePods
	StateMenu
)
