package cgroup

import (
	"log/slog"
	"os"
	"strings"
	"sync"
)

type CGroup struct {
	Name           string
	CPUs           []int
	CPUShares      *int
	NumProcesses   int
	Memory         int
	Swap           int
	IOPressure     *Pressure
	CPUPressure    *Pressure
	MemoryPressure *Pressure
}

func ReadCGroupsWithSearch(wg *sync.WaitGroup, result chan CGroup, basePath string, search string, includePressure bool) {
	defer wg.Done()

	foundCGroups, err := getAllCGroups(basePath, search)
	if err != nil {
		slog.Error("ReadCGroupsWithSearch: failed to get all cgroups", "error", err)
	}

	for _, cGroup := range foundCGroups {
		wg.Add(1)
		go ReadCGroup(wg, result, cGroup, basePath+"/"+cGroup, includePressure)
	}
}

func ReadCGroup(wg *sync.WaitGroup, result chan CGroup, cGroup string, basePath string, includePressure bool) {
	defer wg.Done()
	var cGroupResult CGroup
	var err error

	cGroupResult.Name = cGroup
	slog.Info("ReadCGroup:", "cgroup", basePath)

	cGroupResult.CPUs, err = parseCPUSet(basePath + "/cpuset.cpus")
	if err != nil {
		slog.Error("ReadCGroup: Failed to read cgroup", "error", err)
		slog.Warn("ReadCGroup: Skipping.", "cgroup", cGroup)
		return
	}

	// Shares might not be set, so don't error out if it's not found
	cpuShares, err := parseSingleFile(basePath + "/cpu.shares")
	if err != nil {
		slog.Debug("ReadCGroup: No CPUShares found.", "error", err.Error())
		cGroupResult.CPUShares = nil
	} else {
		cGroupResult.CPUShares = &cpuShares
	}

	cGroupResult.NumProcesses, err = parseSingleFile(basePath + "/pids.current")
	if err != nil {
		slog.Error("ReadCGroup: Failed to read cgroup", "error", err)
		slog.Warn("ReadCGroup: Skipping.", "cgroup", cGroup)
		return
	}

	cGroupResult.Memory, err = parseSingleFile(basePath + "/memory.current")
	if err != nil {
		slog.Error("ReadCGroup: Failed to read cgroup", "error", err)
		slog.Warn("ReadCGroup: Skipping.", "cgroup", cGroup)
		return
	}

	cGroupResult.Swap, err = parseSingleFile(basePath + "/memory.swap.current")
	if err != nil {
		slog.Error("ReadCGroup: Failed to read cgroup", "error", err)
		slog.Warn("ReadCGroup: Skipping", "cgroup", cGroup)
		return
	}

	if includePressure {
		err = cGroupResult.parsePressure(basePath)
		if err != nil {
			slog.Error("ReadCGroup: Failed to read cgroup", "error", err)
			slog.Warn("ReadCGroup: Skipping.", "cgroup", cGroup)
			return
		}
	}

	slog.Info("ReadCGroup: Successfully read cgroup", "cgroup", basePath)
	result <- cGroupResult
}

func getAllCGroups(basePath string, search string) ([]string, error) {
	var CGroups []string

	files, err := os.ReadDir(basePath)
	if err != nil {
		slog.Error("getAllCGroups failed to collate directories", "error", err.Error())
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() && strings.Contains(file.Name(), search) {
			CGroups = append(CGroups, file.Name())
		}
	}

	return CGroups, nil
}
