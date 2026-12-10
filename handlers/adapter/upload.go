// SPDX-FileCopyrightText: © 2025 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package adapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/services/transfer"

	"github.com/scc-digitalhub/digitalhub-cli-sdk/sdk/config"

	"dhcli/handlers/utils"
	"dhcli/keys"

	"github.com/spf13/viper"
)

func UploadHandler(env string, input string, project string, resource string, id string, name string, verbose bool, add bool, overwrite bool) error {

	utils.CheckUpdateEnvironment()
	utils.CheckApiLevel(keys.ApiLevelKey, keys.LoginMin, keys.LoginMax)
	if err := utils.CheckCredentials(); err != nil {
		return err
	}

	if input == "" {
		return errors.New("missing required input file or directory")
	}

	endpoint := utils.TranslateEndpoint(resource)
	if endpoint != "projects" && project == "" {
		return errors.New("project is mandatory for non-project resources")
	}

	// Traduzione viper -> sdk.Config (retro-compat)
	cfg := config.Config{
		Core: config.CoreConfig{
			BaseURL:     viper.GetString(keys.DhCoreEndpoint),
			APIVersion:  viper.GetString(keys.DhCoreApiVersion),
			AccessToken: viper.GetString(keys.DhCoreAccessToken),
		},
		S3: config.S3Config{
			AccessKey:   viper.GetString("aws_access_key_id"),
			SecretKey:   viper.GetString("aws_secret_access_key"),
			AccessToken: viper.GetString("aws_session_token"),
			Region:      viper.GetString("aws_region"),
			EndpointURL: viper.GetString("aws_endpoint_url"),
		},
		HTTPClient: utils.GetDebugHTTPClient(),
	}

	// bucket override da viper, "datalake" di default.
	bucket := viper.GetString("s3_bucket")
	if bucket == "" {
		bucket = "datalake"
	}

	svc, err := transfer.NewTransferService(context.Background(), cfg)
	if err != nil {
		return fmt.Errorf("sdk init failed: %w", err)
	}

	_, err = svc.Upload(context.Background(), endpoint, transfer.UploadRequest{
		Project:   project,
		Resource:  resource,
		ID:        id,
		Name:      name,
		Input:     input,
		Verbose:   verbose,
		Bucket:    bucket,
		Add:       add,
		Overwrite: overwrite,
	})
	switch {
	case errors.Is(err, transfer.ErrAddRequired):
		return fmt.Errorf("%w: use --add to add files to its folder", err)
	case errors.Is(err, transfer.ErrFilesExist):
		return fmt.Errorf("%w; use --overwrite to replace them", err)
	case errors.Is(err, transfer.ErrAddNotSupported):
		return fmt.Errorf("%w: upgrade Core to add files to READY entities", err)
	case err != nil:
		return err
	}

	return nil
}
