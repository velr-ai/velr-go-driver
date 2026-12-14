package velr

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func decodeCellJSON(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("JSON cell contains multiple top-level values")
		}
		return nil, err
	}
	return cellJSONValue(value), nil
}

func cellJSONValue(value any) any {
	switch value := value.(type) {
	case json.Number:
		// Preserve the integer/double distinction encoded in the JSON token.
		// In particular, do not turn an overflowing integer into a rounded double.
		if !strings.ContainsAny(value.String(), ".eE") {
			if integer, err := value.Int64(); err == nil {
				return integer
			}
			return value
		}
		if number, err := value.Float64(); err == nil {
			return number
		}
		return value
	case []any:
		for i, item := range value {
			value[i] = cellJSONValue(item)
		}
	case map[string]any:
		for name, item := range value {
			value[name] = cellJSONValue(item)
		}
	}
	return value
}
