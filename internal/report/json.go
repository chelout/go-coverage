package report

import (
	"encoding/json"
)

// JSONFormatter produces JSON output of the Report.
type JSONFormatter struct{}

func (f *JSONFormatter) Format(r Report) string {
	data, _ := json.MarshalIndent(r, "", "  ") //nolint:errcheck,errchkjson // relax
	return string(data)
}
