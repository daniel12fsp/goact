package wm

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"net"
	"os"
	"testing"
)

func TestSwayAdapter_GetWorkspaces(t *testing.T) {
	socketPath := "/tmp/test-sway-ipc.sock"
	os.Remove(socketPath)

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatalf("Failed to create test socket: %v", err)
	}
	defer listener.Close()
	defer os.Remove(socketPath)

	os.Setenv("SWAYSOCK", socketPath)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		reader := bufio.NewReader(conn)
		writer := bufio.NewWriter(conn)

		magic := make([]byte, 6)
		reader.Read(magic)

		sizeBuf := make([]byte, 4)
		reader.Read(sizeBuf)
		size := binary.LittleEndian.Uint32(sizeBuf)

		typeBuf := make([]byte, 4)
		reader.Read(typeBuf)

		payload := make([]byte, size)
		reader.Read(payload)

		workspaces := []map[string]interface{}{
			{
				"num":     1,
				"name":    "main",
				"visible": true,
				"focused": true,
				"urgent":  false,
			},
			{
				"num":     2,
				"name":    "work",
				"visible": false,
				"focused": false,
				"urgent":  false,
			},
		}

		response, _ := json.Marshal(workspaces)

		header := make([]byte, 14)
		copy(header[0:6], swayMagic)
		binary.LittleEndian.PutUint32(header[6:10], uint32(len(response)))
		binary.LittleEndian.PutUint32(header[10:14], 1)

		writer.Write(header)
		writer.Write(response)
		writer.Flush()
	}()

	adapter, err := NewSwayAdapter()
	if err != nil {
		t.Fatalf("Failed to create SwayAdapter: %v", err)
	}
	defer adapter.Close()

	workspaces, err := adapter.GetWorkspaces()
	if err != nil {
		t.Fatalf("GetWorkspaces failed: %v", err)
	}

	if len(workspaces) != 2 {
		t.Errorf("Expected 2 workspaces, got %d", len(workspaces))
	}

	if workspaces[0].ID != "1" {
		t.Errorf("Expected workspace ID 1, got %s", workspaces[0].ID)
	}

	if workspaces[0].Name != "main" {
		t.Errorf("Expected workspace name 'main', got %s", workspaces[0].Name)
	}

	if !workspaces[0].Visible {
		t.Error("Expected workspace 0 to be visible")
	}
}

func TestSwayAdapter_Name(t *testing.T) {
	socketPath := "/tmp/test-sway-ipc-name.sock"
	os.Remove(socketPath)

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatalf("Failed to create test socket: %v", err)
	}
	defer listener.Close()
	defer os.Remove(socketPath)

	os.Setenv("SWAYSOCK", socketPath)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
	}()

	adapter, err := NewSwayAdapter()
	if err != nil {
		t.Fatalf("Failed to create SwayAdapter: %v", err)
	}
	defer adapter.Close()

	if adapter.Name() != "sway" {
		t.Errorf("Expected name 'sway', got %s", adapter.Name())
	}
}
