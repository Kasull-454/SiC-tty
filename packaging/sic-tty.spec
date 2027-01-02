# Spec di SiC-tty per COPR.
#
# Sorgenti:
#   0  il tag v%%{version} da GitHub
#   1  le dipendenze Go (vendor/), da preparare a ogni release:
#        go mod vendor && tar czf sic-tty-%%{version}-vendor.tar.gz vendor
#      e da caricare fra gli asset della release
#   2,3  libghostty-vt precompilata da MyGo per amd64 e arm64: è la build
#      che il plugin terminal di mygo v0.7.3 indica nel suo mygo-plugin.json.
#      Va aggiornata (URL e SHA-256 qui sotto) quando si aggiorna mygo.
#
# Il chroot di COPR non ha rete: vendor/ e le librerie arrivano come sorgenti,
# e `mygo build` trova libghostty-vt già nella sua cache, con lo SHA-256 giusto.

%global forgeurl    https://github.com/Kasull-454/SiC-tty
%global ghostty_rel https://github.com/egoist/mygo/releases/download/libghostty-vt-befcdfd2c3a1
%global ghostty_sha_x86_64  9dcd8af0de67778a561f436cb673a9fb1738be8fa00849dad49606baed1e57d7
%global ghostty_sha_aarch64 fb163f8f123206956751f1c4f0303b40899513b7dc171a8ab8d85ba7cd541bc0

%ifarch x86_64
%global target      linux-amd64
%global ghostty_sha %{ghostty_sha_x86_64}
%endif
%ifarch aarch64
%global target      linux-arm64
%global ghostty_sha %{ghostty_sha_aarch64}
%endif

# Eseguibile Go linkato con -s -w e libreria già strippata: niente debuginfo.
%global debug_package %{nil}
# libghostty-vt è privata dell'app: non la offre al sistema.
%global __provides_exclude_from ^%{_libdir}/%{name}/.*$

Name:           sic-tty
Version:        0.4.3
Release:        1%{?dist}
Summary:        Terminal with side tabs, SSH and distrobox

# SiC-tty e libghostty-vt: MIT; icone dei sistemi (Dashboard Icons): Apache-2.0;
# dipendenze Go: purego Apache-2.0, golang.org/x/* BSD-3-Clause,
# go-text/typesetting Unlicense OR BSD-3-Clause.
License:        MIT AND Apache-2.0 AND BSD-3-Clause AND (Unlicense OR BSD-3-Clause)
URL:            %{forgeurl}
Source0:        %{forgeurl}/archive/v%{version}/%{name}-%{version}.tar.gz
Source1:        %{forgeurl}/releases/download/v%{version}/%{name}-%{version}-vendor.tar.gz
Source2:        %{ghostty_rel}/libghostty-vt-linux-amd64.so
Source3:        %{ghostty_rel}/libghostty-vt-linux-arm64.so

ExclusiveArch:  x86_64 aarch64

BuildRequires:  golang >= 1.27.3
BuildRequires:  desktop-file-utils

# Caricate con dlopen (purego), quindi invisibili al generatore automatico.
Requires:       libgtk-3.so.0()(64bit)
Requires:       libepoxy.so.0()(64bit)
Requires:       libEGL.so.1()(64bit)
Requires:       libfontconfig.so.1()(64bit)
# il menu nel Menu globale di Plasma, su Wayland (appmenu di libchiyuki)
Requires:       libwayland-client.so.0()(64bit)
Requires:       hicolor-icon-theme
# Icona nel vassoio.
Recommends:     libayatana-appindicator-gtk3
Recommends:     distrobox
# Colori e carattere da "Segui Konsole" (ne legge solo i profili).
Suggests:       konsole

%description
SiC-tty is a terminal for KDE and other Linux desktops, built with MyGo and
Ghostty's terminal emulator (libghostty-vt). Tabs live in an expandable
sidebar on the left; it keeps saved SSH hosts with a built-in client, lists
and opens distrobox containers, follows Konsole's colors and font, and ships
hundreds of color themes.

%prep
%autosetup -n SiC-tty-%{version}
tar xzf %{SOURCE1}
# due LICENSE diversi: quello delle icone dei sistemi col suo nome
cp -p assets/os/LICENSE LICENSE.os-icons

%build
export GOTOOLCHAIN=local GOFLAGS=-mod=vendor GOPROXY=off
export XDG_CACHE_HOME=%{_builddir}/cache
%ifarch x86_64
so=%{SOURCE2}
%else
so=%{SOURCE3}
%endif
echo "%{ghostty_sha}  $so" | sha256sum -c -
install -Dm0755 "$so" \
    "$XDG_CACHE_HOME/mygo/natives/%{ghostty_sha}/libghostty-vt.so"
go tool mygo build

%install
cd build/%{target}
# L'app intera in una cartella sua: l'eseguibile cerca libghostty-vt,
# LICENSE e NOTICE.md accanto a sé.
install -Dm0755 sic-tty          %{buildroot}%{_libdir}/%{name}/sic-tty
install -Dm0755 libghostty-vt.so %{buildroot}%{_libdir}/%{name}/libghostty-vt.so
install -Dm0644 LICENSE          %{buildroot}%{_libdir}/%{name}/LICENSE
install -Dm0644 NOTICE.md        %{buildroot}%{_libdir}/%{name}/NOTICE.md
install -d %{buildroot}%{_bindir}
ln -s ../%{_lib}/%{name}/sic-tty %{buildroot}%{_bindir}/sic-tty
desktop-file-install --dir=%{buildroot}%{_datadir}/applications sic-tty.desktop
cd ../..
install -Dm0644 assets/icons/icon.svg \
    %{buildroot}%{_datadir}/icons/hicolor/scalable/apps/sic-tty.svg
# "Apri SiC-tty qui" nel menu contestuale di Dolphin.
install -Dm0644 packaging/dolphin/sic-tty-here.desktop \
    %{buildroot}%{_datadir}/kio/servicemenus/sic-tty-here.desktop

%check
desktop-file-validate %{buildroot}%{_datadir}/applications/sic-tty.desktop
export GOTOOLCHAIN=local GOFLAGS=-mod=vendor GOPROXY=off
export MYGO_GHOSTTY_VT=%{buildroot}%{_libdir}/%{name}/libghostty-vt.so
go test ./...

%files
%license LICENSE LICENSE.os-icons assets/os/NOTICE.md
%doc README.md
%{_bindir}/sic-tty
%{_libdir}/%{name}/
%{_datadir}/applications/sic-tty.desktop
%{_datadir}/icons/hicolor/scalable/apps/sic-tty.svg
%dir %{_datadir}/kio
%dir %{_datadir}/kio/servicemenus
%{_datadir}/kio/servicemenus/sic-tty-here.desktop

%changelog
* Sat Jan 02 2027 Kasull-454 - 0.4.3-1
- Impostazioni nella finestra standard di kiriGO: Generale e Terminale di
  SiC-tty, la sezione Aspetto di kiriGO (stile, lingua, pulsanti della
  finestra, trasparenza, colori) con in fondo i colori del terminale,
  Informazioni in fondo
- La lingua sta in chiyukiappsrc ([App][sic-tty] Language), come la
  sceglie l'Aspetto di kiriGO; quella di prima vi passa una volta

* Sat Jan 02 2027 Kasull-454 - 0.4.2-1
- libchiyuki v0.5.11
- I menu del terminale hanno i colori dello schema che l'app usa (quello di
  chiyukiappsrc per SiC-tty o per tutte le app Chiyuki), non più quelli di
  kdeglobals
- Tolte dallo stato le scelte vecchie di opacità, materiale e pulsanti: le
  decidono le preferenze comuni

* Mon Dec 28 2026 Kasull-454 - 0.4.1-1
- Preferenze comuni di chiyukiappsrc dalla prima finestra: kde.SetAppID
  prima della finestra, così [App][sic-tty] sceglie trasparenza, colori e
  pulsanti da subito; con Transparency=opaque pagina e terminale pieni
- Grandezza dei pulsanti della finestra in [App][sic-tty] Scale, con
  kde.WritePref e «Eredita»
- «Chiyuki MakeUp» al posto di kiriGO-cfg nelle impostazioni

* Mon Dec 28 2026 Kasull-454 - 0.4.0-1
- libchiyuki v0.5.4: segue le impostazioni generali delle app libchiyuki;
  menu dell'app in alto a sinistra dell'intestazione
- Barra laterale come in kiriGO: il logo del terminale la riduce, voci
  standard su una riga, Aggiorna in fondo sopra le impostazioni
- Distrobox sottolineati secondo lo stato, prima quelli in esecuzione;
  opzione per raggrupparne i fermi in una voce
- Menu globale tradotto; Modifica con le voci del menu del terminale

* Fri Dec 25 2026 Kasull-454 - 0.3.0-1
- Finestre di kiriGO (libchiyuki): barra laterale di schede, host SSH e
  distrobox, riducibile alle icone, nello stile di Plasma (Breeze, Darkly,
  Aurora), traslucide dove lo stile lo è
- Impostazioni nel modulo di kiriGO
- Requires libwayland-client, caricata con dlopen per il Menu globale

* Thu Dec 10 2026 Kasull-454 - 0.2.0-1
- Voce "Apri SiC-tty qui" nel menu contestuale di Dolphin
- Opzione --workdir per aprire una scheda in una cartella

* Wed Dec 09 2026 Kasull-454 - 0.1.0-1
- Prima versione
