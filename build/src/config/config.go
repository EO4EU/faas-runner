package config

import (
	"bytes"
	"encoding/json"
	"eo4eu.eu/faas-runner/src/utils"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type PathSpec struct {
	Path string           `json:"path"`
	Meta (map[string]any) `json:"meta"`
}

type PayloadConfig struct {
	Function []byte `json:"function"`
	OutDir   string `json:"output_dir"`
	InDir    string `json:"input_dir"`
}

type Event struct {
	FuncID            string        `json:"func_id"`
	BatchID           int64         `json:"batch_id"`
	BatchNum          int           `json:"batch_num"`
	GatewayURL        string        `json:"gateway_url"`
	Payload           PayloadConfig `json:"payload"`
	Files             [][]PathSpec  `json:"files"`
	HTTPRetries       int           `json:"http_retries"`
	HTTPInterval      int           `json:"http_interval"`
	LoggingRetries    int           `json:"logging_retries"`
	LoggingBatchSize  int           `json:"logging_batch_size"`
	LoggingTimeFormat string        `json:"logging_time_format"`
}

type EventWrapper struct {
	Data Event `json:"data"`
}

type Config struct {
	Static        Manifest
	Event         Event
	Token         string
	HTTPClient    *HTTPClient
	loggerFactory *utils.LoggerFactory
	Logger        *utils.Logger
	LogSender     *HTTPLogSink
}

func (config *Config) DefaultLogSink() utils.LogSink {
	defaultSink := utils.NewRawLogSink().AddWriter(os.Stderr)
	formatter := utils.DefaultConsoleLogFormatter()
	formatter.TimeFormat = config.Event.LoggingTimeFormat
	if formatter.TimeFormat == "" {
		formatter.TimeFormat = "2006-01-02T15:04:05.000000"
	}
	defaultSink.SetFormatter(formatter)
	return defaultSink
}

func (config *Config) NewLogger() *utils.Logger {
	return config.loggerFactory.NewLogger(
		config.Event.FuncID,
		fmt.Sprintf("Runner %d", config.Event.BatchNum))
}

func (config *Config) InitLogger() {
	defaultSink := config.DefaultLogSink()
	config.loggerFactory = utils.NewLoggerFactory().AddSink(defaultSink)
	config.Logger = config.loggerFactory.NewLogger("", "Runner ?")
}

func GetInitialConfig() *Config {
	var result Config
	result.Static = GetManifest()
	result.InitLogger()

	return &result
}

func (config *Config) UpdateHTTPClient() {
	config.HTTPClient = NewHTTPClientFromConfig(config)
}

func (config *Config) UpdateLogger() {
	httpSink := NewHTTPLogSinkFromConfig(config)
	config.LogSender = httpSink
	config.loggerFactory.AddSink(httpSink)
	config.Logger = config.NewLogger()
}

func (config *Config) UpdateEvent() error {
	eventBytes, err := os.ReadFile(config.Static.GetEventPath())
	if err != nil {
		return err
	}

	var eventWrapper EventWrapper
	if err := json.Unmarshal(eventBytes, &eventWrapper); err != nil {
		return err
	}

	config.Event = eventWrapper.Data
	config.Event.Payload.InDir = filepath.Join(
		config.Static.RunDir, config.Event.Payload.InDir)
	config.Event.Payload.OutDir = filepath.Join(
		config.Static.RunDir, config.Event.Payload.OutDir)
	return nil
}

func (config *Config) UpdateToken() error {
	buffer := bytes.NewBuffer(make([]byte, 0, 65))
	runner := utils.NewRunner(
		config.Static.RunDir,
		utils.InheritEnv([]string{"PATH", "LANG", "PYTHON_VERSION"}...),
		[]string{},
		buffer,
		os.Stderr,
		config.Logger,
	).AsUser("root")

	// We are explicitly allowed to to this without a root password, but
	// the user running the script isn't! Refer to build/build/doas.conf
	if err := runner.Run("/usr/bin/cat", "/secret/token"); err != nil {
		return err
	}

	// Otherwise, the secret would have to be in the buffer
	config.Token = string(buffer.Bytes())
	return nil
}

func (config *Config) Update() error {
	if err := config.UpdateEvent(); err != nil {
		return errors.New(fmt.Sprintf(
			"Failed to read event: %s", err.Error()))
	}

	if err := config.UpdateToken(); err != nil {
		return errors.New(fmt.Sprintf(
			"Failed to read communications token: %s", err.Error()))
	}

	config.UpdateHTTPClient()

	config.UpdateLogger()

	return nil
}

func (config *Config) EnsureDirExists(path string) error {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return nil
	}

	runner := utils.NewConsoleRunner(
		config.Static.RunDir,
		utils.InheritEnv([]string{"PATH", "LANG", "PYTHON_VERSION"}...),
		[]string{},
		config.Logger,
	).AsUser(config.Static.UserName)

	return runner.Run("mkdir", "-p", path)
}

func (config *Config) EnsureParentExists(path string) error {
	return config.EnsureDirExists(filepath.Dir(path))
}
