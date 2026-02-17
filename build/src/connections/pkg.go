package connections

import (
	"encoding/json"
	"eo4eu.eu/faas-runner/src/config"
	"eo4eu.eu/faas-runner/src/utils"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"
)

const (
	GATEWAY_PKG_PATH = "pkg"
)

type PkgInstaller interface {
	Install(filePath string) error
	Format(filePath string) string // For showing to the user
}

type PkgClient struct {
	Config    *config.Config
	Installer PkgInstaller
}

type PkgListResponse struct {
	Succeeded []string `json:"succeeded"`
	Failed    []string `json:"failed"`
	Files     []string `json:"files"`
}

func (client *PkgClient) GetWithRetries(url string, name string) (*http.Response, error) {
	for i := 0; i < client.Config.Static.GatewayMaxAttempts; i += 1 {
		resp, err := client.Config.HTTPClient.Get(url)
		if err != nil {
			client.Config.Logger.Warn(
				"Failed to issue GET to \"%s\": %s", url, err.Error())
			continue
		}

		if resp.StatusCode == http.StatusAccepted {
			client.Config.Logger.Info(
				"Gateway is processing \"%s\" request, will retry in %d seconds",
				name,
				client.Config.Static.GatewayTimeoutSecs)
		} else {
			return resp, nil
		}

		resp.Body.Close()
		time.Sleep(time.Duration(client.Config.Static.GatewayTimeoutSecs) * time.Second)
	}

	return nil, errors.New(fmt.Sprintf(
		"Failed to complete \"%s\" request after %d attempts",
		name,
		client.Config.Static.GatewayMaxAttempts))
}

func (client *PkgClient) List(resp *utils.Response) ([]string, error) {
	client.Config.Logger.Info("Getting list of packages to download...")

	listURL := path.Join(GATEWAY_PKG_PATH, "list")
	listResp, err := client.GetWithRetries(listURL, "list")
	if err != nil {
		return []string{}, err
	}

	if listResp.StatusCode != http.StatusOK {
		return []string{}, errors.New(listResp.Status)
	}

	respBytes, err := io.ReadAll(listResp.Body)
	if err != nil {
		return []string{}, err
	}

	var jsonResp PkgListResponse
	if err := json.Unmarshal(respBytes, &jsonResp); err != nil {
		return []string{}, errors.New(fmt.Sprintf(
			"Failed to serialize \"%s\" to JSON: %s",
			string(respBytes), err.Error()))
	}

	if len(jsonResp.Failed) > 0 {
		resp.AddFailedLibs(jsonResp.Failed)
		return jsonResp.Files, errors.New("Failed to install all libraries")
	}

	return jsonResp.Files, nil
}

func (client *PkgClient) InstallOne(pkgFile string) error {
	getURL := path.Join(GATEWAY_PKG_PATH, "get", pkgFile)
	filePath := filepath.Join(client.Config.Static.PkgDir, pkgFile)
	client.Config.Logger.Info("Downloading \"%s\" to \"%s\"", getURL, filePath)

	file, err := os.Create(filePath)
	if err != nil {
		return errors.New(fmt.Sprintf("Failed to create destination file: %s", err.Error()))
	}
	defer file.Close()

	getResp, err := client.GetWithRetries(getURL, "install")
	if err != nil {
		return err
	}
	defer getResp.Body.Close()

	if getResp.StatusCode >= 300 {
		return errors.New(getResp.Status)
	}

	if _, err := io.Copy(file, getResp.Body); err != nil {
		return err
	}

	return client.Installer.Install(filePath)
}

func (client *PkgClient) Install(resp *utils.Response) error {
	resp.AddEvent(utils.INSTALL)
	pkgFiles, err := client.List(resp)
	if err != nil {
		resp.AddError(utils.INSTALL)
		return errors.New(fmt.Sprintf(
			"Failed to get which libraries should be installed: %s", err.Error()))
	}

	for _, pkgFile := range pkgFiles {
		client.Config.Logger.Info("Installing \"%s\"...", pkgFile)
		if err := client.InstallOne(pkgFile); err != nil {
			client.Config.Logger.Warn(
				"Failed to install \"%s\": %s", pkgFile, err.Error())
			resp.AddFailedLib(client.Installer.Format(pkgFile))
		}
	}

	// If even one package fails to install, the entire installation
	// is considered failed. I could have made the previous loop end
	// on the first failure, but I thought it better to give the user
	// info on all the packages that failed to install
	if len(resp.FailedLibs) > 0 {
		resp.AddError(utils.INSTALL)
		return errors.New("Failed to install all libraries")
	}

	return nil
}
