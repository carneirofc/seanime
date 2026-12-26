package builtin_client

import (
	"fmt"
	"net"
	"net/url"
	"seanime/internal/database/db"
	"seanime/internal/security"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestMagnetCannotReachPrivateAddresses(t *testing.T) {
	security.SetSecureMode(security.SecureModeStrict)
	t.Cleanup(func() { security.SetSecureMode("") })

	var contacts atomic.Int32
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = tcp.Close() })
	go func() {
		for {
			conn, err := tcp.Accept()
			if err != nil {
				return
			}
			contacts.Add(1)
			_ = conn.Close()
		}
	}()
	udp, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = udp.Close() })
	go func() {
		buffer := make([]byte, 2048)
		for {
			if _, _, err := udp.ReadFrom(buffer); err != nil {
				return
			}
			contacts.Add(1)
		}
	}()

	logger := zerolog.Nop()
	database, err := db.NewDatabase(t.TempDir(), "egress-test", &logger)
	require.NoError(t, err)
	client, err := New(&NewClientOptions{Logger: &logger, Database: database, Dir: t.TempDir(), Port: -1})
	require.NoError(t, err)
	t.Cleanup(client.Close)

	target := tcp.Addr().String()
	magnet := testMagnet
	for _, parameter := range []string{
		"xs=" + url.QueryEscape("http://"+target+"/exact.torrent"),
		"as=" + url.QueryEscape("http://"+target+"/acceptable.torrent"),
		"ws=" + url.QueryEscape("http://"+target+"/webseed/"),
		"tr=" + url.QueryEscape("http://"+target+"/announce"),
		"tr=" + url.QueryEscape("ws://"+target+"/announce"),
		"tr=" + url.QueryEscape(fmt.Sprintf("udp://%s/announce", udp.LocalAddr())),
		"x.pe=" + url.QueryEscape(target),
	} {
		magnet += "&" + parameter
	}
	_, err = client.AddMagnet(magnet, t.TempDir())
	require.NoError(t, err)

	require.Never(t, func() bool { return contacts.Load() > 0 }, time.Second, 20*time.Millisecond)
}
