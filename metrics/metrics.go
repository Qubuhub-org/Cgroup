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
	"cgroupv2_exporter/cgroup"
	"fmt"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/shirou/gopsutil/cpu"
	"strconv"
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
	loadUserSeconds               *prometheus.GaugeVec
	loadSystemSeconds             *prometheus.GaugeVec
	loadIdleSeconds               *prometheus.GaugeVec
	loadIOWaitSeconds             *prometheus.GaugeVec
	loadTotalSeconds              *prometheus.GaugeVec
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		cpuPressureAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cpu_pressure_average_10s",
				Help: "Average CPU pressure over 10s",
			},
			[]string{"cgroup"},
		),
		cpuPressureAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cpu_pressure_average_60s",
				Help: "Average CPU pressure over 60s",
			},
			[]string{"cgroup"},
		),
		cpuPressureAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cpu_pressure_average_300s",
				Help: "Average CPU pressure over 300s",
			},
			[]string{"cgroup"},
		),
		memoryPressureSomeAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_some_average_10s",
				Help: "Average memory pressure over 10s",
			},
			[]string{"cgroup"},
		),
		memoryPressureSomeAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_some_average_60s",
				Help: "Average memory pressure over 60s",
			},
			[]string{"cgroup"},
		),
		memoryPressureSomeAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_some_average_300s",
				Help: "Average memory pressure over 300s",
			},
			[]string{"cgroup"},
		),
		memoryPressureFullAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_full_average_10s",
				Help: "Average memory pressure over 10s",
			},
			[]string{"cgroup"},
		),
		memoryPressureFullAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_full_average_60s",
				Help: "Average memory pressure over 60s",
			},
			[]string{"cgroup"},
		),
		memoryPressureFullAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_pressure_full_average_300s",
				Help: "Average memory pressure over 300s",
			},
			[]string{"cgroup"},
		),
		ioPressureSomeAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_some_average_10s",
				Help: "Average IO pressure over 10s",
			},
			[]string{"cgroup"},
		),
		ioPressureSomeAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_some_average_60s",
				Help: "Average IO pressure over 60s",
			},
			[]string{"cgroup"},
		),
		ioPressureSomeAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_some_average_300s",
				Help: "Average IO pressure over 300s",
			},
			[]string{"cgroup"},
		),
		ioPressureFullAverage10s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_full_average_10s",
				Help: "Average IO pressure over 10s",
			},
			[]string{"cgroup"},
		),
		ioPressureFullAverage60s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_full_average_60s",
				Help: "Average IO pressure over 60s",
			},
			[]string{"cgroup"},
		),
		ioPressureFullAverage300s: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "io_pressure_full_average_300s",
				Help: "Average IO pressure over 300s",
			},
			[]string{"cgroup"},
		),
		memoryCurrent: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_current",
				Help: "Current memory usage in cgroup",
			},
			[]string{"cgroup"},
		),
		memorySwapCurrent: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "memory_swap_current",
				Help: "Current swap usage in cgroup",
			},
			[]string{"cgroup"},
		),
		cpuShares: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "cpu_shares",
				Help: "CPU shares allocated to cgroup (100000 = 1 CPU)",
			},
			[]string{"cgroup"},
		),
		processesRunning: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "processes_running",
				Help: "Number of processes running in cgroup",
			},
			[]string{"cgroup"},
		),
		loadUserSeconds: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "load_user_seconds",
				Help: "User CPU seconds used by cgroup",
			},
			[]string{"cgroup", "cpu"},
		),
		loadSystemSeconds: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "load_system_seconds",
				Help: "System CPU seconds used by cgroup",
			},
			[]string{"cgroup", "cpu"},
		),
		loadIdleSeconds: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "load_idle_seconds",
				Help: "Idle CPU seconds used by cgroup",
			},
			[]string{"cgroup", "cpu"},
		),
		loadIOWaitSeconds: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "load_iowait_seconds",
				Help: "IO Wait CPU seconds used by cgroup",
			},
			[]string{"cgroup", "cpu"},
		),
		loadTotalSeconds: prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "load_total_seconds",
				Help: "Total CPU seconds used by cgroup",
			},
			[]string{"cgroup", "cpu"},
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
	reg.MustRegister(m.cpuShares)
	reg.MustRegister(m.processesRunning)
	reg.MustRegister(m.loadUserSeconds)
	reg.MustRegister(m.loadSystemSeconds)
	reg.MustRegister(m.loadIdleSeconds)
	reg.MustRegister(m.loadIOWaitSeconds)
	reg.MustRegister(m.loadTotalSeconds)

	return m
}

func (m *Metrics) cpuSeconds(cGroups []cgroup.CGroup, slurm bool) error {
	cpuStats, err := cpu.Times(true)
	if err != nil {
		return fmt.Errorf("cpuSeconds: failed to get CPU stats- %w", err)
	}

	for i, cpuStat := range cpuStats {
		id, err := getCPUAssociatedID(i, cGroups, !slurm)
		if err != nil {
			return fmt.Errorf("cpuSeconds: failed to get CPU associated ID- %w", err)
		}

		m.loadIdleSeconds.With(prometheus.Labels{"cgroup": id, "cpu": strconv.Itoa(i)}).Set(cpuStat.Idle)
		m.loadIOWaitSeconds.With(prometheus.Labels{"cgroup": id, "cpu": strconv.Itoa(i)}).Set(cpuStat.Iowait)
		m.loadSystemSeconds.With(prometheus.Labels{"cgroup": id, "cpu": strconv.Itoa(i)}).Set(cpuStat.System)
		m.loadUserSeconds.With(prometheus.Labels{"cgroup": id, "cpu": strconv.Itoa(i)}).Set(cpuStat.User)
		m.loadTotalSeconds.With(prometheus.Labels{"cgroup": id, "cpu": strconv.Itoa(i)}).Set(cpuStat.Total())
	}

	return nil
}

func (m *Metrics) SetMetricsFromCGroups(cGroups []cgroup.CGroup, slurm bool) error {
	for _, cGroup := range cGroups {

		if cGroup.CPUPressure != nil {
			m.cpuPressureAverage10s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.CPUPressure.SomeAverages.Average10s)
			m.cpuPressureAverage60s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.CPUPressure.SomeAverages.Average60s)
			m.cpuPressureAverage300s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.CPUPressure.SomeAverages.Average300s)
		}

		if cGroup.MemoryPressure != nil {
			m.memoryPressureSomeAverage10s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.MemoryPressure.SomeAverages.Average10s)
			m.memoryPressureSomeAverage60s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.MemoryPressure.SomeAverages.Average60s)
			m.memoryPressureSomeAverage300s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.MemoryPressure.SomeAverages.Average300s)
			m.memoryPressureFullAverage10s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.MemoryPressure.FullAverages.Average10s)
			m.memoryPressureFullAverage60s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.MemoryPressure.FullAverages.Average60s)
			m.memoryPressureFullAverage300s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.MemoryPressure.FullAverages.Average300s)
		}

		if cGroup.IOPressure != nil {
			m.ioPressureSomeAverage10s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.IOPressure.SomeAverages.Average10s)
			m.ioPressureSomeAverage60s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.IOPressure.SomeAverages.Average60s)
			m.ioPressureSomeAverage300s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.IOPressure.SomeAverages.Average300s)
			m.ioPressureFullAverage10s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.IOPressure.FullAverages.Average10s)
			m.ioPressureFullAverage60s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.IOPressure.FullAverages.Average60s)
			m.ioPressureFullAverage300s.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(cGroup.IOPressure.FullAverages.Average300s)
		}

		m.memoryCurrent.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(float64(cGroup.Memory))
		m.memorySwapCurrent.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(float64(cGroup.Swap))

		if cGroup.CPUShares != nil {
			m.cpuShares.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(float64(*cGroup.CPUShares))
		}

		m.processesRunning.With(prometheus.Labels{"cgroup": cGroup.Name}).Set(float64(cGroup.NumProcesses))
	}

	return m.cpuSeconds(cGroups, slurm)
}
