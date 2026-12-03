# Camera Split: запуск клиента

Проверено03.12.2026 в23:10:29MSK: **worker/daemon не запущен**. Нет camera-split процессов, Unix listeners и worker.sock в XDG runtime/cache fallback. Проверка только через /proc, ss и stat; даже --worker-status не запускался, чтобы не создавать runtime directory.

На jumper в терминале desktop-сеанса:

```sh
/tmp/camera-split-smoke-s_0wehjr/camera-split
```

Файл существует и executable, SHA256 `afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`,32 662 632Б. Ярлыки/пользовательские launch scripts не найдены. По исходникам обычный GUI использует ConnectOrStart и сам запускает worker при отсутствии. Физический capture начинается после «Запустить». Уже действующий worker подключается без повторного запуска capture.

[Raw status](raw/status.json), [точный read-only script](raw/status-readonly.py). GUI/worker/capture не запускались; файлы target, network settings, Mount Service/RPC/TTY/моторы не затрагивались. Путь /tmp временный.
