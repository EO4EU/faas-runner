package utils

import (
	"encoding/json"
)

const (
	DEFAULT_RESPONSE = `
    {
        "has_errors": true,
        "error_is_critical": true,
        "events": [0,0,0,0,0,1],
        "errors": [0,0,0,0,0,1],
        "metainfo": [],
        "failed_libs": []
    }`
)

type EventCode int

const (
	NUM_OF_EVENTS           = 6
	INSTALL       EventCode = 0
	DOWNLOAD      EventCode = 1
	VALIDATE      EventCode = 2
	UPLOAD        EventCode = 3
	EXECUTE       EventCode = 4
	UNEXPECTED    EventCode = 5
)

type JSONResponse struct {
	HasErrors  bool               `json:"has_errors"`
	IsCritical bool               `json:"error_is_critical"`
	Events     [NUM_OF_EVENTS]int `json:"events"`
	Errors     [NUM_OF_EVENTS]int `json:"errors"`
	Metainfo   [](map[string]any) `json:"metainfo"`
	FailedLibs []string           `json:"failed_libs"`
}

func DefaultResponseBytes() []byte {
	return []byte(DEFAULT_RESPONSE)
}

type Response struct {
	Events     [NUM_OF_EVENTS]int
	Errors     [NUM_OF_EVENTS]int
	Metainfo   [](map[string]any)
	FailedLibs []string
}

func NewResponse() *Response {
	var events [NUM_OF_EVENTS]int
	var errors [NUM_OF_EVENTS]int
	metainfo := make([](map[string]any), 0)
	return &Response{
		Events:     events,
		Errors:     errors,
		Metainfo:   metainfo,
		FailedLibs: make([]string, 0),
	}
}

func (resp *Response) AddEvent(code EventCode) *Response {
	resp.Events[code] += 1
	return resp
}

func (resp *Response) AddError(code EventCode) *Response {
	resp.Errors[code] += 1
	return resp
}

func (resp *Response) AddEventAndError(code EventCode) *Response {
	resp.Events[code] += 1
	resp.Errors[code] += 1
	return resp
}

// Add a failed library only if it's unique
func (resp *Response) AddFailedLib(failedLib string) *Response {
	for _, oldFailedLib := range resp.FailedLibs {
		if oldFailedLib == failedLib {
			return resp
		}
	}
	resp.FailedLibs = append(resp.FailedLibs, failedLib)
	return resp
}

func (resp *Response) AddFailedLibs(failedLibs []string) *Response {
	for _, failedLib := range failedLibs {
		resp.AddFailedLib(failedLib)
	}
	return resp
}

func (resp *Response) Collect(metainfo [](map[string]any)) *Response {
	resp.Metainfo = metainfo
	return resp
}

func (resp *Response) ToJSON() ([]byte, error) {
	var jsonResp JSONResponse
	jsonResp.Events = resp.Events
	jsonResp.Errors = resp.Errors
	jsonResp.Metainfo = resp.Metainfo
	jsonResp.FailedLibs = resp.FailedLibs

	hasErrors := false
	isCritical := false
	for i, numErrors := range resp.Errors {
		if numErrors > 0 {
			hasErrors = true
			if resp.Events[i] <= numErrors {
				isCritical = true
				break
			}
		}
	}
	jsonResp.HasErrors = hasErrors
	jsonResp.IsCritical = isCritical

	return json.Marshal(jsonResp)
}
