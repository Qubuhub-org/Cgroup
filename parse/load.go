package parse

import (
	"bufio"
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/shirou/gopsutil/cpu"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"
)

func Load(wg *sync.WaitGroup, cpuSet string, m []*prometheus.GaugeVec, label string) {
	defer wg.Done()

	line, err := loadFile(cpuSet)
	if err != nil {
		slog.Error(err.Error())
		return
	}

	// if line is empty, then there are no cores assigned to this cgroup
	var allCores bool
	var numbers []int
	if line == "" {
		allCores = true
	} else {
		allCores = false
		numbers, err = extractCPUs(line)
		if err != nil {
			slog.Error(err.Error())
			return
		}
	}

	// Capture load for each core
	interval := time.Second

	cpuStats1, err := cpu.Times(true)
	if err != nil {
		slog.Error(err.Error())
		return
	}

	// Wait for interval, for the delta
	time.Sleep(interval)

	cpuStats2, err := cpu.Times(true)
	if err != nil {
		slog.Error(err.Error())
		return
	}

	// Calculate the delta per core
	var averageUser, averageSystem, averageIdle, averageIOWait float64
	var coreCount int
	for i, cs1 := range cpuStats1 {
		if i < len(cpuStats2) && (arrayContains(numbers, i) || allCores) {
			cs2 := cpuStats2[i]
			deltaTime := cs2.Total() - cs1.Total()

			// If the delta is 0, then the CPU is not being used
			if deltaTime > 0 {
				averageUser += ((cs2.User - cs1.User) / deltaTime) * 100
				averageSystem += ((cs2.System - cs1.System) / deltaTime) * 100
				averageIdle += ((cs2.Idle - cs1.Idle) / deltaTime) * 100
				averageIOWait += ((cs2.Iowait - cs1.Iowait) / deltaTime) * 100
			}

			coreCount++
		}
	}

	averageUser /= float64(coreCount)
	averageSystem /= float64(coreCount)
	averageIdle /= float64(coreCount)
	averageIOWait /= float64(coreCount)

	setGaugeVec(m[0], label, averageUser)
	setGaugeVec(m[1], label, averageSystem)
	setGaugeVec(m[2], label, averageIdle)
	setGaugeVec(m[3], label, averageIOWait)
}

func loadFile(path string) (string, error) {
	// Parse File
	file, err := openFile(path)
	if err != nil {
		return "", err
	}
	defer closeFile(file)

	scanner := bufio.NewScanner(file)
	scanner.Scan()

	if err := scanner.Err(); err != nil {
		return "", err
	}

	line := scanner.Text()

	return line, nil
}

func extractCPUs(line string) ([]int, error) {
	// Extract Cores used by this cgroup
	var numbers []int
	ranges := strings.Split(line, ",")
	for _, r := range ranges {
		if !strings.Contains(r, "-") {
			n, err := strconv.Atoi(strings.Split(r, "-")[1])
			if err != nil {
				return nil, err
			}

			numbers = append(numbers, n)
		} else {
			bounds := strings.Split(r, "-")
			if len(bounds) != 2 {
				return nil, fmt.Errorf("invalid range: %s", r)
			}

			start, err := strconv.Atoi(bounds[0])
			if err != nil {
				return nil, err
			}

			end, err := strconv.Atoi(bounds[1])
			if err != nil {
				return nil, err
			}

			for i := start; i <= end; i++ {
				numbers = append(numbers, i)
			}
		}
	}

	return numbers, nil
}

func arrayContains(array []int, value int) bool {
	for _, v := range array {
		if v == value {
			return true
		}
	}

	return false
}
