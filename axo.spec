%global debug_package %{nil}

Name:           axo
Version:        1.0.0
Release:        1%{?dist}
Summary:        Small tools for the terminal
License:        MIT
URL:            https://github.com/callmegautam/axo
Source0:        %{name}-%{version}.tar.gz

# Go modules are downloaded during the build, so the COPR project needs networking enabled.
BuildRequires:  golang
Recommends:     wl-clipboard
Recommends:     tmux

%description
Copy the previous command's output, see what is using a port, extract archives,
share files with your phone and other everyday terminal jobs, in one command.

%prep
%autosetup

%build
CGO_ENABLED=0 GOTOOLCHAIN=auto go build -trimpath -ldflags "-s -w -X github.com/callmegautam/axo/cmd.version=v%{version}" -o axo .
./axo man man

%install
install -Dpm0755 axo %{buildroot}%{_bindir}/axo
install -d %{buildroot}%{_mandir}/man1
install -pm0644 man/*.1 %{buildroot}%{_mandir}/man1/

%files
%license LICENSE
%doc README.md
%{_bindir}/axo
%{_mandir}/man1/axo*.1*

%changelog
* Thu Dec 31 2026 Gautam Suthar <iamgautamsuthar@outlook.com> - 1.0.0-1
- First release
