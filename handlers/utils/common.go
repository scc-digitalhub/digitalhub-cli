// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"dhcli/keys"

	"github.com/spf13/viper"
	"gopkg.in/ini.v1"
)

var logger = GetGlobalLogger()

func GetIniPath() string {
	// Check if DH_CONFIG environment variable is set
	if configPath := os.Getenv("DH_CONFIG"); configPath != "" {
		return configPath
	}

	// Check if ini file exists in current working directory
	if cwd, err := os.Getwd(); err == nil {
		cwdIniPath := cwd + string(os.PathSeparator) + keys.IniName
		if _, err := os.Stat(cwdIniPath); err == nil {
			return cwdIniPath
		}
	}

	// Fall back to default path in home directory
	iniPath, err := os.UserHomeDir()
	if err != nil {
		iniPath = "."
	}
	return iniPath + string(os.PathSeparator) + keys.IniName
}

// LoadIni reads the ini file. With createOnMissing a missing file gives an empty configuration;
// a file that cannot be read is always an error, as replacing it would lose every environment.
func LoadIni(createOnMissing bool) (*ini.File, error) {
	cfg, err := ini.Load(GetIniPath())
	if err != nil {
		if createOnMissing && os.IsNotExist(err) {
			return ini.Empty(), nil
		}
		return nil, fmt.Errorf("read ini file: %w", err)
	}
	return cfg, nil
}

// SaveIni writes the ini file.
func SaveIni(cfg *ini.File) error {
	if err := WriteIni(cfg, GetIniPath()); err != nil {
		return fmt.Errorf("update ini file: %w", err)
	}
	return nil
}

// WriteIni writes cfg to path atomically: to a temporary file in the same directory, then
// renamed over path, so another dhcli process never reads a half-written file. An existing
// file keeps its permissions; a new one is readable by its owner only. A symbolic link is
// followed, and the file it points to is replaced.
func WriteIni(cfg *ini.File, path string) error {
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // after the rename, there is nothing left to remove
	if info, err := os.Stat(path); err == nil {
		if err := tmp.Chmod(info.Mode().Perm()); err != nil {
			tmp.Close()
			return err
		}
	}
	if _, err := cfg.WriteTo(tmp); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func ReflectValue(v interface{}) string {
	f := reflect.ValueOf(v)
	switch f.Kind() {
	case reflect.String:
		return f.String()
	case reflect.Int, reflect.Int64:
		return fmt.Sprint(f.Int())
	case reflect.Uint, reflect.Uint64:
		return fmt.Sprint(f.Uint())
	case reflect.Float64:
		return fmt.Sprint(f.Float())
	case reflect.Bool:
		return fmt.Sprint(f.Bool())
	case reflect.Slice:
		var s []string
		for _, el := range f.Interface().([]interface{}) {
			if reflect.ValueOf(el).Kind() == reflect.String {
				s = append(s, el.(string))
			}
		}
		return strings.Join(s, ",")
	default:
		// time.Time and others handled as string/JSON upstream
		return ""
	}
}

// CheckEndpoint returns an error when the environment names no Core endpoint: neither the ini
// file nor the environment variables give one.
func CheckEndpoint() error {
	if viper.GetString(keys.DhCoreEndpoint) != "" {
		return nil
	}
	env := viper.GetString(keys.CurrentEnvironment)
	if env == "" {
		env = "default"
	}
	return fmt.Errorf("no Core endpoint for environment %q: run 'dhcli register <endpoint>', or set DHCORE_ENDPOINT", env)
}

// CheckApiLevel returns an error when the environment's API level is missing, or outside
// [min, max]; 0 means no bound.
func CheckApiLevel(apiLevelKey string, min, max int) error {
	logger.Info(fmt.Sprintf("Checking API level for %v command...", viper.GetString(apiLevelKey)))

	apiLevelStr := viper.GetString(apiLevelKey)
	if apiLevelStr == "" {
		return errors.New("unable to check compatibility: the environment does not specify an API level")
	}

	apiLevel, err := strconv.Atoi(apiLevelStr)
	if err != nil {
		return fmt.Errorf("API level %v is not an integer", apiLevelStr)
	}

	inRange := true
	if min != 0 && apiLevel < min {
		inRange = false
	}
	if max != 0 && apiLevel > max {
		inRange = false
	}
	if !inRange {
		interval := "level"
		if min != 0 {
			interval = fmt.Sprintf("%v <= %s", min, interval)
		}
		if max != 0 {
			interval = fmt.Sprintf("%s <= %v", interval, max)
		}
		return fmt.Errorf("API level %v is not within the supported interval: %v", apiLevel, interval)
	}
	return nil
}

func GetStringValue(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func FetchConfig(configURL string) (map[string]interface{}, error) {
	// Use debug HTTP client if available, otherwise use default
	client := GetDebugHTTPClient()
	if client == nil {
		client = &http.Client{}
	}

	resp, err := client.Get(configURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("core returned a non-200 status code: %v", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var config map[string]interface{}
	if err := json.Unmarshal(body, &config); err != nil {
		return nil, err
	}
	return config, nil
}

// Version is the dhcli version, set at startup; empty in a development build.
var Version string

// UserAgent is the User-Agent dhcli sends where a protocol asks for one: dhcli/<version>.
func UserAgent() string {
	if Version == "" {
		return "dhcli/dev"
	}
	return "dhcli/" + Version
}
