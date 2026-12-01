// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package utils

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"reflect"
	"slices"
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

func TranslateFormat(format string) string {
	switch strings.ToLower(format) {
	case "json":
		return "json"
	case "yaml", "yml":
		return "yaml"
	default:
		return "short"
	}
}

func TranslateEndpoint(resource string) string {
	for key, val := range keys.Resources {
		if key == resource || slices.Contains(val, resource) {
			return key
		}
	}
	logger.Error(fmt.Sprintf("Resource '%v' is not supported.", resource))
	os.Exit(1)
	return ""
}

func GetFirstIfList(m map[string]interface{}) (map[string]interface{}, error) {
	if content, ok := m["content"]; ok && reflect.ValueOf(content).Kind() == reflect.Slice {
		contentSlice := content.([]interface{})
		if len(contentSlice) >= 1 {
			return contentSlice[0].(map[string]interface{}), nil
		}
		return nil, errors.New("resource not found")
	}
	return m, nil
}

func WaitForConfirmation(msg string) {
	for {
		buf := bufio.NewReader(os.Stdin)
		log.Printf("%s", msg)
		userInput, err := buf.ReadBytes('\n')
		if err != nil {
			log.Printf("Error in reading user input: %v\n", err)
			os.Exit(1)
		}
		yn := strings.TrimSpace(string(userInput))
		switch strings.ToLower(yn) {
		case "y", "":
			return
		case "n":
			log.Println("Cancelling.")
			os.Exit(0)
		default:
			log.Println("Invalid input, must be y or n")
		}
	}
}

func PrintCommentForYaml(args ...string) {
	// fmt.Printf("# Generated on: %v\n", time.Now().Round(0))
	// fmt.Printf("#   from environment: %v (core version %v)\n", viper.GetString(keys.DhCoreName), viper.GetString("dhcore_version"))
	// fmt.Printf("#   found at: %v\n", viper.GetString(keys.DhCoreEndpoint))
	var parts []string
	for _, s := range args {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) > 0 {
		fmt.Printf("#   with parameters: %v\n", strings.Join(parts, " "))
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

func PrintResponseState(resp []byte) error {
	var m map[string]interface{}
	if err := json.Unmarshal(resp, &m); err != nil {
		return err
	}
	if status, ok := m["status"].(map[string]interface{}); ok {
		if state, ok := status["state"].(string); ok {
			logger.Success(fmt.Sprintf("Core response successful, new state: %v", state))
			return nil
		}
	}
	logger.Warn("Core response successful, but unable to confirm new state.")
	return nil
}

func PrettyJSON(b []byte) string {
	var out bytes.Buffer
	if err := json.Indent(&out, b, "", "  "); err != nil {
		return string(b) // fallback non indentato
	}
	return out.String()
}

// ResolveProject returns the project identifier, falling back to env var if empty
func ResolveProject(project string) string {
	if project != "" {
		return project
	}
	return os.Getenv("PROJECT_NAME")
}
