package server

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"kpi_software_dev_lab_3/server/internal/compute"
	"kpi_software_dev_lab_3/server/internal/protocol"
)

// SessionState зберігає стан однієї клієнтської сесії.
type SessionState struct {
	mu      sync.Mutex
	threads int
	numbers []int32
	state   uint8
	result  int64
	lastErr string
}

// NewSessionState створює сесію зі стартовим станом Idle.
func NewSessionState() *SessionState {
	return &SessionState{state: protocol.StateIdle}
}

// Server інкапсулює конфігурацію TCP-сервера.
type Server struct {
	addr string
}

// New створює новий сервер з вказаною адресою слухача.
func New(addr string) *Server {
	return &Server{addr: addr}
}

// Start запускає сервер та обробляє підключення, доки контекст не буде скасовано.
func (s *Server) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	// Окремий watcher для контрольованого завершення за контекстом.
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		go s.handleConn(conn)
	}
}

// handleConn обслуговує команди конкретного клієнта до закриття з'єднання.
func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()
	state := NewSessionState()

	for {
		_ = conn.SetReadDeadline(time.Now().Add(120 * time.Second))
		frame, err := protocol.ReadFrame(conn)
		if err != nil {
			return
		}
		if err := s.dispatch(conn, state, frame); err != nil {
			log.Printf("dispatch error: %v", err)
			_ = protocol.WriteFrame(conn, protocol.Frame{
				Kind:    protocol.RespError,
				Payload: protocol.EncodeErrorPayload(protocol.ErrCodeInternal, "internal server error"),
			})
			return
		}
	}
}

// dispatch маршрутизує команду клієнта до конкретного обробника.
func (s *Server) dispatch(conn net.Conn, st *SessionState, frame protocol.Frame) error {
	switch frame.Kind {
	case protocol.CmdSetup:
		return s.handleSetup(conn, st, frame.Payload)
	case protocol.CmdStart:
		return s.handleStart(conn, st)
	case protocol.CmdStatus:
		return s.handleStatus(conn, st)
	case protocol.CmdResult:
		return s.handleResult(conn, st)
	default:
		return protocol.WriteFrame(conn, protocol.Frame{
			Kind:    protocol.RespError,
			Payload: protocol.EncodeErrorPayload(protocol.ErrCodeBadRequest, "unknown command"),
		})
	}
}

// handleSetup приймає масив та параметри обчислень, переводячи сесію у стан Ready.
func (s *Server) handleSetup(conn net.Conn, st *SessionState, payload []byte) error {
	threads, nums, err := protocol.DecodeSetupPayload(payload)
	if err != nil {
		return protocol.WriteFrame(conn, protocol.Frame{
			Kind:    protocol.RespError,
			Payload: protocol.EncodeErrorPayload(protocol.ErrCodeBadRequest, "invalid setup payload"),
		})
	}
	if len(nums) == 0 {
		return protocol.WriteFrame(conn, protocol.Frame{
			Kind:    protocol.RespError,
			Payload: protocol.EncodeErrorPayload(protocol.ErrCodeBadRequest, "numbers array must not be empty"),
		})
	}

	st.mu.Lock()
	st.threads = int(threads)
	st.numbers = nums
	st.state = protocol.StateReady
	st.result = 0
	st.lastErr = ""
	st.mu.Unlock()

	return protocol.WriteFrame(conn, protocol.Frame{
		Kind:    protocol.RespAck,
		Payload: []byte{protocol.CmdSetup},
	})
}

// handleStart запускає обчислення у фоновій горутині, не блокуючи клієнта.
func (s *Server) handleStart(conn net.Conn, st *SessionState) error {
	st.mu.Lock()
	if st.state != protocol.StateReady && st.state != protocol.StateDone {
		st.mu.Unlock()
		return protocol.WriteFrame(conn, protocol.Frame{
			Kind:    protocol.RespError,
			Payload: protocol.EncodeErrorPayload(protocol.ErrCodeInvalidFlow, "SETUP required before START"),
		})
	}
	st.state = protocol.StateRunning
	nums := append([]int32(nil), st.numbers...)
	workers := st.threads
	st.mu.Unlock()

	go func() {
		// Паніка не повинна завершувати сервер; переводимо сесію в Error.
		defer func() {
			if r := recover(); r != nil {
				st.mu.Lock()
				st.state = protocol.StateError
				st.lastErr = fmt.Sprintf("panic: %v", r)
				st.mu.Unlock()
			}
		}()
		res := compute.ParallelSum(nums, workers)
		st.mu.Lock()
		st.result = res
		st.state = protocol.StateDone
		st.mu.Unlock()
	}()

	return protocol.WriteFrame(conn, protocol.Frame{
		Kind:    protocol.RespAck,
		Payload: []byte{protocol.CmdStart},
	})
}

// handleStatus повертає поточний стан обчислення для цієї клієнтської сесії.
func (s *Server) handleStatus(conn net.Conn, st *SessionState) error {
	st.mu.Lock()
	state := st.state
	st.mu.Unlock()
	return protocol.WriteFrame(conn, protocol.Frame{
		Kind:    protocol.RespStatus,
		Payload: []byte{state},
	})
}

// handleResult повертає фінальний результат, якщо обчислення завершено.
func (s *Server) handleResult(conn net.Conn, st *SessionState) error {
	st.mu.Lock()
	defer st.mu.Unlock()

	if st.state == protocol.StateError {
		return protocol.WriteFrame(conn, protocol.Frame{
			Kind:    protocol.RespError,
			Payload: protocol.EncodeErrorPayload(protocol.ErrCodeInternal, st.lastErr),
		})
	}
	if st.state != protocol.StateDone {
		return protocol.WriteFrame(conn, protocol.Frame{
			Kind:    protocol.RespError,
			Payload: protocol.EncodeErrorPayload(protocol.ErrCodeInvalidFlow, "result is not ready yet"),
		})
	}

	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(st.result))
	return protocol.WriteFrame(conn, protocol.Frame{
		Kind:    protocol.RespResult,
		Payload: buf,
	})
}

