package auth

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"reflect"
	"strings"
	"unicode"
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

	jsonResp := buildJSONPayload(response)

	data, err := json.Marshal(jsonResp)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Write(data)
}

func writeJSONPResponse(w http.ResponseWriter, response interface{}, callback string) {
	if !isSafeJSONPCallback(callback) {
		http.Error(w, "invalid JSONP callback", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	inner := buildJSONPayload(response)["subsonic-response"]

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

var xmlNameType = reflect.TypeOf(xml.Name{})

func buildJSONPayload(response interface{}) map[string]interface{} {
	return map[string]interface{}{
		"subsonic-response": convertXMLTaggedValue(reflect.ValueOf(response)),
	}
}

func convertXMLTaggedValue(v reflect.Value) interface{} {
	if !v.IsValid() {
		return nil
	}

	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Struct:
		return convertXMLTaggedStruct(v)
	case reflect.Slice, reflect.Array:
		items := make([]interface{}, 0, v.Len())
		for i := 0; i < v.Len(); i++ {
			items = append(items, convertXMLTaggedValue(v.Index(i)))
		}
		return items
	case reflect.Bool:
		return v.Bool()
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint()
	case reflect.Float32, reflect.Float64:
		return v.Float()
	case reflect.Map:
		return v.Interface()
	default:
		return v.Interface()
	}
}

func convertXMLTaggedStruct(v reflect.Value) map[string]interface{} {
	t := v.Type()
	result := make(map[string]interface{})

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		if !field.IsExported() {
			continue
		}

		fieldValue := v.Field(i)
		if field.Type == xmlNameType {
			continue
		}

		name, opts := parseXMLTag(field.Tag.Get("xml"))
		if name == "-" || name == "xmlns" {
			continue
		}

		converted := convertXMLTaggedValue(fieldValue)
		if opts["chardata"] {
			if converted == nil && opts["omitempty"] {
				continue
			}
			result["value"] = converted
			continue
		}

		if field.Anonymous {
			if embeddedMap, ok := converted.(map[string]interface{}); ok {
				for key, value := range embeddedMap {
					result[key] = value
				}
			}
			continue
		}

		if opts["omitempty"] && isEmptyValue(fieldValue) {
			continue
		}
		if converted == nil && opts["omitempty"] {
			continue
		}

		if name == "" {
			name = field.Name
		}
		result[name] = converted
	}

	return result
}

func parseXMLTag(tag string) (string, map[string]bool) {
	parts := strings.Split(tag, ",")
	name := ""
	if len(parts) > 0 {
		name = parts[0]
	}
	opts := make(map[string]bool, len(parts))
	for _, part := range parts[1:] {
		opts[part] = true
	}
	return name, opts
}

func isEmptyValue(v reflect.Value) bool {
	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	case reflect.Struct:
		return false
	default:
		return false
	}
}

func isSafeJSONPCallback(callback string) bool {
	if callback == "" {
		return false
	}

	parts := strings.Split(callback, ".")
	for _, part := range parts {
		if part == "" {
			return false
		}
		for i, r := range part {
			if i == 0 {
				if r != '_' && r != '$' && !unicode.IsLetter(r) {
					return false
				}
				continue
			}
			if r != '_' && r != '$' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
				return false
			}
		}
	}

	return true
}
