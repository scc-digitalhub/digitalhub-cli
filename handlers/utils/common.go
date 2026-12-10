// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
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

func LoadIni(createOnMissing bool) *ini.File {
	cfg, err := ini.Load(GetIniPath())
	if err != nil {
		// Only a missing file may be replaced; an unreadable one would lose every environment.
		if !createOnMissing || !os.IsNotExist(err) {
			logger.Error(fmt.Sprintf("Failed to read ini file: %v", err))
			os.Exit(1)
		}
		return ini.Empty()
	}
	return cfg
}

func SaveIni(cfg *ini.File) {
	if err := cfg.SaveTo(GetIniPath()); err != nil {
		logger.Error(fmt.Sprintf("Failed to update ini file: %v", err))
		os.Exit(1)
	}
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

func CheckApiLevel(apiLevelKey string, min, max int) {
	logger.Info(fmt.Sprintf("Checking API level for %v command...", viper.GetString(apiLevelKey)))

	apiLevelStr := viper.GetString(apiLevelKey)
	if apiLevelStr == "" {
		logger.Error("Unable to check compatibility, environment does not specify API level.")
		os.Exit(1)
	}

	apiLevel, err := strconv.Atoi(apiLevelStr)
	if err != nil {
		logger.Error(fmt.Sprintf("API level %v is not an integer.", apiLevelStr))
		os.Exit(1)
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
		logger.Error(fmt.Sprintf("API level %v is not within the supported interval: %v", apiLevel, interval))
		os.Exit(1)
	}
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
