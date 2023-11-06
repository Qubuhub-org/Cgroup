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

// Package parse is the logic for pulling values from the cgroup files directly
package parse

import (
	"bufio"
	"github.com/prometheus/client_golang/prometheus"
	"log/slog"
	"strconv"
	"strings"
	"sync"
)

// Single parses the first field of a given file and returns its result as a float64
// If the first field is "max", then it will return -1
func Single(wg *sync.WaitGroup, path string, labels []string, metric *prometheus.GaugeVec) {
	defer wg.Done()
	slog.Info("Parsing Single", "path", path)

	file, err := openFile(path)
	if err != nil {
		return
	}
	defer closeFile(file)

	scanner := bufio.NewScanner(file)
	scanner.Scan()

	if err := scanner.Err(); err != nil {
		slog.Error(err.Error())
		return
	}

	line := scanner.Text()
	fields := strings.Fields(line)

	if len(fields) == 0 {
		slog.Warn("no fields found", "path", path)
	}

	var value int
	if fields[0] == "max" {
		value = -1
	} else {
		value, err = strconv.Atoi(fields[0])
		if err != nil {
			slog.Error(err.Error())
		}
	}

	for _, label := range labels {
		setGaugeVec(metric, label, float64(value))
	}

	slog.Info("Finished parsing", "path", path)
}
