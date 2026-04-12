package report

import "io"

// Emitter writes CI-specific output (annotations, warnings) as a side-channel.
type Emitter interface {
	Emit(w io.Writer, report Report)
}
