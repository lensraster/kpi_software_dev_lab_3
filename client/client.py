"""CLI-клієнт для лабораторної роботи №4."""

from __future__ import annotations

import argparse
import socket
import time
from typing import List

try:
    # Імпорт для запуску як модуля пакета: python -m client.client
    from .protocol import (
        CMD_RESULT,
        CMD_SETUP,
        CMD_START,
        CMD_STATUS,
        RESP_ACK,
        RESP_ERROR,
        RESP_RESULT,
        RESP_STATUS,
        STATE_DONE,
        STATE_ERROR,
        Frame,
        decode_error_payload,
        decode_result_payload,
        decode_status_payload,
        encode_setup_payload,
        read_frame,
        write_frame,
    )
except ImportError:  # pragma: no cover
    # Імпорт для прямого запуску файлу: python client/client.py
    from protocol import (  # type: ignore
        CMD_RESULT,
        CMD_SETUP,
        CMD_START,
        CMD_STATUS,
        RESP_ACK,
        RESP_ERROR,
        RESP_RESULT,
        RESP_STATUS,
        STATE_DONE,
        STATE_ERROR,
        Frame,
        decode_error_payload,
        decode_result_payload,
        decode_status_payload,
        encode_setup_payload,
        read_frame,
        write_frame,
    )


class ProtocolError(RuntimeError):
    """Виняток для порушень прикладного протоколу або бізнес-логіки."""


def _expect_ack(conn_file, expected_command: int) -> None:
    """Очікує ACK на конкретну команду і перевіряє коректність відповіді."""
    frame = read_frame(conn_file)
    if frame.kind == RESP_ERROR:
        code, message = decode_error_payload(frame.payload)
        raise ProtocolError(f"server error {code}: {message}")
    if frame.kind != RESP_ACK:
        raise ProtocolError(f"expected ACK, got {frame.kind}")
    if frame.payload != bytes([expected_command]):
        raise ProtocolError("invalid ACK payload")


def run_client(host: str, port: int, threads: int, numbers: List[int]) -> int:
    """Виконує повний сценарій: SETUP -> START -> STATUS* -> RESULT."""
    if not numbers:
        raise ValueError("numbers list must not be empty")

    # Встановлюємо TCP-з'єднання з сервером і працюємо через file-like API для зручного читання.
    with socket.create_connection((host, port), timeout=5) as sock:
        sock.settimeout(5)
        with sock.makefile("rwb", buffering=0) as conn_file:
            write_frame(conn_file, Frame(CMD_SETUP, encode_setup_payload(threads, numbers)))
            _expect_ack(conn_file, CMD_SETUP)

            write_frame(conn_file, Frame(CMD_START, b""))
            _expect_ack(conn_file, CMD_START)

            # Опитуємо стан, поки сервер не завершить обчислення.
            deadline = time.time() + 10
            while True:
                if time.time() > deadline:
                    raise TimeoutError("computation timeout")
                write_frame(conn_file, Frame(CMD_STATUS, b""))
                frame = read_frame(conn_file)
                if frame.kind == RESP_ERROR:
                    code, message = decode_error_payload(frame.payload)
                    raise ProtocolError(f"server error {code}: {message}")
                if frame.kind != RESP_STATUS:
                    raise ProtocolError(f"expected STATUS, got {frame.kind}")
                state = decode_status_payload(frame.payload)
                if state == STATE_DONE:
                    break
                if state == STATE_ERROR:
                    raise ProtocolError("server returned error state")
                time.sleep(0.1)

            write_frame(conn_file, Frame(CMD_RESULT, b""))
            frame = read_frame(conn_file)
            if frame.kind == RESP_ERROR:
                code, message = decode_error_payload(frame.payload)
                raise ProtocolError(f"server error {code}: {message}")
            if frame.kind != RESP_RESULT:
                raise ProtocolError(f"expected RESULT, got {frame.kind}")
            return decode_result_payload(frame.payload)


def main() -> None:
    """Парсить аргументи CLI і запускає клієнтський сценарій."""
    parser = argparse.ArgumentParser(description="Python client for lab 4")
    parser.add_argument("--host", default="127.0.0.1", help="server host")
    parser.add_argument("--port", type=int, default=9090, help="server port")
    parser.add_argument("--threads", type=int, required=True, help="worker count")
    parser.add_argument(
        "--numbers",
        required=True,
        help='comma-separated int list, e.g. "1,2,3,-4"',
    )
    args = parser.parse_args()

    numbers = [int(x.strip()) for x in args.numbers.split(",") if x.strip()]
    result = run_client(args.host, args.port, args.threads, numbers)
    print(f"RESULT={result}")


if __name__ == "__main__":
    main()

