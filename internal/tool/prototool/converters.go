package prototool

import (
	"net/http"
	"net/url"
)

func ValuesMapToHTTPHeader(from map[string]*HeaderValues) http.Header {
	res := make(http.Header, len(from))
	for key, val := range from {
		res[key] = val.Value
	}
	return res
}

func HTTPHeaderToValuesMap(from http.Header) map[string]*HeaderValues {
	if len(from) == 0 {
		return nil
	}
	res := make(map[string]*HeaderValues, len(from))
	for key, val := range from {
		res[key] = &HeaderValues{
			Value: val,
		}
	}
	return res
}

func URLValuesToValuesMap(from url.Values) map[string]*QueryValues {
	if len(from) == 0 {
		return nil
	}
	res := make(map[string]*QueryValues, len(from))
	for key, val := range from {
		res[key] = &QueryValues{
			Value: val,
		}
	}
	return res
}

func ValuesMapToURLValues(from map[string]*QueryValues) url.Values {
	query := make(url.Values, len(from))
	for key, val := range from {
		query[key] = val.Value
	}
	return query
}
