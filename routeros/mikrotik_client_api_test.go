package routeros

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/go-routeros/routeros/v3"
	"github.com/go-routeros/routeros/v3/proto"
)

// newFakeApiClient returns a client connected to a fake router, which answers every command with the
// sentences returned by reply.
func newFakeApiClient(t *testing.T, reply func(cmd string) [][]string) *ApiClient {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		r, w := proto.NewReader(conn), proto.NewWriter(conn)
		for {
			request, err := r.ReadSentence()
			if err != nil {
				return
			}
			for _, sentence := range reply(request.Word) {
				w.BeginSentence()
				for _, word := range sentence {
					w.WriteWord(word)
				}
				w.WriteWord(".tag=" + request.Tag)
				if err := w.EndSentence(); err != nil {
					return
				}
			}
		}
	}()

	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	client, err := routeros.NewClient(conn)
	if err != nil {
		t.Fatal(err)
	}
	client.Async()
	t.Cleanup(func() { _ = client.Close() })

	return &ApiClient{ctx: context.Background(), Client: client, timeout: 10 * time.Second}
}

func TestApiClient_immediateReplyIsNotLost(t *testing.T) {
	client := newFakeApiClient(t, func(string) [][]string {
		return [][]string{{"!re", "=name=a"}, {"!re", "=name=b"}, {"!done"}}
	})

	// With routeros.Client.RunArgs a reply is lost well within this many requests.
	for i := 0; i < 20000; i++ {
		var res []MikrotikItem
		if err := client.SendRequest(crudRead, &URL{Path: "/x"}, nil, &res); err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		if len(res) != 2 || res[0]["name"] != "a" || res[1]["name"] != "b" {
			t.Fatalf("request %d: %v", i, res)
		}
	}
}

func TestApiClient_timeoutKeepsConnectionUsable(t *testing.T) {
	client := newFakeApiClient(t, func(cmd string) [][]string {
		if cmd == "/silent/print" {
			return nil
		}
		return [][]string{{"!done", "=ret=*1"}}
	})
	client.timeout = 100 * time.Millisecond

	err := client.SendRequest(crudRead, &URL{Path: "/silent"}, nil, nil)
	if !errors.Is(err, errApiTimeout) {
		t.Fatalf("expected a timeout, got %v", err)
	}

	res := MikrotikItem{}
	if err := client.SendRequest(crudCreate, &URL{Path: "/x"}, nil, &res); err != nil {
		t.Fatal(err)
	}
	if res["ret"] != "*1" {
		t.Fatalf("unexpected reply: %v", res)
	}
}

func TestApiClient_deviceErrors(t *testing.T) {
	for name, trap := range map[string][]string{
		"error":       {"!trap", "=message=failure"},
		"interrupted": {"!trap", "=category=2", "=message=interrupted"},
	} {
		t.Run(name, func(t *testing.T) {
			client := newFakeApiClient(t, func(string) [][]string {
				return [][]string{trap, {"!done"}}
			})

			err := client.SendRequest(crudRead, &URL{Path: "/x"}, nil, nil)
			var deviceError *routeros.DeviceError
			if !errors.As(err, &deviceError) {
				t.Fatalf("expected a device error, got %v", err)
			}
		})
	}
}
