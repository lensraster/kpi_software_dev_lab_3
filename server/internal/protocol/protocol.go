package protocol

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Константи команд, які клієнт може надсилати серверу.
const (
	CmdSetup  = 1
	CmdStart  = 2
	CmdStatus = 3
	CmdResult = 4
)

// Константи типів відповідей, які сервер надсилає клієнту.
const (
	RespAck    = 101
	RespStatus = 102
	RespResult = 103
	RespError  = 104
)

// Коди помилок прикладного рівня для уніфікованої обробки клієнтом.
const (
	ErrCodeBadRequest  = 400
	ErrCodeInvalidFlow = 409
	ErrCodeInternal    = 500
)

// Стан обчислення в межах конкретної клієнтської сесії.
const (
	StateIdle    = 0
	StateReady   = 1
	StateRunning = 2
	StateDone    = 3
	StateError   = 4
)

// Frame — універсальний контейнер повідомлення прикладного протоколу.
// Формат кадру: [4 байти довжини в Big-Endian][1 байт типу][payload].
type Frame struct {
	Kind    uint8
	Payload []byte
}

// ReadFrame читає один кадр з потоку та повертає його у структурованому вигляді.
func ReadFrame(r io.Reader) (Frame, error) {
	var lenBuf [4]byte
	if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
		return Frame{}, err
	}

	totalLen := binary.BigEndian.Uint32(lenBuf[:])
	if totalLen < 1 {
		return Frame{}, errors.New("invalid frame length")
	}

	body := make([]byte, totalLen)
	if _, err := io.ReadFull(r, body); err != nil {
		return Frame{}, err
	}

	return Frame{Kind: body[0], Payload: body[1:]}, nil
}

// WriteFrame серіалізує кадр у мережевий формат та записує його у потік.
func WriteFrame(w io.Writer, frame Frame) error {
	totalLen := uint32(1 + len(frame.Payload))
	buf := make([]byte, 4+totalLen)
	binary.BigEndian.PutUint32(buf[:4], totalLen)
	buf[4] = frame.Kind
	copy(buf[5:], frame.Payload)
	_, err := w.Write(buf)
	return err
}

// EncodeSetupPayload кодує налаштування обчислення та вхідний масив.
// Формат: [2 байти threads][4 байти n][n * 4 байти int32], все в Big-Endian.
func EncodeSetupPayload(threads uint16, numbers []int32) []byte {
	buf := make([]byte, 2+4+len(numbers)*4)
	binary.BigEndian.PutUint16(buf[0:2], threads)
	binary.BigEndian.PutUint32(buf[2:6], uint32(len(numbers)))
	offset := 6
	for _, n := range numbers {
		binary.BigEndian.PutUint32(buf[offset:offset+4], uint32(n))
		offset += 4
	}
	return buf
}

// DecodeSetupPayload декодує payload команди SETUP та перевіряє консистентність.
func DecodeSetupPayload(payload []byte) (uint16, []int32, error) {
	if len(payload) < 6 {
		return 0, nil, errors.New("setup payload too short")
	}
	threads := binary.BigEndian.Uint16(payload[0:2])
	n := binary.BigEndian.Uint32(payload[2:6])
	expected := int(6 + n*4)
	if len(payload) != expected {
		return 0, nil, fmt.Errorf("invalid setup payload length: got %d expected %d", len(payload), expected)
	}
	nums := make([]int32, n)
	offset := 6
	for i := 0; i < int(n); i++ {
		nums[i] = int32(binary.BigEndian.Uint32(payload[offset : offset+4]))
		offset += 4
	}
	return threads, nums, nil
}

// EncodeErrorPayload формує payload повідомлення про помилку.
func EncodeErrorPayload(code uint16, msg string) []byte {
	msgBytes := []byte(msg)
	buf := make([]byte, 2+2+len(msgBytes))
	binary.BigEndian.PutUint16(buf[0:2], code)
	binary.BigEndian.PutUint16(buf[2:4], uint16(len(msgBytes)))
	copy(buf[4:], msgBytes)
	return buf
}

// DecodeErrorPayload парсить payload помилки у структуровані дані.
func DecodeErrorPayload(payload []byte) (uint16, string, error) {
	if len(payload) < 4 {
		return 0, "", errors.New("error payload too short")
	}
	code := binary.BigEndian.Uint16(payload[0:2])
	msgLen := int(binary.BigEndian.Uint16(payload[2:4]))
	if len(payload) != 4+msgLen {
		return 0, "", errors.New("error payload invalid length")
	}
	return code, string(payload[4:]), nil
}

