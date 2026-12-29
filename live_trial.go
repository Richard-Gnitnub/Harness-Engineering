//go:build trial

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

// The client sees a per-launch socket, never the supervisor's grant or state.
// The host checks the kernel peer and the app server before promoting a grant.
type liveMessage struct {
	Operation, Cwd string
	Args           []string `json:",omitempty"`
	ID             string   `json:",omitempty"`
}

func liveSend(m liveMessage) {
	c, err := net.DialTimeout("unix", "/channel/admit.sock", 3*time.Second)
	if err != nil {
		os.Exit(1)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(90 * time.Second))
	var result struct {
		OK     bool
		Reason string
	}
	if json.NewEncoder(c).Encode(m) != nil || json.NewDecoder(c).Decode(&result) != nil || !result.OK {
		fmt.Fprintln(os.Stderr, "WTGUARD", result.Reason)
		os.Exit(1)
	}
	os.Exit(0)
}

func liveNotice() {
	var event struct {
		Name string `json:"hook_event_name"`
		ID   string `json:"session_id"`
		Cwd  string `json:"cwd"`
	}
	if json.NewDecoder(io.LimitReader(os.Stdin, 1<<20)).Decode(&event) != nil ||
		event.Name != "SessionStart" || !threadID.MatchString(event.ID) || !cleanPath(event.Cwd) {
		os.Exit(1)
	}
	liveSend(liveMessage{Operation: "start", Cwd: event.Cwd, ID: event.ID})
}
