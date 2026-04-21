package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lazi-fang/macstrap/internal/installer"
)

type MsgStepUpdate struct{ Index int }
type MsgDone struct{ Err error }

type Model struct {
	ins  *installer.Installer
	done bool
	err  error
	ch   chan int
}

func New(ins *installer.Installer) Model {
	return Model{ins: ins, ch: make(chan int, 20)}
}

func (m Model) Err() error { return m.err }

func (m Model) Init() tea.Cmd {
	m.ins.SetOnUpdate(func(i int) { m.ch <- i })
	return tea.Batch(m.cmdRun(), m.cmdWait())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.done {
			return m, tea.Quit
		}
		_ = msg
	case MsgStepUpdate:
		return m, m.cmdWait()
	case MsgDone:
		m.done = true
		m.err = msg.Err
		close(m.ch)
	}
	return m, nil
}

func (m Model) View() string {
	var sb strings.Builder
	sb.WriteString("\n  macstrap — macOS setup\n\n")

	for _, step := range m.ins.Steps {
		ic, label := iconLabel(step.Status)
		sb.WriteString(fmt.Sprintf("  %s  %-32s  %s\n", ic, step.Name, label))
		if step.Status == installer.StatusFailed && step.Err != nil {
			msg := step.Err.Error()
			if len(msg) > 72 {
				msg = msg[:72] + "..."
			}
			sb.WriteString(fmt.Sprintf("       %s\n", msg))
		}
	}

	sb.WriteString("\n")
	if m.done {
		if m.err != nil {
			sb.WriteString("  [!] Failed. Check errors above.\n")
		} else {
			sb.WriteString("  [✓] Done! Open a new Terminal to apply settings.\n")
		}
		sb.WriteString("\n  Press any key to exit\n")
	} else {
		sb.WriteString("  Installing...\n")
	}
	return sb.String()
}

func iconLabel(s installer.StepStatus) (string, string) {
	switch s {
	case installer.StatusPending:
		return "[ ]", ""
	case installer.StatusRunning:
		return "[>]", "installing..."
	case installer.StatusDone:
		return "[o]", "done"
	case installer.StatusSkipped:
		return "[-]", "skipped"
	case installer.StatusFailed:
		return "[!]", "failed"
	}
	return "[ ]", ""
}

func (m Model) cmdRun() tea.Cmd {
	return func() tea.Msg { return MsgDone{Err: m.ins.Run()} }
}

func (m Model) cmdWait() tea.Cmd {
	return func() tea.Msg {
		i, ok := <-m.ch
		if !ok {
			return nil
		}
		return MsgStepUpdate{Index: i}
	}
}
