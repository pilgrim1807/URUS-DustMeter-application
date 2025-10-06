package dpkg

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"io"
	"os"
	"strings"

	"github.com/blakesmith/ar"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/stapelberg/godebiancontrol"

	"urus.city/projects/hardware/common/go/exec"
	"urus.city/projects/hardware/controller/pkg"
)

var _ pkg.Package = (*DebianPackage)(nil)

// DebianPackage used to verify and install debian packages
type DebianPackage struct {
	filename  string
	signature string
	validator pkg.SignatureValidator
	dpkg      exec.NewCommandFn
}

// New create a new instance of debian package
func New(cfg Config) pkg.Package {
	return &DebianPackage{
		filename:  cfg.Filename,
		signature: cfg.Signature,
		validator: cfg.Validator,
		dpkg:      cfg.CommandFactory,
	}
}

// Validate validates package signature
func (pkg *DebianPackage) Validate() error {
	fdPkg, err := os.Open(pkg.filename)
	if err != nil {
		return errors.Wrapf(err, "failed to open package file `%s`", pkg.filename)
	}
	defer fdPkg.Close()

	fdSign, err := os.Open(pkg.signature)
	if err != nil {
		return errors.Wrapf(err, "failed to open signature file `%s`", pkg.signature)
	}
	defer fdSign.Close()

	return errors.Wrap(pkg.validator.Validate(fdPkg, fdSign), "failed to validate signature")
}

// Version returns package version
func (pkg *DebianPackage) Version() (string, error) {
	fd, err := os.Open(pkg.filename)
	if err != nil {
		return "", errors.Wrapf(err, "failed to open package")
	}
	defer fd.Close()

	arReader := ar.NewReader(fd)
	targz, err := pkg.getFileReader(NewReader(arReader), "control.tar.gz")
	if err != nil {
		return "", errors.Wrapf(err, "failed to read control.xz from package")
	}

	unpacker, err := gzip.NewReader(targz)
	if err != nil {
		return "", errors.Wrap(err, "failed to initialize xz unpacker")
	}

	control, err := pkg.getFileReader(NewReader(tar.NewReader(unpacker)), "control")
	if err != nil {
		return "", errors.Wrap(err, "failed to read control file from package")
	}

	p, err := godebiancontrol.Parse(control)
	if err != nil {
		return "", errors.Wrapf(err, "parse control file")
	}

	if len(p) != 1 {
		return "", errors.New("invalid control file")
	}

	v, ok := p[0]["Version"]
	if !ok {
		return "", errors.New("failed to get package version")
	}

	return v, nil
}

func (pkg *DebianPackage) getFileReader(r ArchiveReader, name string) (io.Reader, error) {
	for {
		hdr, err := r.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, errors.Errorf("`%s` not found in archive", name)
			}
			return nil, errors.Wrap(err, "error reading archive header")
		}

		if strings.TrimSuffix(strings.TrimPrefix(hdr.Name(), "./"), "/") == name {
			return r, nil
		}
	}
}

// Install installs package using dpkg
func (pkg *DebianPackage) Install(ctx context.Context) error {
	cmd := pkg.dpkg(ctx, "/usr/bin/dpkg", "-i", pkg.filename)
	output, err := cmd.CombinedOutput()
	log.Info(string(output))
	return errors.Wrap(err, "error running dpkg")
}
