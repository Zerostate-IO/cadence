package auth

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
)

type Response struct {
	XMLName xml.Name `xml:"subsonic-response"`
	Xmlns   string   `xml:"xmlns,attr"`
	Status  string   `xml:"status,attr"`
	Version string   `xml:"version,attr"`
	Error   *Error   `xml:"error,omitempty"`
}

func (Response) IsXMLResponse() {}

type Error struct {
	Code    int    `xml:"code,attr"`
	Message string `xml:"message,attr"`
}

type jsonError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

const (
	xmlns     = "http://subsonic.org/restapi"
	xmlHeader = `<?xml version="1.0" encoding="UTF-8"?>` + "\n"
)

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	code := ErrorToCode(err)
	message := code.ErrorMessage()

	if e, ok := err.(interface{ Message() string }); ok {
		message = e.Message()
	}

	response := Response{
		Xmlns:   xmlns,
		Status:  "failed",
		Version: APIVersion,
		Error: &Error{
			Code:    int(code),
			Message: message,
		},
	}

	WriteXMLResponse(w, r, response)
}

func WriteXMLResponse(w http.ResponseWriter, r *http.Request, response interface{}) {
	params := ExtractParams(r)

	if params.ResponseFormat() == "jsonp" && params.JSONCallback() != "" {
		writeJSONPResponse(w, response, params.JSONCallback())
		return
	}

	if params.ResponseFormat() == "json" {
		writeJSONResponse(w, response)
		return
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	output, err := xml.MarshalIndent(response, "", "  ")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Write([]byte(xmlHeader))
	w.Write(output)
	w.Write([]byte("\n"))
}

func writeJSONResponse(w http.ResponseWriter, response interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	var jsonResp map[string]interface{}

	if resp, ok := response.(Response); ok {
		inner := map[string]interface{}{
			"status":  resp.Status,
			"version": resp.Version,
		}
		if resp.Error != nil {
			inner["error"] = jsonError{
				Code:    resp.Error.Code,
				Message: resp.Error.Message,
			}
		}
		jsonResp = map[string]interface{}{
			"subsonic-response": inner,
		}
	} else {
		jsonResp = map[string]interface{}{
			"subsonic-response": response,
		}
	}

	data, err := json.Marshal(jsonResp)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Write(data)
}

func writeJSONPResponse(w http.ResponseWriter, response interface{}, callback string) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	var inner interface{}

	if resp, ok := response.(Response); ok {
		inner = map[string]interface{}{
			"status":  resp.Status,
			"version": resp.Version,
		}
		if resp.Error != nil {
			inner.(map[string]interface{})["error"] = jsonError{
				Code:    resp.Error.Code,
				Message: resp.Error.Message,
			}
		}
	} else {
		inner = response
	}

	data, err := json.Marshal(inner)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Write([]byte(callback + "("))
	w.Write(data)
	w.Write([]byte(");"))
}

func WriteSuccessResponse(w http.ResponseWriter, r *http.Request) {
	response := Response{
		Xmlns:   xmlns,
		Status:  "ok",
		Version: APIVersion,
	}
	WriteXMLResponse(w, r, response)
}
