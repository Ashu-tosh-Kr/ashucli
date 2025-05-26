package menu

import (
	"fmt"

	"github.com/Ashu-tosh-Kr/ashucli/kube/shared"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// var (
// 	focusStyle  = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color("62")).Padding(1)
// 	normalStyle = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(1)
// )

type item struct {
	title string
	cmd   string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.cmd }
func (i item) FilterValue() string { return i.title }

type State int

const (
	LOG_FILTER State = iota
	LOG_AMOUNT
	LOG_FORMATTING
	LOG_DEST
)

type Model struct {
	list          list.Model
	state         State
	logFilter     string
	logAmount     string
	logFormatting string
	curPod        string
}

func NewModel() Model {
	items := []list.Item{
		// // Formatted options (if jq available)
		// item{"All logs", `kubectl logs %s -n %s -f | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},
		// item{"SQL logs", `kubectl logs %s -n %s -f | grep 'Execut\\(ed\\|ing\\) (default):' | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},
		// item{"App logs", `kubectl logs %s -n %s -f | grep -v 'Execut\\(ed\\|ing\\) (default):' | grep -v 'took.*ms' | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},
		// item{"API logs", `kubectl logs %s -n %s -f | grep 'took.*ms' | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},
		// item{"Error logs", `kubectl logs %s -n %s -f | grep '\\"level\\":\\"error\\"' | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},

		// // Basic log viewing options
		// item{"Last 100 lines", `kubectl logs %s -n %s --tail=100 | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},
		// item{"Logs from past hour", `kubectl logs %s -n %s --since=1h | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},

		// // Time-based filtered logs
		// item{"SQL logs (past hour)", `kubectl logs %s -n %s --since=1h | grep 'Execut\\(ed\\|ing\\) (default):' | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},
		// item{"API logs (past hour)", `kubectl logs %s -n %s --since=1h | grep 'took.*ms' | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},
		// item{"Errors (past hour)", `kubectl logs %s -n %s --since=1h | grep '\\"level\\":\\"error\\"' | jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},

		// // Filtered by log type
		// item{"SQL logs (Unformatted)", "kubectl logs %s -n %s -f | grep 'Execut\\(ed\\|ing\\) (default):'"},
		// item{"App logs (Unformatted)", "kubectl logs %s -n %s -f | grep -v 'Execut\\(ed\\|ing\\) (default):' | grep -v 'took.*ms'"},
		item{"All logs", ``},
		item{"SQL logs", ` | grep 'Execut\\(ed\\|ing\\) (default):'`},
		item{"App logs", ` | grep -v 'Execut\\(ed\\|ing\\) (default):' | grep -v 'took.*ms'`},
		item{"API logs", ` | grep 'took.*ms'`},
		item{"Error logs", ` | grep '\\"level\\":\\"error\\"'`},
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Select Log Filter"

	return Model{list: l}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			switch m.state {
			case LOG_FILTER:
				selected := m.list.SelectedItem().(item)
				m.logFilter = selected.cmd
				m.state += 1
				m.list.SetItems([]list.Item{
					item{"Tail -f", `kubectl logs %s -n %s`},
					item{"Last 100", `kubectl logs %s -n %s --tail=100`},
					item{"Last 1000", `kubectl logs %s -n %s --tail=1000`},
					item{"Past 1hr", `kubectl logs %s -n %s --since=1h`},
					item{"Past 24hr", `kubectl logs %s -n %s --since=24h`},
				})
				m.list.Select(0)
				return m, nil
			case LOG_AMOUNT:
				selected := m.list.SelectedItem().(item)
				m.logAmount = selected.cmd
				m.state += 1
				m.list.SetItems([]list.Item{
					item{"Formatted", `| jq -r 'if type == "object" and has("log") and has("meta") then "\\u001b[36m" + (.meta.timestamp) + "\\u001b[0m: \\u001b[32m" + .log.dynamic_data + "\\u001b[0m\\n{\\n f1: " + .log.custom.f1 + "\\n level: " + .log.level + "\\n}" else . end'`},
					item{"Unformatted", ``},
				})
				m.list.Select(0)
				return m, nil
			case LOG_FORMATTING:
				selected := m.list.SelectedItem().(item)
				m.logFormatting = selected.cmd
				m.state += 1
				m.list.SetItems([]list.Item{
					item{"On Terminal", ``},
					item{"To file", `>> ./logFile.log`},
				})
				m.list.Select(0)
				return m, nil
			case LOG_DEST:
				selected := m.list.SelectedItem().(item)
				go func() {
					err := shared.SpawnTerminalWithLogs(m.curPod, "quality-dashboard", m.logAmount+m.logFilter+m.logFormatting+selected.cmd)
					if err != nil {
						fmt.Printf("Error: %v\n", err)
					}
				}()
				return m, nil

			}
		case tea.KeyBackspace:
			m.state = LOG_FILTER
			m.list.SetItems([]list.Item{
				item{"All logs", ``},
				item{"SQL logs", ` | grep 'Execut\\(ed\\|ing\\) (default):'`},
				item{"App logs", ` | grep -v 'Execut\\(ed\\|ing\\) (default):' | grep -v 'took.*ms'`},
				item{"API logs", ` | grep 'took.*ms'`},
				item{"Error logs", ` | grep '\\"level\\":\\"error\\"'`},
			})
			return m, func() tea.Msg {
				return shared.SetState{
					State: shared.StatePods,
				}
			}

		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m Model) View() string {
	return m.list.View()
}

func (m *Model) SetPod(pod string) {
	m.curPod = pod
}
