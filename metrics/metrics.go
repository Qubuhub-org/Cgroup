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

package metrics

import (
	"cgroupv2_exporter/parse"
	"github.com/prometheus/client_golang/prometheus"
	"strconv"
	"strings"
	"sync"
)

// Metrics These are all the metrics that we attempt to capture
// on a per-group basis
type Metrics struct {
	cpuPressureAverage10s         *prometheus.GaugeVec
	cpuPressureAverage60s         *prometheus.GaugeVec
	cpuPressureAverage300s        *prometheus.GaugeVec
	memoryPressureSomeAverage10s  *prometheus.GaugeVec
	memoryPressureSomeAverage60s  *prometheus.GaugeVec
	memoryPressureSomeAverage300s *prometheus.GaugeVec
	memoryPressureFullAverage10s  *prometheus.GaugeVec
	memoryPressureFullAverage60s  *prometheus.GaugeVec
	memoryPressureFullAverage300s *prometheus.GaugeVec
	ioPressureSomeAverage10s      *prometheus.GaugeVec
	ioPressureSomeAverage60s      *prometheus.GaugeVec
	ioPressureSomeAverage300s     *prometheus.GaugeVec
	ioPressureFullAverage10s      *prometheus.GaugeVec
	ioPressureFullAverage60s      *prometheus.GaugeVec
	ioPressureFullAverage300s     *prometheus.GaugeVec
	memoryCurrent                 *prometheus.GaugeVec
	memorySwapCurrent             *prometheus.GaugeVec
	cpuShares                     *prometheus.GaugeVec
	processesRunning              *prometheus.GaugeVec
	jobId                         *prometheus.GaugeVec
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		cpuPressureAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cpu_pressure_average_10s",
				Help: "Average CPU pressure over 10s",
			},
			[]string{"cpu"},
		),
		cpuPressureAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cpu_pressure_average_60s",
				Help: "Average CPU pressure over 60s",
			},
			[]string{"cpu"},
		),
		cpuPressureAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cpu_pressure_average_300s",
				Help: "Average CPU pressure over 300s",
			},
			[]string{"cpu"},
		),
		memoryPressureSomeAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_some_average_10s",
				Help: "Average memory pressure over 10s",
			},
			[]string{"cpu"},
		),
		memoryPressureSomeAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_some_average_60s",
				Help: "Average memory pressure over 60s",
			},
			[]string{"cpu"},
		),
		memoryPressureSomeAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_some_average_300s",
				Help: "Average memory pressure over 300s",
			},
			[]string{"cpu"},
		),
		memoryPressureFullAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_full_average_10s",
				Help: "Average memory pressure over 10s",
			},
			[]string{"cpu"},
		),
		memoryPressureFullAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_full_average_60s",
				Help: "Average memory pressure over 60s",
			},
			[]string{"cpu"},
		),
		memoryPressureFullAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_full_average_300s",
				Help: "Average memory pressure over 300s",
			},
			[]string{"cpu"},
		),
		ioPressureSomeAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_some_average_10s",
				Help: "Average IO pressure over 10s",
			},
			[]string{"cpu"},
		),
		ioPressureSomeAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_some_average_60s",
				Help: "Average IO pressure over 60s",
			},
			[]string{"cpu"},
		),
		ioPressureSomeAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_some_average_300s",
				Help: "Average IO pressure over 300s",
			},
			[]string{"cpu"},
		),
		ioPressureFullAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_full_average_10s",
				Help: "Average IO pressure over 10s",
			},
			[]string{"cpu"},
		),
		ioPressureFullAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_full_average_60s",
				Help: "Average IO pressure over 60s",
			},
			[]string{"cpu"},
		),
		ioPressureFullAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_full_average_300s",
				Help: "Average IO pressure over 300s",
			},
			[]string{"cpu"},
		),
		memoryCurrent: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_current",
				Help: "Current memory usage in cgroup",
			},
			[]string{"cpu"},
		),
		memorySwapCurrent: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_swap_current",
				Help: "Current swap usage in cgroup",
			},
			[]string{"cpu"},
		),
		processesRunning: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "processes_running",
				Help: "Number of processes running in cgroup",
			},
			[]string{"cpu"},
		),
		jobId: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "job_id",
				Help: "Job ID associated with cgroup",
			},
			[]string{"cpu"},
		),
	}

	reg.MustRegister(m.cpuPressureAverage10s)
	reg.MustRegister(m.cpuPressureAverage60s)
	reg.MustRegister(m.cpuPressureAverage300s)
	reg.MustRegister(m.memoryPressureSomeAverage10s)
	reg.MustRegister(m.memoryPressureSomeAverage60s)
	reg.MustRegister(m.memoryPressureSomeAverage300s)
	reg.MustRegister(m.memoryPressureFullAverage10s)
	reg.MustRegister(m.memoryPressureFullAverage60s)
	reg.MustRegister(m.memoryPressureFullAverage300s)
	reg.MustRegister(m.ioPressureSomeAverage10s)
	reg.MustRegister(m.ioPressureSomeAverage60s)
	reg.MustRegister(m.ioPressureSomeAverage300s)
	reg.MustRegister(m.ioPressureFullAverage10s)
	reg.MustRegister(m.ioPressureFullAverage60s)
	reg.MustRegister(m.ioPressureFullAverage300s)
	reg.MustRegister(m.memoryCurrent)
	reg.MustRegister(m.memorySwapCurrent)
	reg.MustRegister(m.processesRunning)
	reg.MustRegister(m.jobId)

	return m
}

// Parse a given cgroup with a provided label. The path is expected to be absolute.
func (m *Metrics) Parse(wg *sync.WaitGroup, errCh chan<- error, basePath string, slurm bool) {
	defer wg.Done()

	var cpus []string
	var err error
	var parseWg sync.WaitGroup

	if slurm {
		cpus, err = parse.CpuSet(basePath + "/cpuset.cpus")
		if err != nil {
			errCh <- err
			return
		}

		// Get the job ID from basePath (ends with job_<id>)
		pathSplits := strings.Split(basePath, "_")
		jobId, err := strconv.Atoi(pathSplits[len(pathSplits)-1])
		if err != nil {
			errCh <- err
			return
		}

		for _, cpu := range cpus {
			m.jobId.With(prometheus.Labels{"cpu": cpu}).Set(float64(jobId))
		}

	} else {
		cpus = append(cpus, "-1")
	}

	// I'm _mostly_ certain I will have no idea what I'm doing here in a few months
	pressureFiles := map[string][]*prometheus.GaugeVec{
		"/cpu.pressure": {
			m.cpuPressureAverage10s, m.cpuPressureAverage60s, m.cpuPressureAverage300s,
		},
		"/io.pressure": {
			m.ioPressureSomeAverage10s, m.ioPressureSomeAverage60s, m.ioPressureSomeAverage300s,
			m.ioPressureFullAverage10s, m.ioPressureFullAverage60s, m.ioPressureFullAverage300s,
		},
		"/memory.pressure": {
			m.memoryPressureSomeAverage10s, m.memoryPressureSomeAverage60s, m.memoryPressureSomeAverage300s,
			m.memoryPressureFullAverage10s, m.memoryPressureFullAverage60s, m.memoryPressureFullAverage300s,
		},
	}

	for file, metric := range pressureFiles {
		parseWg.Add(1)
		go parse.Pressure(&parseWg, basePath+file, cpus, metric)

	}

	singleFiles := map[string]*prometheus.GaugeVec{
		"/memory.current":      m.memoryCurrent,
		"/memory.swap.current": m.memorySwapCurrent,
		"/pids.current":        m.processesRunning,
	}

	for file, metric := range singleFiles {
		parseWg.Add(1)
		go parse.Single(&parseWg, basePath+file, cpus, metric)
	}

	parseWg.Wait()
}
