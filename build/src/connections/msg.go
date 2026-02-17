package connections

import (
	"eo4eu.eu/faas-runner/src/config"
	"errors"
	"fmt"
	"net/http"
)

type MsgClient struct {
	Config *config.Config
}

func (client *MsgClient) Wrap(response *http.Response, err error) error {
	if err != nil {
		return err
	}
	if response.StatusCode >= 300 {
		return errors.New(response.Status)
	}
	return nil
}

func (client *MsgClient) Ping() error {
	url := fmt.Sprintf("msg/ping/%d", client.Config.Event.BatchID)
	c := client.Config.HTTPClient
	return c.Wrap(c.PostEmpty(url))
}

func (client *MsgClient) Log(recordBytes []byte) error {
	url := "msg/log"
	c := client.Config.HTTPClient
	return c.Wrap(c.PostBytes(url, recordBytes))
}

func (client *MsgClient) End(responseBytes []byte) error {
	url := fmt.Sprintf("msg/end/%d", client.Config.Event.BatchID)
	c := client.Config.HTTPClient
	return c.Wrap(c.PostBytes(url, responseBytes))
}
