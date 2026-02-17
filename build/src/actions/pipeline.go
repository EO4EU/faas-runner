package actions

import (
	"eo4eu.eu/faas-runner/src/config"
	"eo4eu.eu/faas-runner/src/connections"
	"eo4eu.eu/faas-runner/src/payload"
	"eo4eu.eu/faas-runner/src/utils"
	"os"
	"path/filepath"
)

type Action interface {
	Act(*utils.Response, []config.PathSpec) ([]config.PathSpec, error)
}

type Pipeline struct {
	Config  *config.Config
	Actions []Action
}

func NewPipeline(cfg *config.Config) *Pipeline {
	return &Pipeline{Config: cfg, Actions: make([]Action, 0)}
}

func (pipeline *Pipeline) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	result := &input
	for _, action := range pipeline.Actions {
		newResult, err := action.Act(resp, *result)
		if err != nil {
			return newResult, err
		}
		result = &newResult
	}
	return *result, nil
}

func (pipeline *Pipeline) ActOnNothing(resp *utils.Response) error {
	nothing := make([]config.PathSpec, 0)
	_, err := pipeline.Act(resp, nothing)
	return err
}

func (pipeline *Pipeline) Then(action Action) *Pipeline {
	pipeline.Actions = append(pipeline.Actions, action)
	return pipeline
}

type LogAction struct {
	Config  *config.Config
	Message string
}

func (action *LogAction) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	action.Config.Logger.Info("%s\n", action.Message)
	return input, nil
}

func (pipeline *Pipeline) Log(message string) *Pipeline {
	return pipeline.Then(&LogAction{
		Config:  pipeline.Config,
		Message: message,
	})
}

type UpdateStatus struct {
	Client *connections.MsgClient
}

func (action *UpdateStatus) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	return input, action.Client.Ping()
}

type Prepare struct {
	Config *config.Config
}

func (action *Prepare) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	inDir := action.Config.Event.Payload.InDir
	if err := action.Config.EnsureDirExists(inDir); err != nil {
		resp.AddEventAndError(utils.UNEXPECTED)
		return input, err
	}
	outDir := action.Config.Event.Payload.OutDir
	if err := action.Config.EnsureDirExists(outDir); err != nil {
		resp.AddEventAndError(utils.UNEXPECTED)
		return input, err
	}
	// We call MkdirAll instead of EnsureDirExists, because we want this
	// directory to be owned by the app, not the user
	if err := os.MkdirAll(action.Config.Static.PkgDir, 0664); err != nil {
		resp.AddEventAndError(utils.UNEXPECTED)
		return input, err
	}

	return input, nil
}

type Install struct {
	Client *connections.PkgClient
}

func (action *Install) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	return input, action.Client.Install(resp)
}

type Download struct {
	Client *connections.S3Client
}

func (action *Download) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	return action.Client.Download(resp, input)
}

type Upload struct {
	Client *connections.S3Client
}

func (action *Upload) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	return action.Client.Upload(resp, input)
}

type Exec struct {
	Wrapper *payload.Wrapper
}

func (action *Exec) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	resp.AddEvent(utils.EXECUTE)
	result, err := action.Wrapper.Exec(input)
	if err != nil {
		resp.AddError(utils.EXECUTE)
	}
	return result, err
}

type Collect struct{}

func (action *Collect) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	metainfo := make([](map[string]any), 0, len(input))
	for _, inputFile := range input {
		if inputFile.Meta != nil {
			inputFile.Meta["path"] = inputFile.Path
			inputFile.Meta["filepath"] = inputFile.Path
			inputFile.Meta["id"] = filepath.Base(inputFile.Path)
			inputFile.Meta["ProductID"] = inputFile.Meta["id"]

			metainfo = append(metainfo, inputFile.Meta)
		}
	}

	resp.Collect(metainfo)
	return input, nil
}

type Cleanup struct {
	Config *config.Config
}

func (action *Cleanup) Act(resp *utils.Response, input []config.PathSpec) ([]config.PathSpec, error) {
	inPaths, err := filepath.Glob(filepath.Join(
		action.Config.Event.Payload.InDir, "*"))
	if err == nil {
		for _, path := range inPaths {
			_ = os.Remove(path)
		}
	}

	return input, nil
}
