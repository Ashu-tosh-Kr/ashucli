package shared

import (
	"github.com/charmbracelet/bubbles/list"
)

type Podslist struct {
	Pods []list.Item
}

type SetState struct {
	State Appstate
}

type SetKubeCtx struct {
	Context []list.Item
	Cur     string
	CurIdx  int
}

type SetCurPodInRoot struct {
	Val string
}
