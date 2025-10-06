package update

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"

	"urus.city/projects/hardware/common/go/exec"
	"urus.city/projects/hardware/common/go/helpers/fileutils"
	"urus.city/projects/hardware/common/go/types/paramsmap"
	"urus.city/projects/hardware/controller/pkg"
	"urus.city/projects/hardware/controller/pkg/dpkg"
	"urus.city/projects/hardware/controller/updater/actions"
)

var _ actions.Action = (*updateAction)(nil)

type updateOptions struct {
	Package   string `mapstructure:"package"`
	Signature string `mapstructure:"signature"`
}

type updateAction struct {
	name      string
	srcDir    string
	dstDir    string
	validator pkg.SignatureValidator
	dpkgCmd   exec.NewCommandFn
	options   updateOptions
}

// Name returns action short name
func (a *updateAction) Name() string {
	return a.name
}

// Description returns action description
func (a *updateAction) Description() string {
	return fmt.Sprintf("%s: update package %s", a.name, a.options.Package)
}

// Execute validates debian package and installs or upgrades it using dpkg package manager
func (a *updateAction) Execute(ctx context.Context) error {
	pkgFile, err := a.copy(filepath.Join(a.options.Package))
	if err != nil {
		return errors.Wrap(err, "failed to copy package")
	}

	signature, err := a.copy(filepath.Join(a.options.Signature))
	if err != nil {
		return errors.Wrap(err, "failed to copy package signature")
	}

	log.Printf("installing package %s", pkgFile)

	pkg := dpkg.New(dpkg.Config{
		Filename:       pkgFile,
		Signature:      signature,
		Validator:      a.validator,
		CommandFactory: a.dpkgCmd,
	})

	log.Infof("validating package signature")
	err = pkg.Validate()
	if err != nil {
		return errors.Wrap(err, "failed to validate package")
	}

	log.Infof("running dpkg install")
	err = pkg.Install(ctx)
	if err != nil {
		return errors.Wrapf(err, "failed to install package %s", a.options.Package)
	}

	return nil
}

func (a *updateAction) copy(filename string) (string, error) {
	src := filepath.Join(a.srcDir, filename)
	dst := filepath.Join(a.dstDir, filepath.Base(filename))
	err := fileutils.Copy(src, dst)
	if err != nil {
		return "", errors.Wrapf(err, "failed to copy file from `%s` to `%s`", src, dst)
	}

	return dst, nil
}

// NewUpdateActionFactory returns factory function to instantiate update actions
func NewUpdateActionFactory(srcDir, dstDir string, validator pkg.SignatureValidator, dpkg exec.NewCommandFn) actions.ActionFactoryFn {
	return func(name string, params paramsmap.ParamsMap) (actions.Action, error) {
		action := &updateAction{
			name:      name,
			srcDir:    srcDir,
			dstDir:    dstDir,
			validator: validator,
			dpkgCmd:   dpkg,
		}

		err := params.ToStruct(&action.options)
		if err != nil {
			return nil, errors.Wrap(err, "failed to parse options")
		}

		return action, nil
	}
}
