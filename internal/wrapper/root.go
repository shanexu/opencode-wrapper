package wrapper

import (
	"os"
	"path/filepath"
)

var dirMarkers = []string{
	".opencode",
}

var vcsDirMarkers = []string{
	".git",
	".hg",
	".svn",
	".bzr",
	".fslckout",
	"_darcs",
	".pijul",
	".sl",
	".jj",
}

var toolDirMarkers = []string{
	".cursor",
	".claude",
	".vscode",
	".idea",
}

var fileMarkers = []string{
	"Makefile",
	"configure.ac",
	"configure.in",
	"CMakeLists.txt",
	"meson.build",
	"TAGS",
	"GTAGS",
	"cscope.out",
}

func checkMarkers(directory string, markers []string, checkFn func(string) bool) (bool, []string) {
	var found []string
	for _, name := range markers {
		if checkFn(filepath.Join(directory, name)) {
			found = append(found, name)
		}
	}
	return len(found) > 0, found
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func isRoot(path string) bool {
	parent := filepath.Dir(path)
	return path == parent
}

// FindProjectRoot walks from cwd upward to detect the project root
// using a 3-tier fallback strategy:
//  1. Directory markers (e.g. .opencode)
//  2. VCS and tool directories (e.g. .git, .claude)
//  3. Build file markers (e.g. Makefile, CMakeLists.txt)
//
// Returns ("", nil) if no root is found.
func FindProjectRoot() (string, []string) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", nil
	}

	// Tier 1: DIR_MARKERS as directories
	current := cwd
	for {
		found, markers := checkMarkers(current, dirMarkers, isDir)
		if found {
			return current, markers
		}
		if isRoot(current) {
			break
		}
		current = filepath.Dir(current)
	}

	// Tier 2: VCS + TOOL dir markers as directories
	current = cwd
	allDirMarkers := append(vcsDirMarkers, toolDirMarkers...)
	for {
		found, markers := checkMarkers(current, allDirMarkers, isDir)
		if found {
			return current, markers
		}
		if isRoot(current) {
			break
		}
		current = filepath.Dir(current)
	}

	// Tier 3: FILE_MARKERS as files
	current = cwd
	for {
		found, markers := checkMarkers(current, fileMarkers, isFile)
		if found {
			return current, markers
		}
		if isRoot(current) {
			break
		}
		current = filepath.Dir(current)
	}

	return "", nil
}
