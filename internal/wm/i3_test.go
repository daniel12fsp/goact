package wm

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"net"
	"os"
	"testing"
)

func TestI3Adapter_GetWorkspaces(t *testing.T) {
	socketPath := "/tmp/test-i3-ipc.sock"
	os.Remove(socketPath)

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatalf("Failed to create test socket: %v", err)
	}
	defer listener.Close()
	defer os.Remove(socketPath)

	os.Setenv("I3SOCK", socketPath)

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
				"name":    "workspace1",
				"visible": true,
				"focused": false,
				"urgent":  false,
			},
			{
				"num":     2,
				"name":    "workspace2",
				"visible": false,
				"focused": false,
				"urgent":  true,
			},
		}

		response, _ := json.Marshal(workspaces)

		header := make([]byte, 14)
		copy(header[0:6], i3Magic)
		binary.LittleEndian.PutUint32(header[6:10], uint32(len(response)))
		binary.LittleEndian.PutUint32(header[10:14], 1)

		writer.Write(header)
		writer.Write(response)
		writer.Flush()
	}()

	adapter, err := NewI3Adapter()
	if err != nil {
		t.Fatalf("Failed to create I3Adapter: %v", err)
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

	if workspaces[0].Name != "workspace1" {
		t.Errorf("Expected workspace name 'workspace1', got %s", workspaces[0].Name)
	}

	if !workspaces[0].Visible {
		t.Error("Expected workspace 0 to be visible")
	}

	if !workspaces[1].Urgent {
		t.Error("Expected workspace 1 to be urgent")
	}
}

func TestI3Adapter_Name(t *testing.T) {
	socketPath := "/tmp/test-i3-ipc-name.sock"
	os.Remove(socketPath)

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatalf("Failed to create test socket: %v", err)
	}
	defer listener.Close()
	defer os.Remove(socketPath)

	os.Setenv("I3SOCK", socketPath)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
	}()

	adapter, err := NewI3Adapter()
	if err != nil {
		t.Fatalf("Failed to create I3Adapter: %v", err)
	}
	defer adapter.Close()

	if adapter.Name() != "i3" {
		t.Errorf("Expected name 'i3', got %s", adapter.Name())
	}
}

func TestWorkspaceSwitchCommand_Number(t *testing.T) {
	cmd, err := workspaceSwitchCommand("2")
	if err != nil {
		t.Fatalf("workspaceSwitchCommand() returned error: %v", err)
	}
	if cmd != "workspace number 2" {
		t.Fatalf("expected 'workspace number 2', got %q", cmd)
	}
}

func TestWorkspaceSwitchCommand_Name(t *testing.T) {
	cmd, err := workspaceSwitchCommand("2:web")
	if err != nil {
		t.Fatalf("workspaceSwitchCommand() returned error: %v", err)
	}
	if cmd != "workspace \"2:web\"" {
		t.Fatalf("expected 'workspace \"2:web\"', got %q", cmd)
	}
}

func TestWorkspaceSwitchCommand_Empty(t *testing.T) {
	if _, err := workspaceSwitchCommand("   "); err == nil {
		t.Fatal("expected error for empty workspace target")
	}
}
