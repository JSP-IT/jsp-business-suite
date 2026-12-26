package web

import (
	"fmt"
	"net/http"
	"slices"
	"strings"

	"rsc.io/qr"

	"github.com/JSP-IT/jsp-business-suite/internal/i18n"
	"github.com/JSP-IT/jsp-business-suite/internal/modules"
	"github.com/JSP-IT/jsp-business-suite/internal/releases"
)

// platformNames maps the systems named in modules.Module.Platforms to the download page's systems.
var platformNames = map[string]releases.Platform{
	"Windows": releases.Windows, "macOS": releases.MacOS, "Linux": releases.Linux, "Android": releases.Android,
}

// appPlatforms lists the systems an app is made for, in the order the module names them.
func appPlatforms(m modules.Module) []releases.Platform {
	var out []releases.Platform
	for _, name := range strings.Split(m.Platforms, ",") {
		if p, ok := platformNames[strings.TrimSpace(name)]; ok {
			out = append(out, p)
		}
	}
	return out
}

// installStep is one step of the installation, with an optional terminal command.
type installStep struct {
	Text, Code string
}

// downloadPackage is one file to download.
type downloadPackage struct {
	releases.Package
	Label string // the processor and the kind of package, e.g. "Apple silicon (M1 or newer) · Disk image (.dmg)"
	Size  string
}

// downloadSystem is one operating system on the download page: its packages, the best first, and how to install.
type downloadSystem struct {
	ID       releases.Platform
	Name     string
	Packages []downloadPackage
	Steps    []installStep
	Notes    []string
	QR       *qrCode
}

// qrCode is a QR code drawn as an SVG path, with the quiet zone around it.
type qrCode struct {
	Size  int    // modules on a side, the quiet zone included
	Path  string // the dark modules
	Title string // the text alternative
}

// newQR encodes text with medium error correction. Each run of dark modules on a row is one rectangle of the path.
func newQR(text, title string) *qrCode {
	c, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil
	}
	const quiet = 4
	var b strings.Builder
	for y := 0; y < c.Size; y++ {
		for x := 0; x < c.Size; {
			if !c.Black(x, y) {
				x++
				continue
			}
			start := x
			for x < c.Size && c.Black(x, y) {
				x++
			}
			fmt.Fprintf(&b, "M%d %dh%dv1h-%dz", start+quiet, y+quiet, x-start, x-start)
		}
	}
	return &qrCode{Size: c.Size + 2*quiet, Path: b.String(), Title: title}
}

// fileSize writes a size in megabytes, with the language's decimal separator.
func fileSize(lang string, n int64) string {
	if n <= 0 {
		return ""
	}
	var s, unit string
	switch mb := float64(n) / 1e6; {
	case mb >= 10:
		s, unit = fmt.Sprintf("%.0f", mb), "MB"
	case mb >= 1:
		s, unit = fmt.Sprintf("%.1f", mb), "MB"
	default:
		s, unit = fmt.Sprintf("%.0f", max(float64(n)/1e3, 1)), "kB"
	}
	if lang == "fi" {
		s = strings.Replace(s, ".", ",", 1)
	}
	return s + " " + unit
}

// packageLabel names a package by its processor and kind, so a person can tell the files apart.
func packageLabel(lang string, p releases.Package) string {
	format := i18n.T(lang, "download.format."+p.Format)
	var arch string
	switch {
	case p.Arch == "" || p.Platform == releases.Android:
	case p.Platform == releases.MacOS && p.Arch != "universal":
		arch = i18n.T(lang, "download.arch.mac_"+p.Arch)
	default:
		arch = i18n.T(lang, "download.arch."+p.Arch)
	}
	if arch == "" {
		return format
	}
	return arch + " · " + format
}

// downloadSystemOf builds one system's part of the page. pkgs are the release's packages for it, the best first;
// without the release, the page links to the releases page and still shows how to install.
func downloadSystemOf(lang string, m modules.Module, p releases.Platform, pkgs []releases.Package, rel *releases.Release,
	device releases.Platform) downloadSystem {
	d := downloadSystem{ID: p, Name: i18n.T(lang, "download.os."+string(p))}
	arches := map[string]bool{}
	for _, pk := range pkgs {
		d.Packages = append(d.Packages, downloadPackage{Package: pk, Label: packageLabel(lang, pk), Size: fileSize(lang, pk.Size)})
		arches[pk.Arch] = true
	}
	primary := ""
	if len(pkgs) > 0 {
		primary = pkgs[0].Format
	}
	step := func(key string, args ...any) {
		d.Steps = append(d.Steps, installStep{Text: i18n.T(lang, key, args...)})
	}
	note := func(key string) { d.Notes = append(d.Notes, i18n.T(lang, key)) }
	switch p {
	case releases.Windows:
		switch primary {
		case "msi", "msix", "exe":
			step("download.step.windows_installer")
		default:
			step("download.step.windows_zip")
			step("download.step.windows_run")
		}
		note("download.note.smartscreen")
	case releases.MacOS:
		switch primary {
		case "pkg":
			step("download.step.macos_pkg")
		case "zip":
			step("download.step.macos_zip")
		default:
			step("download.step.macos_dmg")
		}
		step("download.step.macos_open")
		note("download.note.gatekeeper")
		switch {
		case len(pkgs) == 0:
		case !arches["x64"] && !arches["universal"]:
			note("download.note.no_intel")
		case arches["x64"] && arches["arm64"]:
			note("download.note.mac_chip")
		}
	case releases.Linux:
		// The kinds of packages are alternatives: one step for each, the most common first.
		seen := map[string]bool{}
		for _, pk := range pkgs {
			if seen[pk.Format] {
				continue
			}
			seen[pk.Format] = true
			switch pk.Format {
			case "deb":
				d.Steps = append(d.Steps, installStep{Text: i18n.T(lang, "download.step.linux_deb"), Code: "sudo apt install ./" + pk.Name})
			case "rpm":
				d.Steps = append(d.Steps, installStep{Text: i18n.T(lang, "download.step.linux_rpm"), Code: "sudo dnf install ./" + pk.Name})
			case "appimage":
				d.Steps = append(d.Steps, installStep{Text: i18n.T(lang, "download.step.linux_appimage"),
					Code: "chmod +x " + pk.Name + " && ./" + pk.Name})
			default:
				step("download.step.linux_tar")
			}
		}
		if len(d.Steps) == 0 {
			step("download.step.linux_tar")
		}
	case releases.Android:
		step("download.step.android_get")
		step("download.step.android_open")
		step("download.step.android_start", m.Name)
		note("download.note.unknown_apps")
		if len(pkgs) > 0 {
			switch {
			case pkgs[0].TestSigned:
				note("download.note.test_signed")
			case m.TestSigned:
				note("download.note.replace_test_signed")
			}
		}
		// A person at a computer scans the code with the phone; on the phone itself the button is enough.
		if device != releases.Android {
			target := m.ReleasesURL()
			switch {
			case len(pkgs) > 0:
				target = pkgs[0].URL
			case rel != nil:
				target = rel.NotesURL()
			}
			d.QR = newQR(target, i18n.T(lang, "download.qr_title", m.Name))
		}
	}
	return d
}

// downloadPage shows how to get a desktop or mobile app: a button per system with the latest release's file, the
// person's own system first, and short installation steps.
func (s *Server) downloadPage(w http.ResponseWriter, r *http.Request) {
	sess, _, ok := s.signedIn(w, r)
	if !ok {
		return
	}
	m, ok := modules.ByID(r.PathValue("module"))
	if !ok || m.Kind != modules.Download || !s.cfg.Downloads {
		s.errorPage(w, r, http.StatusNotFound, "error.not_found")
		return
	}
	lang := s.lang(r)
	m = m.In(lang)
	view := s.releases.Get(r.Context(), m.Repo)
	rel := view.Release
	pkgs := releases.Packages(rel)
	device := releases.Device(r.UserAgent(), r.Header.Get("Sec-CH-UA-Platform"))
	platforms := appPlatforms(m)
	data := map[string]any{
		"Lang": lang, "Session": sess, "App": m, "Description": i18n.T(lang, "desc."+m.ID),
		"ReleasesURL": m.ReleasesURL(), "AllURL": m.RepoURL() + "/releases", "ReadmeURL": m.RepoURL() + "#installation",
	}
	if reg, err := modules.Load(); err != nil {
		s.log.Error("app registry", "err", err)
	} else if p, ok := reg.App(m.ID); ok {
		data["About"] = aboutApp(lang, reg, p)
	}
	if rel != nil {
		data["Release"] = rel
		if rel.Published.IsZero() {
			data["VersionLine"] = i18n.T(lang, "download.version_only", rel.Version())
		} else {
			data["VersionLine"] = i18n.T(lang, "download.version", rel.Version(), i18n.Day(lang, rel.Published.In(s.cfg.TimeZone)))
		}
		if sums, ok := rel.Checksums(); ok {
			data["Sums"] = sums.URL
		}
	}
	if !view.Checked.IsZero() {
		data["Checked"] = i18n.Day(lang, view.Checked.In(s.cfg.TimeZone))
	}
	var suggested *downloadSystem
	var others []downloadSystem
	for _, p := range platforms {
		d := downloadSystemOf(lang, m, p, pkgs[p], rel, device)
		if p == device {
			suggested = &d
		} else {
			others = append(others, d)
		}
	}
	if device != "" && suggested == nil {
		data["NotForDevice"] = i18n.T(lang, "download.not_for_device", m.Name, m.Platforms)
		data["ScanHint"] = slices.Contains(platforms, releases.Android)
	}
	data["Suggested"], data["Others"] = suggested, others
	s.render(w, r, http.StatusOK, "downloads", data)
}
