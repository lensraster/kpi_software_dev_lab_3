"""Модуль прикладного протоколу для Python-клієнта."""

from __future__ import annotations

import struct
from dataclasses import dataclass
from typing import BinaryIO, List, Tuple

# Команди клієнта.
CMD_SETUP = 1
CMD_START = 2
CMD_STATUS = 3
CMD_RESULT = 4

# Типи відповідей сервера.
RESP_ACK = 101
RESP_STATUS = 102
RESP_RESULT = 103
RESP_ERROR = 104

# Стани обчислення.
STATE_IDLE = 0
STATE_READY = 1
STATE_RUNNING = 2
STATE_DONE = 3
STATE_ERROR = 4


@dataclass
class Frame:
    """Універсальний кадр прикладного протоколу."""

    kind: int
    payload: bytes


def write_frame(writer: BinaryIO, frame: Frame) -> None:
    """Серіалізує кадр у мережевий формат і записує у потік."""
    body = bytes([frame.kind]) + frame.payload
    packet = struct.pack(">I", len(body)) + body
    writer.write(packet)


def read_exact(reader: BinaryIO, n: int) -> bytes:
    """Зчитує рівно n байтів або кидає EOFError."""
    data = reader.read(n)
    if data is None or len(data) != n:
        raise EOFError("unexpected end of stream")
    return data


def read_frame(reader: BinaryIO) -> Frame:
    """Десеріалізує один кадр із потоку."""
    raw_len = read_exact(reader, 4)
    (length,) = struct.unpack(">I", raw_len)
    if length < 1:
        raise ValueError("invalid frame length")
    body = read_exact(reader, length)
    return Frame(kind=body[0], payload=body[1:])


def encode_setup_payload(threads: int, numbers: List[int]) -> bytes:
    """Кодує payload для команди SETUP у Big-Endian."""
    payload = struct.pack(">HI", threads, len(numbers))
    for n in numbers:
        payload += struct.pack(">i", n)
    return payload


def decode_status_payload(payload: bytes) -> int:
    """Парсить payload відповіді STATUS."""
    if len(payload) != 1:
        raise ValueError("invalid status payload")
    return payload[0]


def decode_result_payload(payload: bytes) -> int:
    """Парсить payload відповіді RESULT."""
    if len(payload) != 8:
        raise ValueError("invalid result payload")
    (value,) = struct.unpack(">q", payload)
    return value


def decode_error_payload(payload: bytes) -> Tuple[int, str]:
    """Парсить payload відповіді ERROR."""
    if len(payload) < 4:
        raise ValueError("invalid error payload")
    code, msg_len = struct.unpack(">HH", payload[:4])
    if len(payload) != 4 + msg_len:
        raise ValueError("invalid error payload size")
    return code, payload[4:].decode("utf-8")

