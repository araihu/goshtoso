package demo

import (
	"path"
	"regexp"

	"github.com/araihu/goshtoso/site/internal/buildinfo"
	"github.com/araihu/goshtoso/site/internal/pages/catalog"
)

var goModuleVersionPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(?:[-+][0-9A-Za-z.-]+)?$`)

type goAPIPackage struct {
	Name string
	Path string
	URL  string
}

type goAPIReference struct {
	Packages  []goAPIPackage
	Version   string
	Versioned bool
}

func componentGoAPIReferenceData(active string) goAPIReference {
	entry, ok := catalog.LookupActive(active)
	if !ok {
		return goAPIReference{}
	}

	version := buildinfo.GoDocsVersion()
	return newGoAPIReference(entry, version)
}

func newGoAPIReference(entry catalog.Entry, version string) goAPIReference {
	reference := goAPIReference{Version: version, Versioned: goModuleVersionPattern.MatchString(version)}
	for _, packagePath := range entry.GoPackagePaths() {
		pkg := goAPIPackage{Name: path.Base(packagePath), Path: packagePath}
		if reference.Versioned {
			pkg.URL = catalog.GoDocsURL(packagePath, version)
		}
		reference.Packages = append(reference.Packages, pkg)
	}
	return reference
}
