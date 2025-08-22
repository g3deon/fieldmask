package fieldmask

import "log"

var logger Logger

type Logger interface {
	Errorf(format string, args ...interface{})
	Warnf(format string, args ...interface{})
	Debugf(format string, args ...interface{})
}

type defaultLogger struct{}

func (l *defaultLogger) Errorf(format string, args ...interface{}) {
	log.Printf(format, args...)
}

func (l *defaultLogger) Warnf(format string, args ...interface{}) {
	log.Printf(format, args...)
}

func (l *defaultLogger) Debugf(format string, args ...interface{}) {
	log.Printf(format, args...)
}

// l returns the current logger, falling back to a default logger if none is set.
func l() Logger {
	if logger == nil {
		logger = &defaultLogger{}
	}
	return logger
}
