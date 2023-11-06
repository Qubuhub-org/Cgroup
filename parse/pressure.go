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
	"github.com/prometheus/client_golang/prometheus"
	"log/slog"
	"strconv"
	"strings"
	"sync"
)

type pressure struct {
	someAverages averages
	fullAverages averages
}

type averages struct {
	average10s  float64
	average60s  float64
	average300s float64
}

// Pressure capturing from a given metric file
// Takes an absolute path to the pressure file, the current scope as a label, and the array of associated Gauges
func Pressure(wg *sync.WaitGroup, path string, cpus []string, metric []*prometheus.GaugeVec) {
	defer wg.Done()
	slog.Info("Parsing Pressure", "path", path)

	pressure, err := readPressureFile(path)
	if err != nil {
		slog.Warn(err.Error())
		return
	}

	for _, cpu := range cpus {
		setGaugeVec(metric[0], cpu, pressure.someAverages.average10s)
		setGaugeVec(metric[1], cpu, pressure.someAverages.average60s)
		setGaugeVec(metric[2], cpu, pressure.someAverages.average300s)
		if len(metric) == 6 {
			setGaugeVec(metric[3], cpu, pressure.fullAverages.average10s)
			setGaugeVec(metric[4], cpu, pressure.fullAverages.average60s)
			setGaugeVec(metric[5], cpu, pressure.fullAverages.average300s)
		}
	}

	slog.Info("Finished parsing Pressure", "path", path)
}

func readPressureFile(path string) (*pressure, error) {
	file, err := openFile(path)
	if err != nil {
		return nil, err
	}
	defer closeFile(file)

	pressure := &pressure{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		averages := &averages{}

		for _, part := range parts[1:] {
			pair := strings.Split(part, "=")
			average, err := strconv.ParseFloat(pair[1], 64)

			if err != nil {
				slog.Error(err.Error())
				return nil, err
			}

			switch pair[0] {
			case "avg10":
				averages.average10s = average
			case "avg60":
				averages.average60s = average
			case "avg300":
				averages.average300s = average
			}
		}

		switch parts[0] {
		case "some":
			pressure.someAverages = *averages
		case "full":
			pressure.fullAverages = *averages
		}

	}

	return pressure, nil
}
