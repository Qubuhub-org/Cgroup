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

/*
This application exports system variables stored in the cgroup.
It supports system slices as well as users slices, but was ultimately designed
with slurm in mind. This will record, on a per-group basis, the pressure statistics
(if available), memory and swap used, and finally the number of processes running.

For the most part, the values that cgroups report will make sense, however the
statistics are not captured at **exactly** the same time, so it is possible for
child groups to _appear_ to have more pids or more memory allocated than their parent.
This is not really solvable, but the discrepancy should be minimized.

Usage:

	cgroupv2_exporter [flags]

The flags are:

	--log-level, -l [value]
		Select the logging level for the application. Defaults to "warn",
		available options are "debug", "info", "warn", and "error"

	--port, -p [value]
		Select which port to export the web server to, defaults to "9306"

	--slurm_jobs, -s
		Scans the slurmstepd scope for running slurm jobs to capture the
		statistics on a per-job basis

	--user_slices, -u
		Scans the user slices for user sessions and exports them to monitor
		a user's resource utilization on a per-system basis. This exported
		label will use the User's UID, not actual username. This is to
		allow faster computation, while avoiding UID conflicts.

	--enable_pressure, -e
		Enables the collection of pressure statistics. This is disabled by
		default because it requires kernel 5.11 or higher and is not
		enabled by default in the kernel.

	--timeout, -t [value]
		Select the timeout for the server to shutdown. Defaults to 5 seconds.
		Values of 0 can cause empty replies.

The metrics that are exported via HTTP are in Prometheus's format so that
it can scrape the systems. Each gauge that is exported has an associated
label that represents where the gauge was scraped from. Those labels can
then be paired with additional information from other datasets to allow
for greater analytics on our user base.
*/
package main

import (
	"cgroupv2_exporter/cgroup"
	"cgroupv2_exporter/metrics"
	"fmt"
	"github.com/coreos/go-systemd/v22/activation"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/urfave/cli/v2"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	app := &cli.App{
		Name:    "cgroupv2_exporter",
		Usage:   "Prometheus metrics for cgroup v2",
		Version: "0.2.0",
		Before:  setupLogging,
		Action:  run,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "log-level",
				Aliases: []string{"l"},
				Usage:   "Log level (debug, info, warn, error)",
				Value:   "warn",
			},
			&cli.IntFlag{
				Name:    "port",
				Aliases: []string{"p"},
				Usage:   "Port to listen on for web interface and telemetry if no socket is provided.",
				Value:   9306,
			},
			&cli.BoolFlag{
				Name:    "slurm_jobs",
				Aliases: []string{"s"},
				Usage:   "Collect slurm job information",
			},
			&cli.BoolFlag{
				Name:    "user_slices",
				Aliases: []string{"u"},
				Usage:   "Collect user slice information",
			},
			&cli.BoolFlag{
				Name:    "enable_pressure",
				Aliases: []string{"e"},
				Usage:   "Collect pressure information",
			},
			&cli.IntFlag{
				Name:    "timeout",
				Aliases: []string{"t"},
				Usage:   "Timeout for shutdown in seconds",
				Value:   5,
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		slog.Error("Fatal! Execution failed!", "error", err)
	}
}

func setupLogging(c *cli.Context) error {
	var slogLevel slog.Level

	switch c.String("log-level") {
	case "debug":
		slogLevel = slog.LevelDebug
	case "info":
		slogLevel = slog.LevelInfo
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelWarn
	}

	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slogLevel})
	logger := slog.New(handler)
	slog.SetDefault(logger)

	return nil
}

type runtimeSettings struct {
	userSlices     bool
	slurmJobs      bool
	enablePressure bool
	serverAddress  string
	timeout        time.Duration
	cGroupRoot     string
}

func initRuntimeSettings(c *cli.Context) runtimeSettings {
	if c.Int("timeout") == 0 {
		slog.Warn("Timeout of 0 can cause empty replies!")
	}

	settings := runtimeSettings{
		userSlices:     c.Bool("user_slices"),
		slurmJobs:      c.Bool("slurm_jobs"),
		enablePressure: c.Bool("enable_pressure"),
		serverAddress:  fmt.Sprintf("0.0.0.0:%d", c.Int("port")),
		timeout:        time.Duration(c.Int("timeout")) * time.Second,
		cGroupRoot:     "/sys/fs/cgroup",
	}

	slog.Debug("initRuntimeSettings: settings", "settings", settings)
	return settings
}

func run(c *cli.Context) error {
	slog.Info("Starting cgroupv2_exporter", "version", c.App.Version)
	settings := initRuntimeSettings(c)

	listener, err := getListener(settings)
	if err != nil {
		return err
	}

	server := &http.Server{}
	wg := new(sync.WaitGroup)
	shutdownTimer := time.NewTimer(settings.timeout)

	http.Handle("/", mainHandler(wg, shutdownTimer, settings))
	http.Handle("/metrics", metricHandler(wg, shutdownTimer, settings))

	go func() {
		err = server.Serve(listener)
		if err != nil {
			panic(fmt.Errorf("server failed: %v", err))
		}
	}()

	<-shutdownTimer.C
	wg.Wait()

	return nil
}

func getListener(settings runtimeSettings) (net.Listener, error) {
	listeners, err := activation.Listeners()
	if err != nil {
		slog.Error("Failed to get listeners", "error", err.Error())
		return nil, err
	}

	var listener net.Listener
	if len(listeners) == 0 {
		listener, err = net.Listen("tcp", settings.serverAddress)
		if err != nil {
			slog.Error("Failed to listen", "error", err.Error())
			return nil, err
		}
	} else if len(listeners) > 1 {
		slog.Error("Too many sockets")
		return nil, fmt.Errorf("too many sockets")
	} else {
		listener = listeners[0]
	}

	return listener, nil
}

// / Provides the handle for the simple HTML site found at localhost:<port>/
func mainHandler(wg *sync.WaitGroup, shutdownTimer *time.Timer, settings runtimeSettings) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wg.Add(1)
		defer wg.Done()
		html := []byte(`<html>
             <head><title>cgroup Exporter</title></head>
				 <body>
					 <h1>cgroup Exporter</h1>
					 <p><a href='/metrics'>metrics</a></p>
					 <!-- Debug, to determine if metrics is updating -->
					 <h3>Current datetime</h3>
					 <p>` + time.Now().Format(time.RFC3339) + `</p>
				 </body>
             </html>`,
		)

		if _, err := w.Write(html); err != nil {
			slog.Error("mainHandler errored:", "error", err.Error())
		}

		shutdownTimer.Reset(settings.timeout)
	})
}

// Handles the metrics HTML exporting at localhost:<port>/<metrics-path>.
// This needs to be called on each hit of the URL so that the information
// that is presented is as accurate as possible
func metricHandler(wg *sync.WaitGroup, shutdownTimer *time.Timer, settings runtimeSettings) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wg.Add(1)
		defer wg.Done()
		reg := loadSliceMetrics(settings)
		promhttp.HandlerFor(reg, promhttp.HandlerOpts{Registry: reg}).ServeHTTP(w, r)

		shutdownTimer.Reset(settings.timeout)
	})
}

func loadSliceMetrics(settings runtimeSettings) *prometheus.Registry {
	reg := prometheus.NewRegistry()
	m := metrics.NewMetrics(reg)

	results := make(chan cgroup.CGroup)
	allResults := make(chan []cgroup.CGroup)
	wg := new(sync.WaitGroup)

	go func() {
		var cGroups []cgroup.CGroup
		for result := range results {
			cGroups = append(cGroups, result)
		}

		allResults <- cGroups
	}()

	wg.Add(1)
	slog.Debug("loadSliceMetrics: reading cgroup", "cgroup", settings.cGroupRoot)
	go cgroup.ReadCGroup(wg, results, "Root", settings.cGroupRoot, settings.enablePressure)

	if settings.userSlices {
		wg.Add(2)
		userPath := settings.cGroupRoot + "/user.slice"

		slog.Debug("loadSliceMetrics: reading user cgroups", "cgroup", userPath)
		go cgroup.ReadCGroup(wg, results, "user.slice", userPath, settings.enablePressure)
		go cgroup.ReadCGroupsWithSearch(wg, results, userPath, "user-", settings.enablePressure)
	}

	if settings.slurmJobs {
		wg.Add(1)
		slurmPath := settings.cGroupRoot + "/system.slice/slurmstepd.scope"

		slog.Debug("loadSliceMetrics: reading slurm cgroups", "cgroup", slurmPath)
		go cgroup.ReadCGroupsWithSearch(wg, results, slurmPath, "job_", settings.enablePressure)
	}

	slog.Debug("loadSliceMetrics: waiting for cgroups to be read")
	wg.Wait()
	close(results)
	cGroups := <-allResults
	close(allResults)

	slog.Info("loadSliceMetrics: cgroups read", "cgroups", len(cGroups))

	err := m.SetMetricsFromCGroups(cGroups, settings.slurmJobs)
	if err != nil {
		slog.Error(fmt.Errorf("loadSliceMetrics: failed to set metrics from cgroups- %w", err).Error())
	}

	slog.Info("loadSliceMetrics: metrics set")
	return reg
}
