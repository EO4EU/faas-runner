package connections

import (
	"encoding/json"
	"eo4eu.eu/faas-runner/src/config"
	"eo4eu.eu/faas-runner/src/utils"
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
)

const (
	GATEWAY_S3_PATH = "s3"
)

type S3Client struct {
	Config *config.Config
}

func (client *S3Client) DownloadOne(src, dst string) error {
	client.Config.Logger.Info("Downloading \"%s\" to \"%s\"", src, dst)

	client.Config.EnsureParentExists(dst)
	file, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer file.Close()

	getURL := path.Join(GATEWAY_S3_PATH, "get", src)
	getResp, err := client.Config.HTTPClient.Get(getURL)
	if err != nil {
		return err
	}
	defer getResp.Body.Close()

	if getResp.StatusCode >= 300 {
		return errors.New(getResp.Status)
	}

	_, err = io.Copy(file, getResp.Body)
	return err
}

func (client *S3Client) Download(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	result := make([]config.PathSpec, 0, len(input))

	for _, pathSpec := range input {
		resp.AddEvent(utils.DOWNLOAD)

		src := pathSpec.Path
		dst := filepath.Join(client.Config.Event.Payload.InDir, src)
		if err := client.DownloadOne(src, dst); err != nil {
			client.Config.Logger.Warn(
				"Failed to download \"%s\" to \"%s\": %s", src, dst, err.Error())
			resp.AddError(utils.DOWNLOAD)
			continue
		}

		result = append(result, config.PathSpec{Path: dst, Meta: pathSpec.Meta})
	}

	if len(result) == 0 {
		return result, errors.New("Could not download any files")
	}

	return result, nil
}

type UploadResponse struct {
	Path string `json:"path"`
}

func (client *S3Client) UploadOne(resp *utils.Response, src, dst string) (string, error) {
	client.Config.Logger.Info("Uploading \"%s\" to \"%s\"", src, dst)
	resp.AddEvent(utils.UPLOAD)

	file, err := os.Open(src)
	if err != nil {
		client.Config.Logger.Warn(
			"Failed to create output file \"%s\": %s", dst, err.Error())
		resp.AddError(utils.UPLOAD)
		return "", err
	}
	defer file.Close()

	setURL := path.Join(GATEWAY_S3_PATH, "set", dst)
	setResp, err := client.Config.HTTPClient.Post(setURL, file)
	if err != nil {
		client.Config.Logger.Warn(
			"Failed to issue POST request to \"%s\": %s", setURL, err.Error())
		resp.AddError(utils.UPLOAD)
		return "", err
	}
	defer setResp.Body.Close()

	// Validation happens in the gateway, so we can only know a file is valid
	// after we have gotten the response
	if setResp.StatusCode == http.StatusUnsupportedMediaType {
		client.Config.Logger.Warn("File \"%s\" is of invalid type", src)
		resp.AddEventAndError(utils.VALIDATE)
		return "", errors.New("Invalid file type")
	} else if setResp.StatusCode >= 300 {
		client.Config.Logger.Warn("Upload failed: %s", setResp.Status)
		resp.AddError(utils.UPLOAD)
		return "", errors.New(setResp.Status)
	} else {
		// If the file was successfully uploaded, we assume it's valid
		// If it was not for other reasons, we assume the validation never took place
		// NOTE: We need this here in order to give a correct
		// "n/N files have invalid type" message to the user
		resp.AddEvent(utils.VALIDATE)
	}

	// The output filepath is not considered crucial enough to crash the upload over
	// (though it will likely make following components crash due to wrong metainfo)
	// Regardless, this should generally not fail
	respBytes, err := io.ReadAll(setResp.Body)
	if err != nil {
		client.Config.Logger.Warn("Failed to read upload response: %s", err.Error())
		return dst, nil
	}
	var response UploadResponse
	if err := json.Unmarshal(respBytes, &response); err != nil {
		client.Config.Logger.Warn("Failed to serialize upload response: %s", err.Error())
		return dst, nil
	}

	return response.Path, nil
}

func (client *S3Client) Upload(
	resp *utils.Response,
	input []config.PathSpec,
) ([]config.PathSpec, error) {
	result := make([]config.PathSpec, 0, len(input))

	for _, pathSpec := range input {
		src := pathSpec.Path
		dst, err := filepath.Rel(client.Config.Event.Payload.OutDir, src)
		if err != nil {
			client.Config.Logger.Warn("Failed to format filepath: %s", err.Error())
			resp.AddEventAndError(utils.UPLOAD)
			continue
		}

		// We do not log the error because UploadOne has enough logging
		if finalDst, err := client.UploadOne(resp, src, dst); err == nil {
			result = append(result, config.PathSpec{Path: finalDst, Meta: pathSpec.Meta})
		}
	}

	if len(result) == 0 {
		return result, errors.New("Could not upload any files")
	}

	return result, nil
}
