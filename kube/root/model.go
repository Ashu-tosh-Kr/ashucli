package root

import (
	"fmt"

	"github.com/Ashu-tosh-Kr/ashucli/kube/kubectx"
	"github.com/Ashu-tosh-Kr/ashucli/kube/menu"
	"github.com/Ashu-tosh-Kr/ashucli/kube/pods"
	"github.com/Ashu-tosh-Kr/ashucli/kube/shared"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	state   shared.Appstate
	kubeCtx kubectx.Model
	menu    menu.Model
	pods    pods.Model
	loader  spinner.Model
	curPod  string
}

func NewModel() Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))
	model := Model{
		state:   shared.StateKubeCtx,
		pods:    pods.NewPodsModel(),
		kubeCtx: kubectx.NewKubeCtxModel(),
		menu:    menu.NewModel(),
		loader:  s,
	}
	return model
}

func (m Model) Init() tea.Cmd {
	cmd := m.kubeCtx.Init()
	m.pods.Init()
	return cmd
}

func (m Model) View() string {
	switch m.state {
	case shared.StateLoading:
		return fmt.Sprintf("%s Fetching...", m.loader.View())
	case shared.StateKubeCtx:
		return m.kubeCtx.View()
	case shared.StatePods:
		return m.pods.View()
	case shared.StateMenu:
		return m.menu.View()
	default:
		return m.pods.View()
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case shared.SetState:
		m.state = msg.State
	case shared.Podslist:
		m.state = shared.StatePods
	case shared.SetCurPodInRoot:
		m.curPod = msg.Val
	case tea.WindowSizeMsg:
		kubemodel, cmdKube := m.kubeCtx.Update(msg)
		podsmodel, cmdP := m.pods.Update(msg)
		menumodel, cmdM := m.menu.Update(msg)
		if asserted, ok := kubemodel.(kubectx.Model); ok {
			m.kubeCtx = asserted

		}
		if asserted, ok := podsmodel.(pods.Model); ok {
			m.pods = asserted

		}
		if asserted, ok := menumodel.(menu.Model); ok {
			m.menu = asserted

		}
		return m, tea.Batch(cmdKube, cmdP, cmdM)
	}

	switch m.state {
	case shared.StateLoading:
		var cmd tea.Cmd
		m.loader, cmd = m.loader.Update(msg)
		return m, tea.Batch(cmd, m.loader.Tick)
	case shared.StateKubeCtx:
		model, cmd := m.kubeCtx.Update(msg)
		if asserted, ok := model.(kubectx.Model); ok {
			m.kubeCtx = asserted
		}
		return m, cmd
	case shared.StatePods:
		model, cmd := m.pods.Update(msg)
		if asserted, ok := model.(pods.Model); ok {
			m.pods = asserted
		}
		return m, cmd
	case shared.StateMenu:
		m.menu.SetPod(m.curPod)
		model, cmd := m.menu.Update(msg)
		if asserted, ok := model.(menu.Model); ok {
			m.menu = asserted
		}
		return m, cmd
	}
	return m, nil
}
