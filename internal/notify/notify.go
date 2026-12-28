// Package notify publishes messages to an ntfy server.
package notify

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Ntfy publishes one message per call to https://ntfy.sh or a compatible server.
type Ntfy struct {
	Server string
	Topic  string
	Token  string
	HTTP   *http.Client
}

// Send publishes message with title. The topic is part of the URL; the token,
// when set, is sent as a bearer credential.
func (n *Ntfy) Send(ctx context.Context, title, message, clickURL string) error {
	endpoint := strings.TrimRight(n.Server, "/") + "/" + n.Topic
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBufferString(message))
	if err != nil {
		return fmt.Errorf("build ntfy request: %w", err)
	}
	req.Header.Set("Title", title)
	req.Header.Set("Tags", "clapper")
	// High priority asks FCM to wake the phone in Doze mode.
	req.Header.Set("Priority", "high")
	if clickURL != "" {
		req.Header.Set("Click", clickURL)
	}
	if n.Token != "" {
		req.Header.Set("Authorization", "Bearer "+n.Token)
	}

	client := n.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("publish to ntfy: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("publish to ntfy: status %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}
