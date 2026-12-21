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
	"slices"
	"strconv"
	"strings"

	"dhcli/handlers/utils"
	"dhcli/keys"

	"github.com/spf13/viper"
)

// initVenv initializes a Python virtual environment at the given path
// and installs dependencies. If the path already contains a valid venv, it just installs
// dependencies. If not, it creates a new venv first, with the Python version requested or else
// one the Core supports, when the Core lists them. Overwrite updates packages in place without
// prompting when the venv already exists.
func initVenv(venvPath string, venvName string, python string, includePre bool, overwrite bool) error {
	// Normalize path
	absPath, err := filepath.Abs(venvPath)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	log.Printf("Using venv path: %s", absPath)

	// A config saved before the Core published these keys is refreshed once.
	utils.EnsureEnvironmentKeys(keys.DhCoreVersion, keys.PythonVersions)
	supported := utils.SplitCSV(viper.GetString(keys.PythonVersions))

	// Packages follow the Core major.minor version
	apiVer, nextMinor, err := coreMinorRange(viper.GetString(keys.DhCoreVersion))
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
		if err := checkVenvPython(pythonVersion(pythonExe), python, supported); err != nil {
			return err
		}
		if !overwrite && !promptYesNo(fmt.Sprintf("Newest patch version of digitalhub %v will be installed, continue? Y/n", apiVer)) {
			log.Println("Installation cancelled by user.")
			return nil
		}
	} else {
		local := pythonVersion("python3")
		interpreter, err := selectPython(supported, python, local, uvExe != "", onPath)
		if err == nil && uvExe == "" {
			err = checkVenvModule(interpreter)
		}
		// Offer uv only when it would create the venv.
		if _, withUV := selectPython(supported, python, local, true, onPath); err != nil && uvExe == "" && withUV == nil {
			if uvExe, err = offerUV(err); err == nil {
				interpreter, err = selectPython(supported, python, local, true, onPath)
			}
		}
		if err != nil {
			return err
		}
		log.Printf("Creating new venv at %s with %s", absPath, interpreter)
		if err := createVenv(absPath, venvName, uvExe, interpreter); err != nil {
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
			cmd = uvCommand(uvExe, uvArgs...)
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

// createVenv creates a new Python virtual environment at the given path with the given
// interpreter: a version request for uv when uvExe is non-empty, else an executable run with -m venv.
func createVenv(path string, name string, uvExe string, interpreter string) error {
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
		// uv uses a matching installed Python, or downloads one for a version request (X.Y).
		// An interpreter on PATH goes by its path: uv reads a bare "python3" as any Python 3 and
		// prefers its own managed ones.
		if strings.HasPrefix(interpreter, "python") {
			if resolved, err := exec.LookPath(interpreter); err == nil {
				interpreter = resolved
			}
		}
		// --seed installs pip inside the venv so downstream pip commands still work
		cmd = uvCommand(uvExe, "venv", "--seed", "--python", interpreter, "--prompt", name, path)
	} else {
		cmd = exec.Command(interpreter, "-m", "venv", "--prompt", name, path)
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

// minPythonMinor is the lowest Python 3 minor version accepted when the Core does not list the
// versions it supports.
const minPythonMinor = 9

// selectPython returns the interpreter for a new venv: a version for uv, else an executable.
// supported lists the Python versions the Core supports, if it publishes them; requested is
// --python; local is the version of python3 on PATH ("" if none); onPath reports whether an
// executable is on PATH. A supported python3 is preferred; else uv gets the highest supported
// version, which it downloads if needed, or the highest supported python3.X on PATH is used.
func selectPython(supported []string, requested, local string, uv bool, onPath func(string) bool) (string, error) {
	if requested != "" {
		if len(supported) > 0 && !slices.Contains(supported, requested) {
			return "", fmt.Errorf("Python %s is not supported by the Core; supported: %s", requested, strings.Join(supported, ", "))
		}
		switch {
		case uv:
			return requested, nil
		case local == requested:
			return "python3", nil
		case onPath("python" + requested):
			return "python" + requested, nil
		}
		return "", fmt.Errorf("python%s not found; install it, or install uv to download it", requested)
	}
	if len(supported) == 0 {
		if local == "" {
			return "", errors.New("python3 not found")
		}
		if _, minor, ok := parsePythonVersion(local); !ok || minor < minPythonMinor {
			return "", fmt.Errorf("unsupported Python version %s (need >= 3.%d)", local, minPythonMinor)
		}
		return "python3", nil
	}
	if slices.Contains(supported, local) {
		return "python3", nil
	}
	byNewest := slices.Clone(supported)
	slices.SortFunc(byNewest, func(a, b string) int {
		_, ma, _ := parsePythonVersion(a)
		_, mb, _ := parsePythonVersion(b)
		return mb - ma
	})
	if uv {
		return byNewest[0], nil
	}
	for _, v := range byNewest {
		if onPath("python" + v) {
			return "python" + v, nil
		}
	}
	found := "no python3"
	if local != "" {
		found = "python3 is " + local
	}
	return "", fmt.Errorf("no supported Python found (%s; the Core supports %s); install one of them, or install uv to download it",
		found, strings.Join(supported, ", "))
}

// checkVenvPython checks the Python version of an existing venv, if known: it must be the
// requested one, and a version the Core does not list only gets a warning.
func checkVenvPython(version, requested string, supported []string) error {
	if version == "" {
		return nil
	}
	if requested != "" && version != requested {
		return fmt.Errorf("the existing venv uses Python %s, not %s: remove it or choose another path", version, requested)
	}
	if len(supported) > 0 && !slices.Contains(supported, version) {
		log.Printf("⚠  The existing venv uses Python %s, which the Core does not support (supported: %s); runs on the platform may behave differently.",
			version, strings.Join(supported, ", "))
	}
	return nil
}

// pythonVersion returns the major.minor version of a Python executable, or "" if it cannot be run.
func pythonVersion(exe string) string {
	out, err := exec.Command(exe, "--version").Output()
	if err != nil {
		return ""
	}
	// "Python 3.12.1"
	fields := strings.Fields(string(out))
	if len(fields) < 2 {
		return ""
	}
	major, minor, ok := parsePythonVersion(fields[1])
	if !ok {
		return ""
	}
	return fmt.Sprintf("%d.%d", major, minor)
}

// parsePythonVersion parses the major and minor numbers of a version such as 3.12 or 3.12.1.
func parsePythonVersion(v string) (int, int, bool) {
	parts := strings.SplitN(v, ".", 3)
	if len(parts) < 2 {
		return 0, 0, false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	return major, minor, err1 == nil && err2 == nil
}

// checkVenvModule checks that a Python executable can create a venv with pip, which some
// distributions ship separately.
func checkVenvModule(interpreter string) error {
	if err := exec.Command(interpreter, "-c", "import venv, ensurepip").Run(); err != nil {
		return fmt.Errorf("%s cannot create a venv: the venv module is not available. %s", interpreter, venvInstallHint())
	}
	return nil
}

// onPath reports whether an executable is on PATH.
func onPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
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
