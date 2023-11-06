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

package parse

import (
	"bufio"
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

func setGaugeVec(metric *prometheus.GaugeVec, label string, value float64) {
	if metric != nil {
		metric.With(prometheus.Labels{"cpu": label}).Set(value)
		slog.Debug("Setting value", "metric", metric, "value", value, "label", label)
	}
}

func CpuSet(path string) ([]string, error) {
	file, err := openFile(path)
	if err != nil {
		return nil, err
	}
	defer closeFile(file)

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	if err := scanner.Err(); err != nil {
		slog.Error(err.Error())
		return nil, err
	}

	line := scanner.Text()
	fields := strings.Fields(line)

	if len(fields) == 0 {
		return nil, fmt.Errorf("no fields found in %s", path)
	}

	var cpus []string
	ranges := strings.Split(fields[0], ",")
	for _, r := range ranges {
		if strings.Contains(r, "-") {
			bounds := strings.Split(r, "-")
			if len(bounds) != 2 {
				return nil, fmt.Errorf("invalid range: %s", r)
			}
			start, err := strconv.Atoi(bounds[0])
			if err != nil {
				return nil, fmt.Errorf("invalid range start: %s", bounds[0])
			}
			end, err := strconv.Atoi(bounds[1])
			if err != nil {
				return nil, fmt.Errorf("invalid range end: %s", bounds[1])
			}
			for i := start; i <= end; i++ {
				cpus = append(cpus, strconv.Itoa(i))
			}
		} else {
			if _, err := strconv.Atoi(r); err != nil {
				return nil, fmt.Errorf("invalid number: %s", r)
			}
			cpus = append(cpus, r)
		}
	}

	return cpus, nil
}

func openFile(path string) (*os.File, error) {
	file, err := os.Open(path)
	if err != nil {
		slog.Warn(err.Error())
		return nil, err
	}

	return file, nil
}

func closeFile(file *os.File) {
	if err := file.Close(); err != nil {
		slog.Error(err.Error())
	}
}
