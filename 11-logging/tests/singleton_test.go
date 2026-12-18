package tests

import (
	"testing"

	"github.com/sirupsen/logrus"
)

func TestSingleton(t *testing.T) {
	logrus.SetFormatter(&logrus.JSONFormatter{
		PrettyPrint: true,
	})
	logrus.Info("Never gonna give you up")
	logrus.Error("Never gonna give you up")
	logrus.Warn("Never gonna give you up")
}
