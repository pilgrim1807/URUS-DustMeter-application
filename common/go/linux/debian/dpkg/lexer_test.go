package dpkg

import (
	"io/ioutil"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSplitParagraphs(t *testing.T) {
	r := require.New(t)

	in, err := ioutil.ReadFile("testdata/entries.txt")
	r.NoError(err)

	paragraphs := splitParagraphs(in)
	r.Equal([]string{
		"Package: util-linux\nEssential: yes\nDescription: miscellaneous system utilities\n This package contains a number of important utilities, most of which\nOriginal-Maintainer: LaMont Jones <lamont@debian.org>",
		"Package: zlib1g\nStatus: install ok installed\nBreaks: libxml2 (<< 2.7.6.dfsg-2), texlive-binaries (<< 2009-12)\nDescription: compression library - runtime\n zlib is a library implementing the deflate compression method found\n in gzip and PKZIP.  This package includes the shared library.\nHomepage: http://zlib.net/\nOriginal-Maintainer: Mark Brown <broonie@debian.org>",
	}, paragraphs)
}

func TestHandleParagraph(t *testing.T) {
	r := require.New(t)

	in, err := ioutil.ReadFile("testdata/paragraph.txt")
	r.NoError(err)

	data, err := handleParagraph(in)
	r.NoError(err)

	r.Equal(map[string]string{
		"Breaks":              "libxml2 (<< 2.7.6.dfsg-2), texlive-binaries (<< 2009-12)",
		"Description":         "compression library - runtime zlib is a library implementing the deflate compression method found in gzip and PKZIP.  This package includes the shared library.",
		"Homepage":            "http://zlib.net/",
		"Original-Maintainer": "Mark Brown <broonie@debian.org>",
		"Package":             "zlib1g",
		"Status":              "install ok installed",
	}, data)
}

func TestLex(t *testing.T) {
	r := require.New(t)

	in, err := ioutil.ReadFile("testdata/entries.txt")
	r.NoError(err)

	pkgs, err := Lex(in)
	r.NoError(err)
	r.Equal([]map[string]string{
		{
			"Description":         "miscellaneous system utilities This package contains a number of important utilities, most of which",
			"Essential":           "yes",
			"Original-Maintainer": "LaMont Jones <lamont@debian.org>",
			"Package":             "util-linux",
		},
		{
			"Breaks":              "libxml2 (<< 2.7.6.dfsg-2), texlive-binaries (<< 2009-12)",
			"Description":         "compression library - runtime zlib is a library implementing the deflate compression method found in gzip and PKZIP.  This package includes the shared library.",
			"Homepage":            "http://zlib.net/",
			"Original-Maintainer": "Mark Brown <broonie@debian.org>",
			"Package":             "zlib1g",
			"Status":              "install ok installed",
		},
	}, pkgs)
}
