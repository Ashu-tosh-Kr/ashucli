package pods

import (
	"github.com/Ashu-tosh-Kr/ashucli/kube/shared"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	pods list.Model
	cur  string
}

func NewPodsModel() Model {
	return Model{
		pods: list.New(nil, list.NewDefaultDelegate(), 0, 0),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) View() string {
	return m.pods.View()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.pods.SetSize(msg.Width, msg.Height)
	case shared.Podslist:
		cmd := m.pods.SetItems(msg.Pods)
		return m, cmd
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyBackspace:
			return m, func() tea.Msg {
				return shared.SetState{
					State: shared.StateKubeCtx,
				}
			}
		case tea.KeyEnter:
			// go func() {
			// 	err := shared.SpawnTerminalWithLogs(m.cur, "quality-dashboard")
			// 	if err != nil {
			// 		// Handle error - maybe show a message in your TUI
			// 		fmt.Printf("Error opening logs: %v\n", err)
			// 	}
			// }()
			// Optional: show confirmation message
			return m, tea.Batch(func() tea.Msg {
				return shared.SetState{
					State: shared.StateMenu,
				}
			}, func() tea.Msg {
				return shared.SetCurPodInRoot{
					Val: m.pods.SelectedItem().FilterValue(),
				}
			})
		}
		m.cur = m.pods.SelectedItem().FilterValue()
	}
	var cmd tea.Cmd
	m.pods, cmd = m.pods.Update(msg)
	return m, cmd
}
