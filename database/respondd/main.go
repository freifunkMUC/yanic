package respondd

/**
 * This database type is for injecting into another yanic instance.
 */
import (
	"bytes"
	"compress/flate"
	"encoding/json"
	"log/slog"
	"net"
	"time"

	"codeberg.org/FreifunkBremen/yanic/database"
	"codeberg.org/FreifunkBremen/yanic/lib/log"
	"codeberg.org/FreifunkBremen/yanic/runtime"
)

// same limit as respond.MaxDataGramSize (not imported: import cycle in tests)
const maxDatagramSize = 8192

type Connection struct {
	database.Connection
	config Config
	conn   net.Conn
}

type Config map[string]interface{}

func (c Config) Type() string {
	return c["type"].(string)
}

func (c Config) Address() string {
	return c["address"].(string)
}

var logger *slog.Logger

func init() {
	database.RegisterAdapter("respondd", Connect)
	logger = slog.With("type", "database-yanic")
}

func Connect(configuration map[string]interface{}) (database.Connection, error) {
	config := Config(configuration)

	conn, err := net.Dial(config.Type(), config.Address())
	if err != nil {
		return nil, err
	}

	return &Connection{conn: conn, config: config}, nil
}

func (conn *Connection) InsertNode(node *runtime.Node) {
	raw, err := encodeNode(forwardData(node))
	if err != nil {
		nodeid := "unknown"
		if node.Nodeinfo != nil && node.Nodeinfo.NodeID != "" {
			nodeid = node.Nodeinfo.NodeID
		}
		logger.Error("could not encode node", log.AttrError(err), "node_id", nodeid)
		return
	}
	if len(raw) > maxDatagramSize {
		logger.Error("node does not fit into one datagram", "size", len(raw))
		return
	}
	// one write is one datagram
	if _, err = conn.conn.Write(raw); err != nil {
		logger.Error("could not send", log.AttrError(err))
	}
}

// encodeNode returns the deflated JSON including the final deflate block.
func encodeNode(res interface{}) ([]byte, error) {
	buf := new(bytes.Buffer)
	flater, err := flate.NewWriter(buf, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	if err = json.NewEncoder(flater).Encode(res); err != nil {
		return nil, err
	}
	// Close, not Flush: only Close writes the final block
	if err = flater.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (conn *Connection) InsertLink(link *runtime.Link, time time.Time) {
}

func (conn *Connection) InsertGlobals(stats *runtime.GlobalStats, time time.Time, site string, domain string) {
}

func (conn *Connection) PruneNodes(deleteAfter time.Duration) {
}

func (conn *Connection) Close() {
	if err := conn.conn.Close(); err != nil {
		logger.Error("cound not close socket", log.AttrError(err))
	}
}

// forwardData returns the sections to send. It uses the received JSON of a section
// if it is known, so keys without a Go field (for example statistics.clat) are kept.
func forwardData(node *runtime.Node) map[string]interface{} {
	res := make(map[string]interface{}, 3)
	add := func(name string, typed interface{}, present bool) {
		if raw, ok := node.Raw[name]; ok {
			res[name] = raw
		} else if present {
			res[name] = typed
		}
	}
	add("nodeinfo", node.Nodeinfo, node.Nodeinfo != nil)
	add("statistics", node.Statistics, node.Statistics != nil)
	add("neighbours", node.Neighbours, node.Neighbours != nil)
	return res
}
