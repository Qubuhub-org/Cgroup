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
	"github.com/prometheus/client_golang/prometheus"
	"log/slog"
	"os"
)

func setGaugeVec(metric *prometheus.GaugeVec, label string, value float64) {
	if metric != nil {
		metric.With(prometheus.Labels{"cgroup": label}).Set(value)
	}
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
