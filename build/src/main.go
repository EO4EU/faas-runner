package main

import (
	"eo4eu.eu/faas-runner/src/actions"
	"eo4eu.eu/faas-runner/src/config"
	"eo4eu.eu/faas-runner/src/connections"
	"eo4eu.eu/faas-runner/src/utils"
	"fmt"
	"os"
)

func Finish(cfg *config.Config, resp *utils.Response, msgClient *connections.MsgClient) {
	respBytes, err := resp.ToJSON()
	if err != nil {
		cfg.Logger.Warn("Failed to serialize response as JSON: %s", err.Error())
		respBytes = utils.DefaultResponseBytes()
	}
	if err := msgClient.End(respBytes); err != nil {
		cfg.Logger.Crit("Failed to send response: %s", err.Error())
	}
	cfg.LogSender.Flush()
}

func main() {
	cfg := config.GetInitialConfig()
	cfg.Logger.Info("Configuring %s version %s", cfg.Static.Name, cfg.Static.Version)
	if err := cfg.Update(); err != nil {
		cfg.Logger.Crit("Failed to configure: %s", err.Error())
		os.Exit(1)
	}
	factory := connections.NewFactory(cfg)
	wrapper := factory.NewPayloadWrapper()
	s3Client := factory.NewS3Client()
	pkgClient := factory.NewPkgClient()
	msgClient := factory.NewMsgClient()
	resp := utils.NewResponse()

	defer Finish(cfg, resp, msgClient)

	initPipeline := actions.NewPipeline(cfg).
		Log(fmt.Sprintf(
			"%s v%s: Updating status to \"ready\"...",
			cfg.Static.Name, cfg.Static.Version)).
		Then(&actions.UpdateStatus{Client: msgClient}).
		Log("Preparing filesystem...").
		Then(&actions.Prepare{Config: cfg}).
		Log("Installing libraries...").
		Then(&actions.Install{Client: pkgClient})

	procPipeline := actions.NewPipeline(cfg).
		Log("Downloading files...").
		Then(&actions.Download{Client: s3Client}).
		Log("Executing Payload...").
		Then(&actions.Exec{Wrapper: wrapper}).
		Log("Uploading files...").
		Then(&actions.Upload{Client: s3Client}).
		Log("Clearing input directory...").
		Then(&actions.Cleanup{Config: cfg})

	if err := initPipeline.ActOnNothing(resp); err != nil {
		cfg.Logger.Crit("%s", err.Error())
		return
	}

	// In the case of Jupyter, The pipelines cannot be run concurrently because
	// they utilize the same input directory
	totalOutput := make([]config.PathSpec, 0)
	for idx, group := range cfg.Event.Files {
		output, err := procPipeline.Act(resp, group)
		if err != nil {
			cfg.Logger.Fail("Failed to process group %d: %s", idx, err.Error())
			continue
		}

		totalOutput = append(totalOutput, output...)
	}

	collect := actions.Collect{}
	if _, err := collect.Act(resp, totalOutput); err != nil {
		cfg.Logger.Crit("%s", err.Error())
		return
	}
}
