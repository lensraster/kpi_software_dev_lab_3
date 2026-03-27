package protocol

import (
	"bytes"
	"reflect"
	"testing"
)

// Тест перевіряє, що кадр правильно записується і читається назад.
func TestWriteReadFrameRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	want := Frame{Kind: CmdStatus, Payload: []byte{1, 2, 3}}

	if err := WriteFrame(&buf, want); err != nil {
		t.Fatalf("WriteFrame error: %v", err)
	}

	got, err := ReadFrame(&buf)
	if err != nil {
		t.Fatalf("ReadFrame error: %v", err)
	}

	if got.Kind != want.Kind || !bytes.Equal(got.Payload, want.Payload) {
		t.Fatalf("frame mismatch: got=%v want=%v", got, want)
	}
}

// Тест перевіряє кодування/декодування payload для SETUP.
func TestSetupPayloadRoundTrip(t *testing.T) {
	inputThreads := uint16(4)
	inputNumbers := []int32{-2, 0, 5, 7}

	payload := EncodeSetupPayload(inputThreads, inputNumbers)
	threads, numbers, err := DecodeSetupPayload(payload)
	if err != nil {
		t.Fatalf("DecodeSetupPayload error: %v", err)
	}

	if threads != inputThreads {
		t.Fatalf("threads mismatch: got=%d want=%d", threads, inputThreads)
	}
	if !reflect.DeepEqual(numbers, inputNumbers) {
		t.Fatalf("numbers mismatch: got=%v want=%v", numbers, inputNumbers)
	}
}

// Тест перевіряє, що помилковий payload коректно відхиляється.
func TestSetupPayloadInvalidLength(t *testing.T) {
	_, _, err := DecodeSetupPayload([]byte{0, 1, 0, 0, 0, 2, 0})
	if err == nil {
		t.Fatal("expected decode error for invalid payload length")
	}
}

