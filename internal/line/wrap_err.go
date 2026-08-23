package line

import "fmt"

// LineError is the typed validation failure for transmission-line params.
type LineError struct {
	Msg string
}

func (e *LineError) Error() string {
	if e == nil {
		return "line: <nil> error"
	}
	return e.Msg
}

// IsLineError reports whether err is a *LineError.
func IsLineError(err error) bool {
	_, ok := err.(*LineError)
	return ok
}

func stringifyLineErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%v", err)
}
