package server

import (
	"encoding/binary"
	"net"
	"testing"
	"time"

	"kpi_software_dev_lab_3/server/internal/protocol"
)

// Тест перевіряє наскрізний сценарій однієї сесії через in-memory з'єднання.
func TestHandleConnEndToEnd(t *testing.T) {
	srv := New(":0")
	serverSide, clientSide := net.Pipe()
	defer clientSide.Close()

	go srv.handleConn(serverSide)

	// Крок 1: SETUP
	setupPayload := protocol.EncodeSetupPayload(3, []int32{1, 2, 3, 4})
	if err := protocol.WriteFrame(clientSide, protocol.Frame{Kind: protocol.CmdSetup, Payload: setupPayload}); err != nil {
		t.Fatalf("write setup: %v", err)
	}
	resp, err := protocol.ReadFrame(clientSide)
	if err != nil {
		t.Fatalf("read setup ack: %v", err)
	}
	if resp.Kind != protocol.RespAck {
		t.Fatalf("unexpected setup response kind: %d", resp.Kind)
	}

	// Крок 2: START
	if err := protocol.WriteFrame(clientSide, protocol.Frame{Kind: protocol.CmdStart, Payload: nil}); err != nil {
		t.Fatalf("write start: %v", err)
	}
	resp, err = protocol.ReadFrame(clientSide)
	if err != nil {
		t.Fatalf("read start ack: %v", err)
	}
	if resp.Kind != protocol.RespAck {
		t.Fatalf("unexpected start response kind: %d", resp.Kind)
	}

	// Крок 3: STATUS polling
	deadline := time.Now().Add(2 * time.Second)
	for {
		if time.Now().After(deadline) {
			t.Fatal("timeout waiting for done state")
		}
		if err := protocol.WriteFrame(clientSide, protocol.Frame{Kind: protocol.CmdStatus, Payload: nil}); err != nil {
			t.Fatalf("write status: %v", err)
		}
		resp, err = protocol.ReadFrame(clientSide)
		if err != nil {
			t.Fatalf("read status: %v", err)
		}
		if resp.Kind != protocol.RespStatus || len(resp.Payload) != 1 {
			t.Fatalf("unexpected status response: kind=%d payload=%v", resp.Kind, resp.Payload)
		}
		if resp.Payload[0] == protocol.StateDone {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Крок 4: RESULT
	if err := protocol.WriteFrame(clientSide, protocol.Frame{Kind: protocol.CmdResult, Payload: nil}); err != nil {
		t.Fatalf("write result: %v", err)
	}
	resp, err = protocol.ReadFrame(clientSide)
	if err != nil {
		t.Fatalf("read result: %v", err)
	}
	if resp.Kind != protocol.RespResult {
		t.Fatalf("unexpected result response kind: %d", resp.Kind)
	}
	if len(resp.Payload) != 8 {
		t.Fatalf("unexpected result payload length: %d", len(resp.Payload))
	}
	got := int64(binary.BigEndian.Uint64(resp.Payload))
	if got != 10 {
		t.Fatalf("result mismatch: got=%d want=10", got)
	}
}

