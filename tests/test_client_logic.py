"""Unit-тести для клієнтської логіки без реального мережевого з'єднання."""

import struct
import unittest
from unittest.mock import patch

from client.client import ProtocolError, run_client
from client.protocol import (
    RESP_ACK,
    RESP_RESULT,
    RESP_STATUS,
    STATE_DONE,
)


class FakeConnFile:
    """Простий duplex file-like об'єкт: окремо для читання та для запису."""

    def __init__(self, incoming: bytes) -> None:
        self._incoming = incoming
        self._read_pos = 0
        self.written = bytearray()

    def read(self, n: int) -> bytes:
        """Повертає до n байтів з вхідного буфера відповідей сервера."""
        if self._read_pos >= len(self._incoming):
            return b""
        chunk = self._incoming[self._read_pos : self._read_pos + n]
        self._read_pos += len(chunk)
        return chunk

    def write(self, b: bytes) -> int:
        """Накопичує все, що клієнт записав у сокет."""
        self.written.extend(b)
        return len(b)

    def __enter__(self):
        return self

    def __exit__(self, exc_type, exc, tb):
        return False


class FakeSocket:
    """Контекстний менеджер, що імітує socket і повертає підготовлений потік."""

    def __init__(self, conn_file: FakeConnFile) -> None:
        self._conn_file = conn_file

    def settimeout(self, _timeout: float) -> None:
        return None

    def makefile(self, _mode: str, buffering: int = 0):
        return self._conn_file

    def __enter__(self):
        return self

    def __exit__(self, exc_type, exc, tb):
        return False


def _frame_bytes(kind: int, payload: bytes) -> bytes:
    """Допоміжна функція формує байти одного кадру для тестових сценаріїв."""
    body = bytes([kind]) + payload
    return struct.pack(">I", len(body)) + body


class ClientLogicTests(unittest.TestCase):
    """Перевіряє поведінку run_client на заздалегідь відомих відповідях сервера."""

    def test_run_client_success(self) -> None:
        """Сценарій успіху: ACK, ACK, STATUS(done), RESULT."""
        responses = (
            _frame_bytes(RESP_ACK, b"\x01")
            + _frame_bytes(RESP_ACK, b"\x02")
            + _frame_bytes(RESP_STATUS, bytes([STATE_DONE]))
            + _frame_bytes(RESP_RESULT, struct.pack(">q", 42))
        )
        fake_conn = FakeConnFile(responses)
        fake_socket = FakeSocket(fake_conn)

        with patch("client.client.socket.create_connection", return_value=fake_socket):
            result = run_client("127.0.0.1", 9090, 2, [10, 20, 12])
        self.assertEqual(result, 42)

    def test_run_client_requires_numbers(self) -> None:
        """Клієнт повинен відхиляти порожній масив до мережевого виклику."""
        with self.assertRaises(ValueError):
            run_client("127.0.0.1", 9090, 2, [])

    def test_run_client_bad_ack(self) -> None:
        """Якщо сервер повернув неочікуваний тип кадру — має бути ProtocolError."""
        responses = _frame_bytes(RESP_STATUS, b"\x00")
        fake_conn = FakeConnFile(responses)
        fake_socket = FakeSocket(fake_conn)

        with patch("client.client.socket.create_connection", return_value=fake_socket):
            with self.assertRaises(ProtocolError):
                run_client("127.0.0.1", 9090, 2, [1])


if __name__ == "__main__":
    unittest.main()

