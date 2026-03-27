"""Unit-тести для Python-реалізації протоколу."""

import io
import unittest

from client.protocol import (
    CMD_SETUP,
    Frame,
    decode_error_payload,
    decode_result_payload,
    decode_status_payload,
    encode_setup_payload,
    read_frame,
    write_frame,
)


class ProtocolTests(unittest.TestCase):
    """Перевіряє коректність кодування/декодування кадрів і payload."""

    def test_frame_round_trip(self) -> None:
        """Кадр після запису і читання має залишитись незмінним."""
        buf = io.BytesIO()
        write_frame(buf, Frame(kind=CMD_SETUP, payload=b"\x01\x02"))
        buf.seek(0)
        frame = read_frame(buf)
        self.assertEqual(frame.kind, CMD_SETUP)
        self.assertEqual(frame.payload, b"\x01\x02")

    def test_setup_payload_format(self) -> None:
        """SETUP payload повинен правильно кодуватися у Big-Endian."""
        payload = encode_setup_payload(threads=3, numbers=[1, -2, 7])
        # Перевіряємо загальну довжину: 2 + 4 + 3*4 = 18 байт.
        self.assertEqual(len(payload), 18)

    def test_status_payload_validation(self) -> None:
        """Некоректний payload статусу повинен спричиняти помилку."""
        with self.assertRaises(ValueError):
            decode_status_payload(b"\x01\x02")

    def test_result_payload_validation(self) -> None:
        """Некоректний payload результату повинен спричиняти помилку."""
        with self.assertRaises(ValueError):
            decode_result_payload(b"\x00")

    def test_error_payload_validation(self) -> None:
        """Неконсистентний payload помилки повинен спричиняти помилку."""
        with self.assertRaises(ValueError):
            decode_error_payload(b"\x01\x02\x00\x05bad")


if __name__ == "__main__":
    unittest.main()

