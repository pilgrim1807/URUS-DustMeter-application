package main

import (
	"log"
	"os"
	"os/exec"
	"strings"

	"github.com/kelseyhightower/envconfig"
)

// Version variable to be set via linker
var Version = "Development build(no stamp specified)"

// these are set via linker
var (
	RootPackage  = ""
	DriverScript = ""
)

// This binary wraps GoRules' gopackagesdriver and normalizes package names
// before passing in to the original driver.
//
// As of now, there's only one thing it does:
// If a package's name starts with "/" it treats it as an abs path to some dir
// inside monorepo (entc generates requests like that).
// Such packages are normalized (psuedocode):
//   normalizedPackageName = "urus.city/" + packageName.PathRelativeToMonorepoRoot()
//
// All other packages areleft untouched.
//
// Then it calls the original gopackagesdriver scripts with normalized args.

// Config type
type Config struct {
	BuildWorkspaceDirectory string `envconfig:"BUILD_WORKSPACE_DIRECTORY" required:"true"`
}

func main() {
	if RootPackage == "" {
		log.Panicf("please set main.RootPackage via linker defs")
	}

	if DriverScript == "" {
		log.Panicf("please set main.DriverScript via linker defs")
	}

	cfg := Config{}

	if err := envconfig.Process("", &cfg); err != nil {
		log.Panicf("failed to process env config: %s", err)
	}

	args, err := normalizePackages(os.Args[1:], cfg.BuildWorkspaceDirectory)
	if err != nil {
		log.Panicf("failed to normalize packages: %s", err)
	}

	// run script with pwd=workspace dir
	if err := os.Chdir(cfg.BuildWorkspaceDirectory); err != nil {
		log.Panicf("failed to change working dir: %s", err)
	}

	if err := runCmd(DriverScript, args...); err != nil {
		log.Panicf("failed to run cmd: %s", err)
	}
}

func runCmd(cmd string, args ...string) error {
	log.Printf(
		"RUN: %s",
		strings.Join(prepend(cmd, args...), " "),
	)

	c := exec.Command(cmd, args...)
	c.Stdin = os.Stdin
	c.Stderr = os.Stderr
	c.Stdout = os.Stdout

	return c.Run()
}

func prepend(s string, ss ...string) []string {
	return append([]string{s}, ss...)
}
