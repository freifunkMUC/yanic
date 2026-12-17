package respond

import (
	"bytes"
	"compress/flate"
	"io"
	"log/slog"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRespone(t *testing.T) {
	assert := assert.New(t)

	addr, err := net.ResolveUDPAddr("udp6", "[fe80::2]:8080")
	assert.NoError(err)

	data, err := NewRespone(nil, addr)
	assert.NoError(err)
	assert.Equal("[fe80::2]:8080", data.Address.String())

	// the stream must end with the final block
	out, err := io.ReadAll(flate.NewReader(bytes.NewReader(data.Raw)))
	assert.NoError(err)
	assert.Equal("null\n", string(out))
}

func logErrors(t *testing.T) *bytes.Buffer {
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelError})))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

// flushed deflates like a sender that only syncs: valid data, no final block.
func flushed(t *testing.T, b []byte) []byte {
	var buf bytes.Buffer
	w, err := flate.NewWriter(&buf, flate.BestCompression)
	require.NoError(t, err)
	_, err = w.Write(b)
	require.NoError(t, err)
	require.NoError(t, w.Flush())
	return buf.Bytes()
}

func TestParseWithoutFinalBlock(t *testing.T) {
	logs := logErrors(t)
	rdata, err := (&Response{Raw: flushed(t, []byte(`{"nodeinfo":{"node_id":"aaaaaaaaaaaa"}}`))}).parse(nil, nil)
	require.NoError(t, err)
	assert.Equal(t, "aaaaaaaaaaaa", rdata.Nodeinfo.NodeID)
	assert.Empty(t, logs.String())
}

func TestParseTruncatedJSON(t *testing.T) {
	logs := logErrors(t)
	_, err := (&Response{Raw: flushed(t, []byte(`{"nodeinfo":{"node_id":"aaaaaaaa`))}).parse(nil, nil)
	assert.Error(t, err) // the collector logs it as "unable to decode response"
	assert.Empty(t, logs.String())
}
