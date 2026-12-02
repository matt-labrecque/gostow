package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type dotfilesConfig struct {
	Profiles map[string]profileConfig `toml:"profiles"`
	Packages map[string]packageConfig `toml:"packages"`
}

type profileConfig struct {
	Packages []string `toml:"packages"`
}

type packageConfig struct {
	Source string `toml:"source"`
	Target string `toml:"target"`
}

type packageDeployment uint8

const (
	packageNotDeployed packageDeployment = iota
	packageDeployed
	packageConflict
	packageBroken
)

type profileDeploymentSummary struct {
	total      int
	deployed   int
	conflicted int
	broken     int
}

func (s profileDeploymentSummary) status() string {
	switch {
	case s.total == 0:
		return "empty"
	case s.deployed == s.total:
		return "deployed"
	case s.deployed > 0:
		return "partially deployed"
	case s.broken > 0:
		return "broken"
	case s.conflicted > 0:
		return "conflict"
	default:
		return "not deployed"
	}
}

func profileDeploymentStatus(profile profileConfig, packages map[string]packageConfig, repo, home string) (string, error) {
	summary := profileDeploymentSummary{total: len(profile.Packages)}
	for _, name := range profile.Packages {
		pkg, ok := packages[name]
		if !ok {
			return "", fmt.Errorf("package %q is not defined", name)
		}

		deployment, err := checkPackageDeployment(pkg, repo, home)
		if err != nil {
			return "", fmt.Errorf("package %q: %w", name, err)
		}

		switch deployment {
		case packageDeployed:
			summary.deployed++
		case packageConflict:
			summary.conflicted++
		case packageBroken:
			summary.broken++
		}
	}

	return summary.status(), nil
}

func checkPackageDeployment(pkg packageConfig, repo, home string) (packageDeployment, error) {
	if pkg.Source == "" {
		return packageNotDeployed, errors.New("source is empty")
	}
	if pkg.Target == "" {
		return packageNotDeployed, errors.New("target is empty")
	}

	target, err := resolveTarget(pkg.Target, home)
	if err != nil {
		return packageNotDeployed, err
	}

	source := pkg.Source
	if !filepath.IsAbs(source) {
		source = filepath.Join(repo, source)
	}
	source = filepath.Clean(source)

	info, err := os.Lstat(target)
	if errors.Is(err, fs.ErrNotExist) {
		return packageNotDeployed, nil
	}
	if err != nil {
		return packageNotDeployed, err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return packageConflict, nil
	}

	destination, err := os.Readlink(target)
	if err != nil {
		return packageNotDeployed, err
	}
	if !filepath.IsAbs(destination) {
		destination = filepath.Join(filepath.Dir(target), destination)
	}
	destination = filepath.Clean(destination)

	if !samePath(destination, source) {
		return packageConflict, nil
	}
	if _, err := os.Stat(source); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return packageBroken, nil
		}
		return packageNotDeployed, err
	}

	return packageDeployed, nil
}

func resolveTarget(target, home string) (string, error) {
	switch {
	case target == "~":
		return filepath.Clean(home), nil
	case strings.HasPrefix(target, "~/"):
		return filepath.Join(home, target[2:]), nil
	case filepath.IsAbs(target):
		return filepath.Clean(target), nil
	default:
		return filepath.Join(home, target), nil
	}
}

func samePath(a, b string) bool {
	if filepath.Clean(a) == filepath.Clean(b) {
		return true
	}

	resolvedA, errA := filepath.EvalSymlinks(a)
	resolvedB, errB := filepath.EvalSymlinks(b)
	if errA == nil && errB == nil && filepath.Clean(resolvedA) == filepath.Clean(resolvedB) {
		return true
	}

	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}
