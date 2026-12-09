package userconfig

import (
	"os"
	"testing"

	"github.com/fluid-movement/prep/internal/testguard"
)

func TestMain(m *testing.M) {
	testguard.Main()
	os.Exit(m.Run())
}
