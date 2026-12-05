package imapclient_test

import (
	"bufio"
	"net"
	"reflect"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

func TestStoreGmailLabels(t *testing.T) {
	clientConn, serverConn := net.Pipe()
	defer serverConn.Close()

	commands := make(chan string, 1)
	go func() {
		r := bufio.NewReader(serverConn)
		w := bufio.NewWriter(serverConn)
		w.WriteString("* OK [CAPABILITY IMAP4rev1 X-GM-EXT-1] ready\r\n")
		w.Flush()

		line, err := r.ReadString('\n')
		if err != nil {
			close(commands)
			return
		}
		commands <- line

		tag, _, _ := strings.Cut(line, " ")
		w.WriteString(`* 1 FETCH (UID 7 X-GM-LABELS (\Important "Work/Clients"))` + "\r\n")
		w.WriteString(tag + " OK Success\r\n")
		w.Flush()
	}()

	client := imapclient.New(clientConn, nil)
	defer client.Close()

	msgs, err := client.StoreGmailLabels(imap.UIDSetNum(7), &imap.StoreGmailLabels{
		Op:     imap.StoreFlagsDel,
		Labels: []string{`\Inbox`, "Work/Clients"},
	}).Collect()
	if err != nil {
		t.Fatalf("StoreGmailLabels().Collect() = %v", err)
	}

	cmd := <-commands
	_, cmd, _ = strings.Cut(cmd, " ")
	if want := "UID STORE 7 -X-GM-LABELS (\\Inbox \"Work/Clients\")\r\n"; cmd != want {
		t.Errorf("command = %q, want %q", cmd, want)
	}

	if len(msgs) != 1 {
		t.Fatalf("len(msgs) = %v, want 1", len(msgs))
	}
	if want := []string{`\Important`, "Work/Clients"}; !reflect.DeepEqual(msgs[0].GmailLabels, want) {
		t.Errorf("GmailLabels = %q, want %q", msgs[0].GmailLabels, want)
	}
}
