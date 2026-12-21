// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// initVenv initializes a Python virtual environment at the given path
// and installs dependencies. If the path already contains a valid venv, it just installs
// dependencies. If not, it creates a new venv first. Overwrite updates packages
// in place without prompting when the venv already exists.
func initVenv(venvPath string, venvName string, includePre bool, overwrite bool) error {
	// Normalize path
	absPath, err := filepath.Abs(venvPath)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	log.Printf("Using venv path: %s", absPath)

	// Check Python version
	out, err := exec.Command("python3", "--version").Output()
	if err != nil {
		return fmt.Errorf("python3 not found: %w", err)
	}
	if !supportedPythonVersion(string(out)) {
		return fmt.Errorf("unsupported Python version (need >= 3.9): %s", strings.TrimSpace(string(out)))
	}

	// Packages follow the Core major.minor version
	apiVer, nextMinor, err := coreMinorRange(viper.GetString("dhcore_version"))
	if err != nil {
		return err
	}

	uvExe := findUV()
	if uvExe != "" {
		log.Printf("uv found at %s, using uv for venv and package management", uvExe)
	}

	// Check if venv already exists and is valid
	pythonExe := filepath.Join(absPath, "bin", "python")
	venvExists := isValidVenv(absPath)

	if venvExists {
		log.Printf("Found existing venv at %s", absPath)
		if !overwrite && !promptYesNo(fmt.Sprintf("Newest patch version of digitalhub %v will be installed, continue? Y/n", apiVer)) {
			log.Println("Installation cancelled by user.")
			return nil
		}
	} else {
		log.Printf("Creating new venv at %s", absPath)
		if err := createVenv(absPath, venvName, uvExe); err != nil {
			return fmt.Errorf("failed to create venv: %w", err)
		}
	}

	// Ensure pip is available in the venv. Not needed when uv manages installation.
	if uvExe == "" {
		if err := ensurePip(pythonExe); err != nil {
			return fmt.Errorf("pip not available in venv: %w", err)
		}
	}

	// An existing venv is only reached with --overwrite or after the user agreed to get the
	// newest patch version, so its packages are always upgraded.
	upgrade := overwrite || venvExists

	// Build pip command
	// If --pre is passed, allow beta versions. Otherwise, require stable versions.
	var pipSpec string
	if includePre {
		pipSpec = ">=" + apiVer + ".0b0,<" + nextMinor
	} else {
		pipSpec = ">=" + apiVer + ".0,<" + nextMinor
	}

	// Install packages using uv (if available) or the venv's pip.
	for _, pkg := range packageList() {
		var cmd *exec.Cmd
		if uvExe != "" {
			uvArgs := []string{"pip", "install", "--python", pythonExe, pkg + pipSpec}
			if upgrade {
				uvArgs = append(uvArgs, "--upgrade")
			}
			if includePre {
				uvArgs = append(uvArgs, "--pre")
			}
			cmd = exec.Command(uvExe, uvArgs...)
		} else {
			pipArgs := []string{"-m", "pip", "install", pkg + pipSpec}
			if upgrade {
				pipArgs = append(pipArgs, "--upgrade")
			}
			if includePre {
				pipArgs = append(pipArgs, "--pre")
			}
			cmd = exec.Command(pythonExe, pipArgs...)
		}
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		log.Printf("Installing %s (in venv %s)...", pkg+pipSpec, absPath)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("pip install failed for %s: %w", pkg, err)
		}
	}

	log.Println("Installation complete.")
	log.Printf("To activate the venv, run: source %s/bin/activate", absPath)
	return nil
}

// isValidVenv checks if a directory contains a valid Python virtual environment
func isValidVenv(path string) bool {
	pythonExe := filepath.Join(path, "bin", "python")
	pyvenvCfg := filepath.Join(path, "pyvenv.cfg")

	// Check if python executable exists and pyvenv.cfg exists
	_, err1 := os.Stat(pythonExe)
	_, err2 := os.Stat(pyvenvCfg)

	return err1 == nil && err2 == nil
}

// createVenv creates a new Python virtual environment at the given path.
// If uvExe is non-empty, uv is used instead of python3 -m venv.
func createVenv(path string, name string, uvExe string) error {
	// Check if path already exists
	if info, err := os.Stat(path); err == nil {
		// Path exists - check if it's a valid venv
		if isValidVenv(path) {
			// Valid venv already exists, nothing to do
			return nil
		}
		// Path exists but is not a valid venv - this is an error
		if info.IsDir() {
			log.Printf("⚠  ERROR: Path %s already exists but is not a valid Python venv", path)
			log.Printf("Please remove or choose a different path.")
			return fmt.Errorf("path exists but is not a valid venv: %s", path)
		}
		// Path exists as a file, not a directory
		log.Printf("⚠  ERROR: Path %s exists but is a file, not a directory", path)
		return fmt.Errorf("path is not a directory: %s", path)
	}

	// Path doesn't exist - create the venv
	var stderr bytes.Buffer
	var cmd *exec.Cmd
	if uvExe != "" {
		// uv venv respects the active python3 via --python
		// --seed installs pip inside the venv so downstream pip commands still work
		cmd = exec.Command(uvExe, "venv", "--seed", "--python", "python3", "--prompt", name, path)
	} else {
		cmd = exec.Command("python3", "-m", "venv", "--prompt", name, path)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := stderr.String()
		if strings.Contains(msg, "No module named venv") || strings.Contains(msg, "ensurepip") {
			return fmt.Errorf("venv creation failed: the 'venv' module is not available.\n%s\nOriginal error: %s",
				venvInstallHint(), strings.TrimSpace(msg))
		}
		if msg != "" {
			return fmt.Errorf("venv creation failed: %s", strings.TrimSpace(msg))
		}
		return fmt.Errorf("venv creation failed: %w", err)
	}

	return nil
}

// findUV returns the path to the uv executable, or "" if uv is not on PATH.
func findUV() string {
	path, err := exec.LookPath("uv")
	if err != nil {
		return ""
	}
	return path
}

// ensurePip checks whether pip is available inside the venv and attempts to
// bootstrap it via ensurepip when it is not. This handles venvs created with
// --without-pip or environments where ensurepip was not bundled at venv
// creation time.
func ensurePip(pythonExe string) error {
	cmd := exec.Command(pythonExe, "-m", "pip", "--version")
	if err := cmd.Run(); err == nil {
		return nil // pip already available
	}

	log.Println("pip not found in venv, bootstrapping via ensurepip...")
	var stderr bytes.Buffer
	cmd = exec.Command(pythonExe, "-m", "ensurepip", "--upgrade")
	cmd.Stdout = os.Stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if strings.Contains(msg, "No module named ensurepip") {
			return fmt.Errorf("pip is missing and ensurepip is not available.\n%s\nOriginal error: %s",
				pipInstallHint(), msg)
		}
		return fmt.Errorf("failed to bootstrap pip: %s", msg)
	}
	log.Println("pip bootstrapped successfully.")
	return nil
}

func supportedPythonVersion(ver string) bool {
	ver = strings.TrimSpace(ver)
	if idx := strings.Index(ver, " "); idx >= 0 && len(ver) > idx+1 {
		ver = ver[idx+1:]
	}
	parts := strings.Split(ver, ".")
	if len(parts) < 2 {
		return false
	}
	maj, err := strconv.Atoi(parts[0])
	if err != nil || maj != 3 {
		return false
	}
	min, err := strconv.Atoi(parts[1])
	if err != nil || min < 9 {
		return false
	}
	return true
}

func promptYesNo(prompt string) bool {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println(prompt)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))
		if input == "y" || input == "" {
			return true
		}
		if input == "n" {
			return false
		}
		fmt.Print("Invalid input, please type Y or n: ")
	}
}

func packageList() []string {
	return []string{"digitalhub[full]", "digitalhub-runtime-python", "digitalhub-runtime-container", "digitalhub-runtime-modelserve"}
}

// venvInstallHint returns an OS-appropriate install hint for the venv module.
func venvInstallHint() string {
	if runtime.GOOS != "linux" {
		return "Install the 'venv' module for your Python distribution."
	}
	if isAlpine() {
		return "On Alpine, install it with: apk add python3"
	}
	return "On Debian/Ubuntu, install it with: sudo apt install python3-venv"
}

// pipInstallHint returns an OS-appropriate install hint for pip.
func pipInstallHint() string {
	if runtime.GOOS != "linux" {
		return "Install pip for your Python distribution."
	}
	if isAlpine() {
		return "On Alpine, install it with: apk add py3-pip"
	}
	return "On Debian/Ubuntu, install it with: sudo apt install python3-pip python3-venv"
}

// isAlpine detects whether we are running on Alpine Linux.
func isAlpine() bool {
	_, err := os.Stat("/etc/alpine-release")
	return err == nil
}

// coreMinorRange returns the Core major.minor version and the next minor version, which bound
// the package versions: "0.16.2" gives "0.16" and "0.17".
func coreMinorRange(coreVer string) (string, string, error) {
	coreVer = strings.TrimSpace(coreVer)
	if coreVer == "" {
		return "", "", errors.New("Core version unknown; register and select an environment first")
	}
	parts := strings.SplitN(coreVer, ".", 3)
	if len(parts) >= 2 {
		major, err1 := strconv.Atoi(parts[0])
		minor, err2 := strconv.Atoi(parts[1])
		if err1 == nil && err2 == nil {
			return fmt.Sprintf("%d.%d", major, minor), fmt.Sprintf("%d.%d", major, minor+1), nil
		}
	}
	return "", "", fmt.Errorf("unexpected Core version %q", coreVer)
}
