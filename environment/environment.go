// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

// Package environment is the active environment: the Core instance dhcli works with, as
// registered with `dhcli register` and selected with `dhcli use`, and the credentials to reach it.
package environment

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"

	"dhcli/handlers/utils"
	"dhcli/keys"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/core"
	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/files"
	"github.com/spf13/viper"
)

// ProjectVariable is the environment variable holding the default project.
const ProjectVariable = "PROJECT_NAME"

// Env is the active environment.
type Env struct {
	name        string
	proxy       string
	core        *core.Client
	endpoint    string
	accessToken string
	files       files.Config
	filesStore  string
	runID       string
}

// New returns an Env for the given configuration, without any check.
func New(coreCfg core.Config, filesCfg files.Config) (*Env, error) {
	c, err := core.New(coreCfg)
	if err != nil {
		return nil, err
	}
	return &Env{core: c, endpoint: coreCfg.Endpoint, accessToken: coreCfg.AccessToken, files: filesCfg}, nil
}

// Load returns the active environment, after checking it: the configuration Core publishes is
// refreshed when stale, the API level must be supported, and the credentials are validated
// (tokens are refreshed when needed).
func Load() (*Env, error) {
	if err := utils.CheckEndpoint(); err != nil {
		return nil, err
	}
	utils.CheckUpdateEnvironment()
	if err := checkAPILevel(keys.MinApiLevel, 0); err != nil {
		return nil, err
	}
	if err := utils.CheckCredentials(); err != nil {
		return nil, err
	}

	coreCfg := core.Config{
		Endpoint:   viper.GetString(keys.DhCoreEndpoint),
		APIVersion: viper.GetString(keys.DhCoreApiVersion),
		HTTPClient: utils.GetDebugHTTPClient(),
	}
	if token := viper.GetString(keys.DhCoreAccessToken); token != "" {
		coreCfg.AccessToken = token
	} else {
		coreCfg.Username = viper.GetString(keys.DhCoreUser)
		coreCfg.Password = viper.GetString(keys.DhCorePassword)
	}
	filesCfg := files.Config{
		AccessKey:    viper.GetString(keys.AwsAccessKeyId),
		SecretKey:    viper.GetString(keys.AwsSecretAccessKey),
		SessionToken: viper.GetString(keys.AwsSessionToken),
		Region:       viper.GetString("aws_region"),
		Endpoint:     viper.GetString("aws_endpoint_url"),
		HTTPClient:   utils.GetDebugHTTPClient(),
	}
	env, err := New(coreCfg, filesCfg)
	if err != nil {
		return nil, fmt.Errorf("environment %q: %w", viper.GetString(keys.CurrentEnvironment), err)
	}
	env.runID = viper.GetString("run_id")
	env.name = viper.GetString(keys.DhCoreName)
	env.proxy = viper.GetString(keys.DhCoreProxy)
	env.filesStore = viper.GetString(keys.DhCoreDefaultFilesStore)
	return env, nil
}

// Name returns the name Core gives itself, or its endpoint.
func (e *Env) Name() string {
	if e.name != "" {
		return e.name
	}
	return e.endpoint
}

// ProxyURL returns the URL of the proxy to the services runs expose, "" when not configured.
func (e *Env) ProxyURL() string { return e.proxy }

// Core returns the client for Core.
func (e *Env) Core() *core.Client { return e.core }

// Endpoint returns the base URL of Core.
func (e *Env) Endpoint() string { return e.endpoint }

// AccessToken returns the bearer token for Core, "" with basic or no authentication.
func (e *Env) AccessToken() string { return e.accessToken }

// Files returns the service for the stores, with the environment's credentials.
func (e *Env) Files(ctx context.Context) (*files.Service, error) {
	return files.New(ctx, e.files)
}

// DefaultFilesStore returns the URI of the store Core keeps files in by default, "" when Core does
// not tell.
func (e *Env) DefaultFilesStore() string { return e.filesStore }

// RunID returns the run dhcli is executing in, when it runs inside one (run_id), or "".
func (e *Env) RunID() string { return e.runID }

// SetRunID sets the run dhcli is executing in.
func (e *Env) SetRunID(id string) { e.runID = id }

// Project returns project when set, otherwise the default project (PROJECT_NAME).
func Project(project string) (string, error) {
	if project != "" {
		return project, nil
	}
	if p := os.Getenv(ProjectVariable); p != "" {
		return p, nil
	}
	return "", errors.New("project is required: use -p or set " + ProjectVariable)
}

// checkAPILevel fails when Core's API level is outside [min, max]; 0 means no bound.
func checkAPILevel(min, max int) error {
	raw := viper.GetString(keys.ApiLevelKey)
	if raw == "" {
		return errors.New("unable to check compatibility: the environment does not specify an API level")
	}
	level, err := strconv.Atoi(raw)
	if err != nil {
		return fmt.Errorf("API level %q is not an integer", raw)
	}
	if (min != 0 && level < min) || (max != 0 && level > max) {
		return fmt.Errorf("API level %d is not supported: dhcli requires at least %d", level, min)
	}
	return nil
}
