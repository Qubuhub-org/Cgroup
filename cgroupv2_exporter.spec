Name:           cgroupv2_exporter
Version:        0.2.0
Release:        0%{?dist}

License:        LGPLv3+
Summary:        Prometheus exporter for cgroup v2 metrics
URL:            https://code.jlab.org/cst/software/cgroupv2_exporter

Source:        %{expand:%%(pwd)}

%description
A simple Prometheus exporter for cgroup v2 metrics and pressure stall
information. It supports cgroups for the user, system, and slurm.

%prep
# We can't rely on setup for building in the source directory
mkdir %{_sourcedir}/shared/
cp -ar %{SOURCEURL0}/. %{_sourcedir}/shared/
cp -ar %{_sourcedir}/shared/. %{_builddir}

%build
make build

%install
install -D -m 0755 %{name} %{buildroot}%{_bindir}/%{name}
install -D -m 0644 systemd/%{name}.service %{buildroot}%{_unitdir}/%{name}.service
install -D -m 0644 systemd/%{name}.socket %{buildroot}%{_unitdir}/%{name}.socket
mkdir -p %{buildroot}%{_sysconfdir}/default/
echo "OPTARGS=" > %{buildroot}%{_sysconfdir}/default/%{name}

%post
%systemd_post %{name}.socket
%systemd_post %{name}.service

%preun
%systemd_preun %{name}.socket
%systemd_preun %{name}.service

%postun
%systemd_postun_with_restart %{name}.socket
%systemd_postun_with_restart %{name}.service

%files
%{_bindir}/%{name}
%{_unitdir}/%{name}.service
%{_unitdir}/%{name}.socket
%config(noreplace) %{_sysconfdir}/default/%{name}

%changelog
* Sat Dec 31 2023 Mark Jones <maj@jlab.org>
- Added support to enable/disable Pressure Stall Information
- Refactored code to serparate out Metrics and CGroup Parsing
- Added server timeout to handle long running requests and
  handle multiple requests at once
- Significantly improved error handling and logging
- Swapped cpu utilization metrics to return total time instead of
  percentage over the last second

* Wed Nov 8 2023 Mark Jones <maj@jlab.org>
- Added support for load average metrics

* Tue Nov 7 2023 Mark Jones <maj@jlab.org>
- Removed metrics path as an argument

* Tue Oct 31 2023 Mark Jones <maj@jlab.org>
- ~*Spooky Day*~
- The server will now shut down after it serves a request
- RPM will now create a default config file

* Mon Oct 30 2023 Mark Jones <maj@jlab.org>
- Initial package
