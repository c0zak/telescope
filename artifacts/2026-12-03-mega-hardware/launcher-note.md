# Запуск WASD — проверенная команда

В терминале рабочего стола Ubuntu на jumper:

```sh
/tmp/eq3-mega-host-1.3.0-cb6rggws/wasd --socket /run/user/1000/eq3-mega-1.3.0/mount.sock
```

Подготовлен canonical WASD0.2.3, SHA256 `10020ca97e0264f93a9c7d9b27c3d0aa9eb709866d30874ebe925aa2d8764fe0`,38 201 576Б, mode0700. Target SHA совпал; --version и --help вернули0. Файл добавлен новым именем в существующий private0700 stage; старые версии/config/launcher не перезаписывались. Найденных пользовательских ярлыков/скриптов WASD не было.

Mount Service PID70647 существует и слушает указанный socket; это проверено через /proc и ss без RPC. [Read-only inventory](raw/wasd-startup-inventory.json), [stage/CLI proof](raw/wasd-launch-stage.json). GUI не запускался, TTY/RPC не открывались, daemon не останавливался и не перенастраивался. Эта команда открывает GUI по действию пользователя и не является тестом движения. /tmp файлы могут исчезнуть после перезагрузки.
