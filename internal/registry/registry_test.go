package registry_test

import (
	"testing"

	"github.com/chaindead/gnomock"
	"github.com/chaindead/gnomock/internal/registry"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

var p gnomock.Preset

func TestRegistry(t *testing.T) {
	registry.Register("preset", func() gnomock.Preset { return p })
	require.Equal(t, p, registry.Find("preset"))
	require.Nil(t, registry.Find("invalid"))
}
