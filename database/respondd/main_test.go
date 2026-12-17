package respondd

import (
	"bytes"
	"compress/flate"
	"io"
	"net"
	"testing"
	"time"

	"codeberg.org/FreifunkBremen/yanic/data"
	"codeberg.org/FreifunkBremen/yanic/runtime"

	"github.com/stretchr/testify/assert"
)

func TestStart(t *testing.T) {
	assert := assert.New(t)

	conn, err := Connect(map[string]interface{}{
		"type":    "udp6",
		"address": "fasfs",
	})
	assert.Nil(conn)
	assert.Error(err)

	conn, err = Connect(map[string]interface{}{
		"type":    "udp",
		"address": "localhost:11001",
	})
	assert.NoError(err)

	conn.InsertNode(&runtime.Node{
		Nodeinfo: &data.Nodeinfo{
			NodeID:   "73deadbeaf13",
			Hostname: "inject-test",
			Network: data.Network{
				Mac:       "73:de:ad:be:af:13",
				Addresses: []string{"a", "b"},
			},
		},
		Statistics: &data.Statistics{
			NodeID: "73deadbeaf13",
			Clients: data.Clients{
				Total:  1000,
				Wifi:   500,
				Wifi24: 100,
				Wifi5:  300,
			},
		},
	})

	conn.Close()

}

func TestInsertNodeOneCompleteDatagram(t *testing.T) {
	listener, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	assert.NoError(t, err)
	defer func() { _ = listener.Close() }()

	conn, err := Connect(map[string]interface{}{"type": "udp", "address": listener.LocalAddr().String()})
	assert.NoError(t, err)
	defer conn.Close()

	conn.InsertNode(&runtime.Node{Nodeinfo: &data.Nodeinfo{NodeID: "73deadbeaf13", Hostname: "inject-test"}})

	buf := make([]byte, 65536)
	assert.NoError(t, listener.SetReadDeadline(time.Now().Add(2*time.Second)))
	n, _, err := listener.ReadFromUDP(buf)
	assert.NoError(t, err)
	assert.LessOrEqual(t, n, maxDatagramSize)

	// complete stream: no io.ErrUnexpectedEOF
	out, err := io.ReadAll(flate.NewReader(bytes.NewReader(buf[:n])))
	assert.NoError(t, err)
	assert.Contains(t, string(out), "inject-test")

	// and no second datagram
	assert.NoError(t, listener.SetReadDeadline(time.Now().Add(200*time.Millisecond)))
	_, _, err = listener.ReadFromUDP(buf)
	assert.Error(t, err)
}
