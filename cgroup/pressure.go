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
	"fmt"
	"strconv"
	"strings"
)

type Pressure struct {
	SomeAverages Averages
	FullAverages Averages
}

type Averages struct {
	Average10s  float64
	Average60s  float64
	Average300s float64
}

func (cGroup *CGroup) parsePressure(path string) error {

	cpu, err := readPressureFile(path + "/cpu.pressure")
	if err != nil {
		return fmt.Errorf("ParsePressure: failed to read CPU- %w", err)
	}

	memory, err := readPressureFile(path + "/memory.pressure")
	if err != nil {
		return fmt.Errorf("ParsePressure: failed to read memory- %w", err)
	}

	io, err := readPressureFile(path + "/io.pressure")
	if err != nil {
		return fmt.Errorf("ParsePressure: failed to read IO- %w", err)
	}

	cGroup.CPUPressure = &cpu
	cGroup.MemoryPressure = &memory
	cGroup.IOPressure = &io

	return nil
}

func readPressureFile(path string) (Pressure, error) {
	file, err := openFile(path)
	if err != nil {
		return Pressure{}, fmt.Errorf("readPressureFile: failed to open file- %w", err)
	}
	defer closeFile(file)

	pressure := Pressure{}
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		averages := Averages{}

		if len(parts) == 0 {
			return Pressure{}, fmt.Errorf("readPressureFile: no fields found in %s, is PSI enabled?", path)
		}

		for _, part := range parts[1:] {
			pair := strings.Split(part, "=")
			average, err := strconv.ParseFloat(pair[1], 64)

			if err != nil {
				return Pressure{}, fmt.Errorf("readPressureFile: failed to parse float- %w", err)
			}

			switch pair[0] {
			case "avg10":
				averages.Average10s = average
			case "avg60":
				averages.Average60s = average
			case "avg300":
				averages.Average300s = average
			}
		}

		switch parts[0] {
		case "some":
			pressure.SomeAverages = averages
		case "full":
			pressure.FullAverages = averages
		}

	}

	return pressure, nil
}
