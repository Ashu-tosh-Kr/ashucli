package kube

import (
	"fmt"
	"os"

	"github.com/Ashu-tosh-Kr/ashucli/kube/root"
	tea "github.com/charmbracelet/bubbletea"
)

func Run() {
	p := tea.NewProgram(root.NewModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
