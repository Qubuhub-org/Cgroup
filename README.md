# Control Group v2 exporter
The exporter is a golang server that is designed to work alongside systemd to export statistics about jobs and user
slices running on the machine. It works by hooking into a socket handed to it by SystemD, scraping the data from the
cgroup directory in the /sys/ filesystem, returning the data in a format that Prometheus can understand, and then
shutting down.

## Usage
The exporter is designed to be run as a systemd socket. To install it, run the following commands:
```bash
$ dnf install cgroupv2_exporter
$ systemctl enable --now cgroupv2_exporter.socket
```

## Configuration
The flags passed to the exporter when the service launches are defined in the `/etc/default/cgroupv2_exporter` file.
The following flags are available:

* `--user_slices`/`-u`: Enable the user slice collector. This will collect metrics about users sessions on the machine.
* `--slurm_slices`/`-s`: Enable the slurm slice collector. This will collect metrics about slurm jobs running on the
  machine.

## Metrics
The exporter exposes the following metrics:
- cpu_pressure_average: Average CPU pressure over the last 10, 60, and 300 seconds
- io_pressure_average: Average IO pressure over the last 10, 60, and 300 seconds
- memory_pressure_average: Average memory pressure over the last 10, 60, and 300 seconds
- load_idle: Average idle over previous second
- load_io_wait: Average iowait over previous second
- load_user: Average user load over previous second
- load_system: Average system load over previous second
- memory_current: Current memory usage in bytes
- memory_swap_current: Current swap usage in bytes

> Note: Pressure statistics come in cpu, io, and memory variants, as well as Some and Full, over 10, 60, and 300 second
> intervals. These metrics are strong representations of the current state of the system, and are not cumulative.
> How to interpret these metrics is outside the scope of this document, but more information can be found
> [here](https://facebookmicrosites.github.io/psi/).

## Building
To build the exporter, run the following commands:
```bash
$ git clone git@code.jlab.org:cni/software/cgroupv2-exporter.git
$ cd cgroupv2-exporter
$ make
```

If you want to build the RPM, run the following commands:
```bash
$ git clone git@code.jlab.org:cni/software/cgroupv2-exporter.git
$ cd cgroupv2-exporter
$ podman pull codecr.jlab.org/cni/containers/rpm-builder:el9
$ podman run --rm -it -v $(pwd):/shared:z rpm-builder:el9
```

## Testing
To test the exporter, run the following commands:
```bash
$ git clone git@code.jlab.org:cni/software/cgroupv2-exporter.git
$ cd cgroupv2-exporter
$ go test
```
