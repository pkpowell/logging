package logging

import (
	"io"
	"log"
	"os"
	"testing"
)

// ai generated......

// SETUP
// you need to call Run() once you've done what you need
func TestMain(m *testing.M) {
	log.SetOutput(io.Discard)
	os.Exit(m.Run())
}

func BenchmarkInfo(b *testing.B) {
	b.ReportAllocs()
	Configure(Options{
		Verbose: false,
		JSON:    false,
		Colour:  false,
	})

	for range 50 {
		Info("Hello World")
		Error("Hello World")
		Warn("Hello World")
		Plain("Hello World")
	}
}
func BenchmarkInfoColour(b *testing.B) {
	b.ReportAllocs()
	Configure(Options{
		Verbose: false,
		JSON:    false,
		Colour:  true,
	})

	for range 50 {
		Info("Hello World")
		Error("Hello World")
		Warn("Hello World")
		Plain("Hello World")
	}
}

func BenchmarkInfof(b *testing.B) {
	b.ReportAllocs()
	Configure(Options{
		Verbose: false,
		JSON:    false,
		Colour:  false,
	})

	for range 50 {
		Infof("Hello World")
		Errorf("Hello World")
		Warnf("Hello World")
		Plainf("Hello World")
	}
}
