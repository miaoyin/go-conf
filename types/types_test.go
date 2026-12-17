package types

import (
	"testing"
	"time"

	"github.com/pelletier/go-toml/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestDuration(t *testing.T) {
	d := Duration(1500 * time.Millisecond)
	assert.Equal(t, "1.5s", d.String())

	b, err := d.MarshalText()
	require.NoError(t, err)
	assert.Equal(t, "1.5s", string(b))

	var got Duration
	require.NoError(t, got.UnmarshalText(b))
	assert.Equal(t, d, got)

	// TOML/YAML 往返
	type cfg struct {
		Timeout Duration `toml:"timeout" yaml:"timeout"`
	}
	raw, err := toml.Marshal(cfg{Timeout: d})
	require.NoError(t, err)
	assert.Contains(t, string(raw), `timeout = '1.5s'`)
	var tc cfg
	require.NoError(t, toml.Unmarshal(raw, &tc))
	assert.Equal(t, d, tc.Timeout)

	yraw, err := yaml.Marshal(cfg{Timeout: d})
	require.NoError(t, err)
	var yc cfg
	require.NoError(t, yaml.Unmarshal(yraw, &yc))
	assert.Equal(t, d, yc.Timeout)
}

func TestTime(t *testing.T) {
	tm := Time(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	assert.Equal(t, "2026-01-02T03:04:05Z", tm.String())

	b, err := tm.MarshalText()
	require.NoError(t, err)

	var got Time
	require.NoError(t, got.UnmarshalText(b))
	assert.Equal(t, tm, got)
}
