package main

import (
	"errors"
	"os"
	"path/filepath"
)

// resolveReportPath resolves aliases even when the report or its directory has
// not been created yet. Git and Go must use the same physical path namespace.
func resolveReportPath(name string) (string, error) {
	absolute, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if filepath.Dir(absolute) == absolute {
		return "", err
	}
	parent, err := resolveReportPath(filepath.Dir(absolute))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(absolute)), nil
}
