package shared

import (
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

func GetPodsCmd(context string) tea.Cmd {
	return func() tea.Msg {
		pods := GetPods(context)
		podslist := MakeItems(pods)
		return Podslist{
			Pods: podslist,
		}
	}
}

func SetKubeCtxCmd(context []list.Item, cur string, curIdx int) tea.Cmd {
	return func() tea.Msg {
		return SetKubeCtx{
			Context: context,
			Cur:     cur,
			CurIdx:  curIdx,
		}

	}
}

func GetLogs(context []list.Item, cur string, curIdx int) tea.Cmd {
	return func() tea.Msg {
		return SetKubeCtx{
			Context: context,
			Cur:     cur,
			CurIdx:  curIdx,
		}

	}
}
