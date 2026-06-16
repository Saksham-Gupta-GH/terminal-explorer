package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	baseStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240"))

	errorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)
	msgStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
)

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second*2, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

type model struct {
	table     table.Model
	textInput textinput.Model
	processes []ProcessInfo
	err       error
	msg       string
	width     int
	height    int
	sortByMem   bool
	searching   bool
	treeView    bool
	showDetails bool
	confirmKill bool
	targetPid   int32
	targetName  string
}

type TreeNode struct {
	Proc     ProcessInfo
	Children []*TreeNode
}

func flattenTree(nodes []*TreeNode, depth int, rows *[]table.Row, sortByMem bool) {
	sort.Slice(nodes, func(i, j int) bool {
		if sortByMem {
			return nodes[i].Proc.MemSize > nodes[j].Proc.MemSize
		}
		return nodes[i].Proc.CPU > nodes[j].Proc.CPU
	})

	for _, node := range nodes {
		proc := node.Proc
		prefix := strings.Repeat("  ", depth)
		if depth > 0 {
			prefix += "├─ "
		}
		name := prefix + proc.Name
		if len(name) > 42 {
			name = name[:39] + "..."
		}

		*rows = append(*rows, table.Row{
			fmt.Sprintf("%d", proc.PID),
			name,
			fmt.Sprintf("%.1f", proc.CPU),
			FormatBytes(proc.MemSize),
			proc.User,
		})

		flattenTree(node.Children, depth+1, rows, sortByMem)
	}
}

func initialModel() model {
	columns := []table.Column{
		{Title: "PID", Width: 8},
		{Title: "NAME", Width: 45},
		{Title: "CPU %", Width: 8},
		{Title: "MEM", Width: 10},
		{Title: "USER", Width: 15},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
		table.WithHeight(15),
	)

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	ti := textinput.New()
	ti.Placeholder = "Search processes..."
	ti.CharLimit = 50
	ti.Width = 30

	return model{
		table:     t,
		textInput: ti,
		sortByMem: false,
	}
}

func (m model) updateTable() model {
	var rows []table.Row
	searchStr := strings.ToLower(m.textInput.Value())

	if m.treeView && searchStr == "" {
		nodes := make(map[int32]*TreeNode)
		for i := range m.processes {
			nodes[m.processes[i].PID] = &TreeNode{Proc: m.processes[i]}
		}

		var roots []*TreeNode
		for _, p := range m.processes {
			node := nodes[p.PID]
			if parent, exists := nodes[p.PPID]; exists {
				parent.Children = append(parent.Children, node)
			} else {
				roots = append(roots, node)
			}
		}

		flattenTree(roots, 0, &rows, m.sortByMem)
	} else {
		for _, p := range m.processes {
			if searchStr != "" && !strings.Contains(strings.ToLower(p.Name), searchStr) {
				continue
			}
			name := p.Name
			if len(name) > 42 {
				name = name[:39] + "..."
			}
			rows = append(rows, table.Row{
				fmt.Sprintf("%d", p.PID),
				name,
				fmt.Sprintf("%.1f", p.CPU),
				FormatBytes(p.MemSize),
				p.User,
			})
		}
	}
	m.table.SetRows(rows)
	return m
}

func (m model) Init() tea.Cmd {
	return tea.Batch(tickCmd(), textinput.Blink)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.searching {
			switch msg.String() {
			case "enter", "esc":
				m.searching = false
				m.textInput.Blur()
			default:
				m.textInput, cmd = m.textInput.Update(msg)
				cmds = append(cmds, cmd)
				m = m.updateTable()
			}
			return m, tea.Batch(cmds...)
		}

		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "/":
			m.searching = true
			m.textInput.Focus()
			return m, textinput.Blink
		case "m":
			m.sortByMem = !m.sortByMem
			m = m.sortProcesses()
			m = m.updateTable()
		case "t":
			m.treeView = !m.treeView
			m = m.updateTable()
		case "enter":
			if m.confirmKill {
				return m, nil
			}
			m.showDetails = !m.showDetails
		case "k":
			if row := m.table.SelectedRow(); row != nil && !m.showDetails {
				var pid int32
				fmt.Sscanf(row[0], "%d", &pid)
				m.targetPid = pid
				m.targetName = row[1]
				m.confirmKill = true
			}
		case "y":
			if m.confirmKill {
				err := KillProcess(m.targetPid)
				if err != nil {
					m.err = fmt.Errorf("Failed to kill PID %d: %v", m.targetPid, err)
					m.msg = ""
				} else {
					m.err = nil
					m.msg = fmt.Sprintf("Sent kill signal to PID %d", m.targetPid)
				}
				m.confirmKill = false
			}
		case "n", "esc":
			if m.confirmKill {
				m.confirmKill = false
			} else if m.showDetails {
				m.showDetails = false
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.table.SetHeight(msg.Height - 8)

	case tickMsg:
		procs, err := GetProcesses()
		if err != nil {
			m.err = err
		} else {
			m.processes = procs
			m = m.sortProcesses()
			m = m.updateTable()
		}
		cmds = append(cmds, tickCmd())
	}

	m.table, cmd = m.table.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m model) sortProcesses() model {
	if m.sortByMem {
		sort.Slice(m.processes, func(i, j int) bool {
			return m.processes[i].MemSize > m.processes[j].MemSize
		})
	} else {
		sort.Slice(m.processes, func(i, j int) bool {
			return m.processes[i].CPU > m.processes[j].CPU
		})
	}
	return m
}

func (m model) View() string {
	var b strings.Builder

	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63")).Render(" Linux Process Explorer (Go)"))
	b.WriteString("\n\n")

	if m.searching {
		b.WriteString(m.textInput.View() + "\n\n")
	} else {
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(" Press '/' to search") + "\n\n")
	}

	if m.confirmKill {
		dialogBox := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("196")).
			Padding(1, 3).
			Align(lipgloss.Center).
			Render(fmt.Sprintf("Are you sure you want to kill %s (PID: %d)?\n\n[y] Yes   [n] No", strings.TrimSpace(strings.ReplaceAll(m.targetName, "├─ ", "")), m.targetPid))
		
		b.WriteString(dialogBox + "\n\n")
	} else if m.showDetails {
		if row := m.table.SelectedRow(); row != nil {
			var pid int32
			fmt.Sscanf(row[0], "%d", &pid)
			var proc ProcessInfo
			for _, p := range m.processes {
				if p.PID == pid {
					proc = p
					break
				}
			}
			
			startTime := time.UnixMilli(proc.StartTime).Format(time.RFC1123)
			if proc.StartTime == 0 {
				startTime = "Unknown"
			}

			details := fmt.Sprintf("PID: %d\nName: %s\nUser: %s\nThreads: %d\nStarted: %s\n\nCommand:\n%s", 
				proc.PID, proc.Name, proc.User, proc.NumThreads, startTime, proc.Cmdline)

			detailBox := lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(lipgloss.Color("63")).
				Padding(1, 2).
				Width(m.width - 4).
				Render(details)
			
			b.WriteString(detailBox + "\n")
		}
	} else {
		b.WriteString(baseStyle.Render(m.table.View()) + "\n")
	}

	if m.err != nil {
		b.WriteString(errorStyle.Render(m.err.Error()) + "\n")
	} else if m.msg != "" {
		b.WriteString(msgStyle.Render(m.msg) + "\n")
	} else {
		b.WriteString("\n")
	}

	footer := " q: quit • /: search • m: sort by mem • t: tree view • k: kill • enter: details"
	if m.showDetails {
		footer = " esc/enter: close details"
	} else if m.confirmKill {
		footer = ""
	}
	b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("241")).Render(footer))

	return b.String()
}

func main() {
	m := initialModel()
	procs, _ := GetProcesses()
	m.processes = procs
	m = m.sortProcesses()
	m = m.updateTable()

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error starting app: %v\n", err)
		os.Exit(1)
	}
}
