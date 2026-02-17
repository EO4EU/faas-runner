package connections

import (
	"eo4eu.eu/faas-runner/src/config"
	"eo4eu.eu/faas-runner/src/payload"
)

type Factory struct {
	Config  *config.Config
	Wrapper *payload.Wrapper
}

func NewFactory(cfg *config.Config) *Factory {
	return &Factory{
		Config:  cfg,
		Wrapper: payload.NewWrapperFromConfig(cfg),
	}
}

func (factory *Factory) NewPayloadWrapper() *payload.Wrapper {
	return factory.Wrapper
}

func (factory *Factory) NewS3Client() *S3Client {
	return &S3Client{
		Config: factory.Config,
	}
}

func (factory *Factory) NewPkgClient() *PkgClient {
	return &PkgClient{
		Config:    factory.Config,
		Installer: factory.Wrapper,
	}
}

func (factory *Factory) NewMsgClient() *MsgClient {
	return &MsgClient{
		Config: factory.Config,
	}
}
