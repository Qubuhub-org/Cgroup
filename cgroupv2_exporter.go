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

	--metrics-path [value]
		Select where metrics are output on the server, defaults to "/metrics"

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

The metrics that are exported via HTTP are in Prometheus's format so that
it can scrape the systems. Each gauge that is exported has an associated
label that represents where the gauge was scraped from. Those labels can
then be paired with additional information from other datasets to allow
for greater analytics on our user base.
*/
package main

import (
	"cgroupv2_exporter/metrics"
	"errors"
	"fmt"
	"github.com/coreos/go-systemd/v22/activation"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/urfave/cli/v2"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	app := &cli.App{
		Name:    "cgroupv2_exporter",
		Usage:   "Prometheus metrics for cgroup v2",
		Version: "0.0.1",
		Before:  setupLogging,
		Action:  run,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "log-level",
				Aliases: []string{"l"},
				Usage:   "Log level (debug, info, warn, error)",
				Value:   "warn",
			},
			&cli.StringFlag{
				Name:  "metrics-path",
				Usage: "Path under which to expose metrics.",
				Value: "/metrics",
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
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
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

func run(c *cli.Context) error {
	listeners, err := activation.Listeners()
	if err != nil {
		return err
	}

	var listener net.Listener
	if len(listeners) == 0 {
		listener, err = net.Listen("tcp", ":"+strconv.Itoa(c.Int("port")))
		if err != nil {
			return err
		}
	} else if len(listeners) > 1 {
		return fmt.Errorf("too many sockets")
	} else {
		listener = listeners[0]
	}

	shutdownCh := make(chan struct{})
	server := &http.Server{}

	http.Handle("/", mainHandler(c.String("metrics-path"), shutdownCh))
	http.Handle(
		c.String("metrics-path"),
		metricHandler(c.Bool("user_slices"), c.Bool("slurm_jobs"), shutdownCh),
	)

	go func() {
		err = server.Serve(listener)
		if err != nil && !errors.Is(http.ErrServerClosed, err) {
			panic(fmt.Errorf("server failed: %v", err))
		}
	}()

	<-shutdownCh

	return nil
}

// / Provides the handle for the simple HTML site found at localhost:<port>/
func mainHandler(metricsEndpoint string, shutdownCh chan struct{}) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		html := []byte(`<html>
             <head><title>cgroup Exporter</title></head>
             <body>
             <h1>cgroup Exporter</h1>
             <p><a href='` + metricsEndpoint + `'>metrics</a></p>
			 <!-- Debug, to determine if metrics is updating -->
			 <h3>Current datetime</h3>
			 <p>` + time.Now().Format(time.RFC3339) + `</p>
             </body>
             </html>`,
		)

		if _, err := w.Write(html); err != nil {
			slog.Error(err.Error())
		}

		shutdownCh <- struct{}{}
	})
}

// Handles the metrics HTML exporting at localhost:<port>/<metrics-path>.
// This needs to be called on each hit of the URL so that the information
// that is presented is as accurate as possible
func metricHandler(user bool, slurm bool, shutdownCh chan struct{}) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reg := loadSliceMetrics(user, slurm)
		promhttp.HandlerFor(reg, promhttp.HandlerOpts{Registry: reg}).ServeHTTP(w, r)

		shutdownCh <- struct{}{}
	})
}

func loadSliceMetrics(user bool, slurm bool) *prometheus.Registry {
	var wg sync.WaitGroup

	reg := prometheus.NewRegistry()
	m := metrics.NewMetrics(reg)

	slices := [][]string{
		{"/sys/fs/cgroup/system.slice", "system.slice"},
	}
	subSlices := [][]string{}

	if user {
		slices = append(slices, []string{"/sys/fs/cgroup/user.slice", "user.slice"})
		subSlices = append(subSlices, []string{"/sys/fs/cgroup/user.slice", "user-"})
	}

	if slurm {
		slices = append(slices, []string{"/sys/fs/cgroup/system.slice/slurmstepd.scope", "slurmstepd.scope"})
		subSlices = append(subSlices, []string{"/sys/fs/cgroup/system.slice/slurmstepd.scope", "job_"})
	}

	for _, data := range slices {
		slice, label := data[0], data[1]

		wg.Add(1)
		go m.Parse(&wg, slice, label)
	}

	for _, data := range subSlices {
		basePath, search := data[0], data[1]
		grabSubSlices(&wg, basePath, search, m)
	}

	wg.Wait()
	return reg
}

// Scans a provided directory for subdirectories matching the search pattern
// This allows us to find the job and user scopes
func grabSubSlices(wg *sync.WaitGroup, basePath string, search string, m *metrics.Metrics) {
	files, err := os.ReadDir(basePath)
	if err != nil {
		slog.Error(err.Error())
		return
	}

	for _, file := range files {
		if file.IsDir() && strings.Contains(file.Name(), search) {
			wg.Add(1)
			go m.Parse(wg, basePath+"/"+file.Name(), file.Name())
		}
	}
}
