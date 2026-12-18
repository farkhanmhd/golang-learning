package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func BenchmarkTable(b *testing.B) {
	benchmarks := []struct {
		name    string
		request string
	}{
		{
			name:    "Farkhan",
			request: "Farkhan",
		},
		{
			name:    "Mikel",
			request: "Mikel",
		},
		{
			name:    "Dapa",
			request: "Dapa",
		},
	}

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			for b.Loop() {
				HelloWorld(benchmark.request)
			}
		})
	}
}

func BenchmarkSub(b *testing.B) {
	b.Run("Farkhan", func(b *testing.B) {
		for b.Loop() {
			HelloWorld("Farkhan")
		}
	})

	b.Run("Mikel", func(b *testing.B) {
		for b.Loop() {
			HelloWorld("Mikel")
		}
	})
}

func BenchmarkHelloWorld(b *testing.B) {
	for b.Loop() {
		HelloWorld("Farkhan")
	}
}

func BenchmarkHelloWorldMikel(b *testing.B) {
	for b.Loop() {
		HelloWorld("Mikel")
	}
}

func TestTableHelloWorld(t *testing.T) {
	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:     "Farkhan",
			request:  "Farkhan",
			expected: "Hello Farkhan",
		},
		{
			name:     "Mikel",
			request:  "Mikel",
			expected: "Hello Mikel",
		},
		{
			name:     "Dapa",
			request:  "Dapa",
			expected: "Hello Dapa",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := HelloWorld(test.request)
			require.Equal(t, test.expected, result)
		})
	}
}

func TestSubTest(t *testing.T) {
	t.Run("Farkhan", func(t *testing.T) {
		result := HelloWorld("Farkhan")
		assert.Equal(t, "Hello Farkhan", result, "Result must be 'Hello Farkhan'")
	})
	t.Run("Mikel", func(t *testing.T) {
		result := HelloWorld("Mikel")
		require.Equal(t, "Hi Mikel", result, "Result must be 'Hello Mikel'")
	})
}

func TestMain(m *testing.M) {
	// before
	fmt.Println("BEFORE UNIT TEST")

	m.Run()

	// after
	fmt.Println("AFTER UNIT TEST")
}

func TestSkip(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("Can not run on Mac OS")
	}

	result := HelloWorld("Farkhan")
	require.Equal(t, "Hello Farkhan", result, "Result must be 'Hello Farkhan'")
}

func TestHelloWorldRequire(t *testing.T) {
	result := HelloWorld("Farkhan")
	require.Equal(t, "Hello Farkhan", result, "Result must be 'Hello Farkhan'")
	fmt.Println("Not executed")
}

func TestHelloWorldAssert(t *testing.T) {
	result := HelloWorld("Farkhan")
	assert.Equal(t, "Hello Farkhan", result, "Result must be 'Hello Farkhan'")
	fmt.Println("TestHelloWorld with Assert Done")
}

func TestHelloWorldFarkhan1(t *testing.T) {
	result := HelloWorld("farkhan")
	if result != "Hello farkhan" {
		t.Error("Result must be 'Hello farkhan'")
	}

	fmt.Println("TestHelloWorld Done")
}

func TestHelloWorldFarkhan2(t *testing.T) {
	result := HelloWorld("farkhan")
	if result != "Hello farkhan" {
		t.Fatal("Result must be 'Hello farkhan'")
	}

	fmt.Println("TestHelloWorldFarkhan Done")
}
