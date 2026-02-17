.PHONY: python python311 python312 jupyter jupyter311 jupyter312 images major minor patch dev ver push fmt local clean

TAG = latest
SDIR = src
BDIR = build
DOAS = build/doas.conf
LOCKDIR = $(BDIR)/.lockfiles
IMAGE_LOCK_P311 = $(LOCKDIR)/p311_$(TAG).lock
IMAGE_LOCK_P312 = $(LOCKDIR)/p312_$(TAG).lock
IMAGE_LOCK_J311 = $(LOCKDIR)/j311_$(TAG).lock
IMAGE_LOCK_J312 = $(LOCKDIR)/j312_$(TAG).lock
BASE_LOCK = $(LOCKDIR)/build_$(TAG).lock

VERSION_INC = 1
VERSION_CMD = eo-semver inc -fmt "%s\n" -v $(VERSION_INC) -f
VERSION_FILE = $(SDIR)/config/manifest.json

REG_ENDPOINT = registry.apps.eo4eu.eu/eo4eu/eo4eu-faas/faas-runner

images: python jupyter
python311: $(IMAGE_LOCK_P311)
python312: $(IMAGE_LOCK_P312)
jupyter311: $(IMAGE_LOCK_J311)
jupyter312: $(IMAGE_LOCK_J312)
python: python311 python312
jupyter: jupyter311 jupyter312
base: $(BASE_LOCK)

$(BASE_LOCK): $(BDIR)/Dockerfile.base $(SDIR)/*
	docker build -t $(REG_ENDPOINT)/base:$(TAG) \
				 -f $(BDIR)/Dockerfile.base .
	touch $@

$(IMAGE_LOCK_P311): $(BASE_LOCK) $(BDIR)/Dockerfile $(DOAS)
	docker build -t $(REG_ENDPOINT)/python3.11:$(TAG) \
				 --build-arg TEMPLATE_IMAGE=python:3.11-slim-bookworm \
				 --build-arg BASE_IMAGE=$(REG_ENDPOINT)/base:$(TAG) \
				 --build-arg BASE_EXE=faas-runner-python \
				 -f $(BDIR)/Dockerfile .
	touch $@

$(IMAGE_LOCK_P312): $(BASE_LOCK) $(BDIR)/Dockerfile $(DOAS)
	docker build -t $(REG_ENDPOINT)/python3.12:$(TAG) \
				 --build-arg TEMPLATE_IMAGE=python:3.12-slim-bookworm \
				 --build-arg BASE_IMAGE=$(REG_ENDPOINT)/base:$(TAG) \
				 --build-arg BASE_EXE=faas-runner-python \
				 -f $(BDIR)/Dockerfile .
	touch $@

$(IMAGE_LOCK_J311): $(BASE_LOCK) $(BDIR)/Dockerfile $(DOAS)
	docker build -t $(REG_ENDPOINT)/python3.11-jupyter:$(TAG) \
				 --build-arg TEMPLATE_IMAGE=python:3.11-slim-bookworm \
				 --build-arg BASE_IMAGE=$(REG_ENDPOINT)/base:$(TAG) \
				 --build-arg BASE_EXE=faas-runner-jupyter \
				 -f $(BDIR)/Dockerfile .
	touch $@

$(IMAGE_LOCK_J312): $(BASE_LOCK) $(BDIR)/Dockerfile $(DOAS)
	docker build -t $(REG_ENDPOINT)/python3.12-jupyter:$(TAG) \
				 --build-arg TEMPLATE_IMAGE=python:3.12-slim-bookworm \
				 --build-arg BASE_IMAGE=$(REG_ENDPOINT)/base:$(TAG) \
				 --build-arg BASE_EXE=faas-runner-jupyter \
				 -f $(BDIR)/Dockerfile .
	touch $@

major:
	@$(VERSION_CMD) $(VERSION_FILE) -p 0

minor:
	@$(VERSION_CMD) $(VERSION_FILE) -p 1

patch:
	@$(VERSION_CMD) $(VERSION_FILE) -p 2

dev:
	@$(VERSION_CMD) $(VERSION_FILE) -p dev

ver:
	@eo-semver get -fmt "%s\n" -f $(VERSION_FILE)

push:
	docker push $(REG_ENDPOINT)/python3.11:$(TAG)
	docker push $(REG_ENDPOINT)/python3.12:$(TAG)
	docker push $(REG_ENDPOINT)/python3.11-jupyter:$(TAG)
	docker push $(REG_ENDPOINT)/python3.12-jupyter:$(TAG)

# Commands for building the executable locally
GO = go1.24.3
GO_MOD_NAME = eo4eu.eu/faas-runner
GO_FLAGS = -ldflags "-w -s -buildid=" -trimpath 
EXEDIR = bin
PYTHON_EXE = $(EXEDIR)/faas-runner-python
JUPYTER_EXE = $(EXEDIR)/faas-runner-jupyter

$(PYTHON_EXE): $(SDIR)/*
	$(GO) build -o $@ -tags python $(GO_FLAGS) $(SDIR)/main.go

$(JUPYTER_EXE): $(SDIR)/*
	$(GO) build -o $@ -tags jupyter $(GO_FLAGS) $(SDIR)/main.go

local: $(PYTHON_EXE) $(JUPYTER_EXE)

fmt:
	$(GO) fmt $(GO_MOD_NAME)/src/...

clean:
	rm $(EXEDIR)/*
	rm $(LOCKDIR)/*
