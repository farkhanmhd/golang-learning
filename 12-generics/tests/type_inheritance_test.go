package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type Employee interface {
	GetName() string
}

func GetName[T Employee](parameter T) string {
	return parameter.GetName()
}

type Manager interface {
	GetName() string
	GetManagerName() string
}

type MyManager struct {
	Name string
}

// GetManagerName implements [Manager].
func (m *MyManager) GetManagerName() string {
	return m.Name
}

// GetName implements [Manager].
func (m *MyManager) GetName() string {
	return m.Name
}

type VicePresident interface {
	GetName() string
	GetVicePresident() string
}

type MyVicePresident struct {
	Name string
}

// GetName implements [VicePresident].
func (m *MyVicePresident) GetName() string {
	return m.Name
}

// GetVicePresident implements [VicePresident].
func (m *MyVicePresident) GetVicePresident() string {
	return m.Name
}

func TestGetName(t *testing.T) {
	assert.Equal(t, "Test", GetName[Manager](&MyManager{Name: "Test"}))
	assert.Equal(t, "Test", GetName[VicePresident](&MyVicePresident{Name: "Test"}))
}
