package kubectx

import (
	"os/exec"

	"github.com/Ashu-tosh-Kr/ashucli/kube/shared"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	contexts list.Model
	cur      string
}

func NewKubeCtxModel() Model {
	return Model{
		contexts: list.New(nil, list.NewDefaultDelegate(), 0, 0),
	}
}

func (m Model) Init() tea.Cmd {
	contexts, cur := shared.GetKubeCtx()
	var curIdx int
	for i, item := range contexts {
		if item == cur {
			curIdx = i
		}
	}
	items := shared.MakeItems(contexts)

	return shared.SetKubeCtxCmd(items, cur, curIdx)
}

func (m Model) View() string {
	return m.contexts.View()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.contexts.SetSize(msg.Width, msg.Height)
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			func() {
				m.cur = m.contexts.SelectedItem().FilterValue()
				cmd := exec.Command("kubectl", "config", "use-context", m.cur)
				cmd.Run()

			}()
			return m, tea.Batch(shared.GetPodsCmd(m.cur), func() tea.Msg {
				return shared.SetState{
					State: shared.StateLoading,
				}
			})
		}
	case shared.SetKubeCtx:
		cmd := m.contexts.SetItems(msg.Context)
		m.contexts.Select(msg.CurIdx)
		m.cur = msg.Cur
		return m, cmd
	}
	var cmd tea.Cmd
	m.contexts, cmd = m.contexts.Update(msg)
	return m, cmd
}
