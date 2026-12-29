package main

import (
	"fmt"
	"os"
	"path/filepath"

	"package-json-formatter/internal/config"
	"package-json-formatter/internal/discover"
)

func resolveTargets(args []string, cfg config.Config, cfgDir string, recursive bool) ([]string, error) {
	if len(cfg.Roots) > 0 {
		return targetsFromConfigRoots(cfg, cfgDir)
	}
	if !recursive {
		return targetsNonRecursive(args)
	}
	return targetsRecursive(args, cfg)
}

func targetsFromConfigRoots(cfg config.Config, cfgDir string) ([]string, error) {
	if cfgDir == "" {
		return nil, fmt.Errorf("config sets \"roots\" but no config file was loaded (roots are relative to the config file); add %s or pass -config", defaultConfigFile)
	}
	var absRoots []string
	for _, r := range cfg.Roots {
		r = filepath.Clean(r)
		if !filepath.IsAbs(r) {
			r = filepath.Join(cfgDir, r)
		}
		absRoots = append(absRoots, r)
	}
	return discover.FromRoots(absRoots, cfg.SkipDirNames)
}

func targetsNonRecursive(args []string) ([]string, error) {
	var out []string
	for _, a := range args {
		a = filepath.Clean(a)
		st, err := os.Stat(a)
		if err != nil {
			return nil, err
		}
		if st.IsDir() {
			pj := filepath.Join(a, discover.PackageJSON)
			if _, err := os.Stat(pj); err != nil {
				return nil, fmt.Errorf("%s: no package.json in directory", a)
			}
			out = append(out, pj)
			continue
		}
		if filepath.Base(a) != discover.PackageJSON {
			return nil, fmt.Errorf("%s: expected a package.json path or directory", a)
		}
		out = append(out, a)
	}
	return out, nil
}

func targetsRecursive(args []string, cfg config.Config) ([]string, error) {
	var all []string
	seen := make(map[string]bool)
	for _, a := range args {
		a = filepath.Clean(a)
		st, err := os.Stat(a)
		if err != nil {
			return nil, err
		}
		var walkRoot, displayRoot string
		explicitPath := ""
		if st.IsDir() {
			walkRoot, displayRoot, err = resolveWalkRoot(a)
			if err != nil {
				return nil, err
			}
		} else {
			if filepath.Base(a) != discover.PackageJSON {
				return nil, fmt.Errorf("%s: use a directory or package.json when -r is set", a)
			}
			walkRoot, displayRoot, err = resolveWalkRoot(filepath.Dir(a))
			if err != nil {
				return nil, err
			}
			explicitPath = filepath.Join(displayRoot, filepath.Base(a))
		}
		list, err := discover.FromRoots([]string{walkRoot}, cfg.SkipDirNames)
		if err != nil {
			return nil, err
		}
		for _, p := range list {
			if walkRoot != displayRoot {
				if rel, err := filepath.Rel(walkRoot, p); err == nil {
					p = filepath.Join(displayRoot, rel)
				}
			}
			if !seen[p] {
				seen[p] = true
				all = append(all, p)
			}
		}
		if explicitPath != "" && !seen[explicitPath] {
			seen[explicitPath] = true
			all = append(all, explicitPath)
		}
	}
	return all, nil
}

func resolveWalkRoot(path string) (string, string, error) {
	walkRoot := path
	displayRoot := path
	info, err := os.Lstat(path)
	if err != nil {
		return "", "", err
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return walkRoot, displayRoot, nil
	}
	walkRoot, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", "", err
	}
	displayRoot, err = filepath.Abs(path)
	if err != nil {
		return "", "", err
	}
	walkRoot, err = filepath.Abs(walkRoot)
	if err != nil {
		return "", "", err
	}
	return walkRoot, displayRoot, nil
}
