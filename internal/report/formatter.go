package report

// Formatter produces a report string in a specific format.
type Formatter interface {
	Format(report Report) string
}

// NewFormatter creates a Formatter for the given format.
func NewFormatter(format string) Formatter {
	switch format {
	case "markdown":
		return &MarkdownFormatter{}
	case "json":
		return &JSONFormatter{}
	case "csv":
		return &CSVFormatter{}
	default:
		return &TextFormatter{}
	}
}
