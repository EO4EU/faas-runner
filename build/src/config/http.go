package config

import (
	"bytes"
	"eo4eu.eu/faas-runner/src/utils"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// HTTP client which includes authorization and retries
type HTTPClient struct {
	Client *http.Client
	Config *Config
}

func NewHTTPClientFromConfig(cfg *Config) *HTTPClient {
	return &HTTPClient{
		Client: &http.Client{},
		Config: cfg,
	}
}

func (client *HTTPClient) FullURL(url string) string {
	return fmt.Sprintf("%s/%s", client.Config.Event.GatewayURL, url)
}

func (client *HTTPClient) Do(req *http.Request) (*http.Response, error) {
	// Setting the necessary auth header; this is an extra layer of
	// security, making it harder for the user's code to directly
	// access the FaaS-Gateway (though it should not be a huge issue
	// even if they can get past this)
	req.Header.Set("Authorization", client.Config.Token)

	intervalDuration := time.Duration(client.Config.Event.HTTPInterval)
	var lastErr error
	for idx := 0; idx < client.Config.Event.HTTPRetries; idx += 1 {
		response, err := client.Client.Do(req)
		if err != nil {
			lastErr = err
		} else {
			return response, nil
		}

		time.Sleep(intervalDuration * time.Second)
	}

	return nil, errors.New(fmt.Sprintf(
		"Failed to issue request after %d attempts: %s",
		client.Config.Event.HTTPRetries,
		lastErr.Error()))
}

func (client *HTTPClient) Post(url string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(
		"POST",
		client.FullURL(url),
		body)
	if err != nil {
		return nil, err
	}

	return client.Do(req)
}

func (client *HTTPClient) Get(url string) (*http.Response, error) {
	req, err := http.NewRequest(
		"GET",
		client.FullURL(url),
		bytes.NewBuffer([]byte{}))
	if err != nil {
		return nil, err
	}

	return client.Do(req)
}

func (client *HTTPClient) PostBytes(url string, body []byte) (*http.Response, error) {
	return client.Post(url, bytes.NewBuffer(body))
}

func (client *HTTPClient) PostEmpty(url string) (*http.Response, error) {
	return client.Post(url, bytes.NewBuffer([]byte{}))
}

func (client *HTTPClient) Wrap(response *http.Response, err error) error {
	if err != nil {
		return err
	}
	if response.StatusCode >= 300 {
		return errors.New(response.Status)
	}
	return nil
}

type HTTPLogSink struct {
	Client    *HTTPClient
	URL       string
	BatchSize int
	Formatter utils.LogFormatter
	Records   [][]byte
}

func NewHTTPLogSinkFromConfig(cfg *Config) *HTTPLogSink {
	return &HTTPLogSink{
		Client:    cfg.HTTPClient,
		URL:       "msg/log",
		BatchSize: cfg.Event.LoggingBatchSize,
		Formatter: utils.NewJSONLogFormatter(cfg.Event.LoggingTimeFormat),
		Records:   make([][]byte, 0),
	}
}

func (sink *HTTPLogSink) WriteLogs() error {
	reqBytes := bytes.Join(sink.Records, []byte("\n"))
	c := sink.Client
	if err := c.Wrap(c.PostBytes(sink.URL, reqBytes)); err != nil {
		return err
	}

	sink.Records = sink.Records[:0]
	return nil
}

// We use this method directly when the runner is done
func (sink *HTTPLogSink) Flush() {
	sink.WriteLogs()
}

func (sink *HTTPLogSink) Consume(record *utils.LogRecord) {
	recordBytes, err := sink.Formatter.Format(record)
	if err != nil {
		return
	}

	sink.Records = append(sink.Records, recordBytes)

	// We only send logs in batches of N
	if len(sink.Records) < sink.BatchSize {
		return
	}

	sink.Flush()
}
