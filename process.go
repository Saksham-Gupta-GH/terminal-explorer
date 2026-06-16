package main

import (
	"fmt"
	"sort"

	"github.com/shirou/gopsutil/v3/process"
)

type ProcessInfo struct {
	PID        int32
	PPID       int32
	Name       string
	CPU        float64
	Memory     float32
	MemSize    uint64
	User       string
	Cmdline    string
	StartTime  int64
	NumThreads int32
}

func GetProcesses() ([]ProcessInfo, error) {
	procs, err := process.Processes()
	if err != nil {
		return nil, err
	}

	var results []ProcessInfo
	for _, p := range procs {
		name, err := p.Name()
		if err != nil {
			name = "unknown"
		}

		cpu, _ := p.CPUPercent()
		mem, _ := p.MemoryPercent()
		memInfo, _ := p.MemoryInfo()
		var memSize uint64
		if memInfo != nil {
			memSize = memInfo.RSS
		}

		ppid, _ := p.Ppid()
		user, _ := p.Username()
		cmdline, _ := p.Cmdline()
		createTime, _ := p.CreateTime()
		numThreads, _ := p.NumThreads()

		results = append(results, ProcessInfo{
			PID:        p.Pid,
			PPID:       ppid,
			Name:       name,
			CPU:        cpu,
			Memory:     mem,
			MemSize:    memSize,
			User:       user,
			Cmdline:    cmdline,
			StartTime:  createTime,
			NumThreads: numThreads,
		})
	}

	// Default sort by CPU %
	sort.Slice(results, func(i, j int) bool {
		return results[i].CPU > results[j].CPU
	})

	return results, nil
}

func KillProcess(pid int32) error {
	p, err := process.NewProcess(pid)
	if err != nil {
		return err
	}
	return p.Kill()
}

func FormatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
