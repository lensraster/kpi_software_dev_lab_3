# kpi_software_dev_lab_3

Клієнт-серверний застосунок для ЛР №4:
- сервер на Go (`server/`)
- клієнт на Python (`client/`)
- unit-тести для обох частин
- звіт у `REPORT.md`

## Швидкий старт

1. Запуск Go-тестів:
   - `go -C server test ./...`
2. Запуск Python-тестів:
   - `python3 -m unittest discover -s tests -v`
3. Запуск сервера:
   - `go -C server run ./cmd/server`
4. Запуск клієнта:
   - `python3 -m client.client --host 127.0.0.1 --port 9090 --threads 3 --numbers "1,2,3,4,5"`

