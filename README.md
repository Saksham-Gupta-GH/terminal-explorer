# Terminal Explorer

![Terminal Explorer Demo](image.png)

A modern, fast, and visually beautiful Terminal Process Explorer written in Go. Think of it as a modern alternative to `htop` built with Bubble Tea.

## Features

- **Live Data**: Fetches and updates system processes every 2 seconds.
- **Tree View**: Toggle a hierarchical process tree using parent-child relationships.
- **Process Details**: View full command-line arguments, start times, and thread counts.
- **Search & Sort**: Filter processes by name instantly, and sort by CPU or Memory.
- **Process Management**: Send kill signals to runaway processes safely with a confirmation dialog.

## Installation

You can install it directly using Go:

```bash
go install github.com/Saksham-Gupta-GH/terminal-explorer@latest
```

Then run it from anywhere:

```bash
terminal-explorer
```

## Shortcuts

- `q` or `Ctrl+C`: Quit
- `/`: Focus search bar (press `Enter` or `Esc` to unfocus)
- `m`: Toggle sort by Memory vs CPU
- `t`: Toggle Tree View
- `k`: Kill the selected process (opens confirmation)
- `Enter`: View detailed information about the selected process

## Built With
- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Lipgloss](https://github.com/charmbracelet/lipgloss)
- [gopsutil](https://github.com/shirou/gopsutil)

## License
MIT License
