package config

import (
	_ "embed"
	"encoding/json"
	"os"
	"path/filepath"
)

//go:embed manifest.json
var manifestBytes []byte

type Manifest struct {
	Name               string `json:"name"`
	Version            string `json:"version"`
	UserName           string `json:"username"`
	EventName          string `json:"event_name"`
	EventPathVariable  string `json:"event_path_variable"`
	DefaultEventPath   string `json:"default_event_path"`
	RunDir             string `json:"run_dir"`
	PkgDir             string `json:"pkg_dir"`
	GatewayMaxAttempts int    `json:"gateway_max_attempts"`
	GatewayTimeoutSecs int    `json:"gateway_timeout_secs"`
}

func GetDefaultManifest() Manifest {
	return Manifest{
		Name:               "FaaS-Runner",
		Version:            "???",
		UserName:           "user",
		EventName:          "event",
		EventPathVariable:  "K_EVENT_PATH",
		DefaultEventPath:   "/config",
		RunDir:             "/home/user/run",
		PkgDir:             "/home/app/pkg",
		GatewayMaxAttempts: 240, // Corresponding to
		GatewayTimeoutSecs: 5,   // 20 minutes (maybe increase?)
	}
}

func (manifest *Manifest) GetEventPath() string {
	eventDirectory := manifest.DefaultEventPath
	if eventPath, ok := os.LookupEnv(manifest.EventPathVariable); ok {
		eventDirectory = eventPath
	}

	return filepath.Join(eventDirectory, manifest.EventName)
}

func GetManifest() Manifest {
	var result Manifest
	if err := json.Unmarshal(manifestBytes, &result); err == nil {
		return result
	}
	return GetDefaultManifest()
}
