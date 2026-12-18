package tests

import (
	"os"
	"testing"

	"github.com/sirupsen/logrus"
)

func TestLogger(t *testing.T) {
	file, _ := os.OpenFile("application.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
	logger := logrus.New()
	logger.SetOutput(file)
	logger.SetLevel(logrus.TraceLevel)
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
		PadLevelText:  true,
	})
	logger.Trace("Trace")
	logger.Debug("Debug")
	logger.Info("Info")
	logger.Warn("Warn")
	logger.Error("Error")
}

func TestFormatter(t *testing.T) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{
		PrettyPrint: true,
	})
	logger.Info("Info")
}

func TestField(t *testing.T) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{
		PrettyPrint: true,
	})
	logger.WithField("username", "farkhanmhd").Info("Hello World")
	logger.WithField("username", "farkhanmhd").WithField("name", "Farkhan").Info("Hello World")
	logger.WithFields(map[string]any{
		"username": "farkhanmhd",
		"name":     "Farkhan",
	}).Info("Hello world 3")
}

func TestEntry(t *testing.T) {
	logger := logrus.New()
	logger.SetFormatter(&logrus.JSONFormatter{
		PrettyPrint: true,
	})
	entry := logrus.NewEntry(logger)
	entry.WithField("username", "farkhanmhd")
	entry.Info("Hello Entry")
}
