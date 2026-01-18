package zap

import (
	"github.com/go-logr/logr"
	"github.com/go-logr/zapr"
	"github.com/spf13/pflag"
	"go.uber.org/zap"
)

// FlagSet returns a flag set for zap logger options
func FlagSet() *pflag.FlagSet {
	return pflag.NewFlagSet("zap", pflag.ExitOnError)
}

// Logger returns a logr.Logger using zap
func Logger() logr.Logger {
	zapLog, _ := zap.NewProduction()
	return zapr.NewLogger(zapLog)
}
