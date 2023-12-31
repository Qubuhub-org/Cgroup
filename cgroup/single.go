// Copyright (C) 2023  Thomas Jefferson National Laboratory
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package cgroup

import (
	"bufio"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"strconv"
	"strings"
)

func parseSingleFile(path string) (int, error) {
	file, err := openFile(path)
	if err != nil {
		return 0, fmt.Errorf("ParseSingleFile: failed to open file- %w", err)
	}
	defer closeFile(file)

	scanner := bufio.NewScanner(file)
	scanner.Scan()

	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("ParseSingleFile: failed to scan file- %w", err)
	}

	line := scanner.Text()
	fields := strings.Fields(line)

	if len(fields) == 0 {
		return 0, errors.New("ParseSingleFile: no fields found")
	}

	if fields[0] == "max" {
		return -1, nil
	}

	value, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, fmt.Errorf("ParseSingleFile: failed to parse value- %w", err)
	}
	return value, nil
}

func parseCPUSet(path string) ([]int, error) {
	var results []int
	file, err := openFile(path)
	if err == nil {
		defer closeFile(file)
		slog.Warn("ParseCPUSet: failed to open file", "errer", err)

		scanner := bufio.NewScanner(file)
		scanner.Scan()
		line := scanner.Text()

		results, err = extractCPUs(line)
		if err != nil {
			return nil, fmt.Errorf("ParseCPUSet: failed to parse file- %w", err)
		}
	}

	// If no CPUs are found, assume all CPUs are used
	if len(results) == 0 {
		slog.Info("ParseCPUSet: no CPUs found")
		var empty []int
		for i := 0; i < runtime.NumCPU(); i++ {
			empty = append(empty, i)
		}
		return empty, nil
	}

	return results, nil
}

func extractCPUs(line string) ([]int, error) {
	// Extract Cores used by this cgroup
	var numbers []int
	ranges := strings.Split(line, ",")
	for _, r := range ranges {
		if !strings.Contains(r, "-") {
			n, err := strconv.Atoi(r)
			if err != nil {
				return nil, fmt.Errorf("extractCPUs: failed to parse value- %w", err)
			}

			numbers = append(numbers, n)
		} else {
			bounds := strings.Split(r, "-")
			if len(bounds) != 2 {
				return nil, fmt.Errorf("extractCPUs: invalid range: %s", r)
			}

			start, err := strconv.Atoi(bounds[0])
			if err != nil {
				return nil, fmt.Errorf("extractCPUs: failed to parse value- %w", err)
			}

			end, err := strconv.Atoi(bounds[1])
			if err != nil {
				return nil, fmt.Errorf("extractCPUs: failed to parse value- %w", err)
			}

			for i := start; i <= end; i++ {
				numbers = append(numbers, i)
			}
		}
	}

	return numbers, nil
}
