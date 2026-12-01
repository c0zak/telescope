# Независимая методическая проверка — Галлей

Источник: разбор первых записей `raw/camera-tests.jsonl`, без дополнительного открытия устройств.

| Режим | Requested / negotiated FPS | Dequeued | Wall, s | Timestamp span, s | FPS all timestamps | FPS after first 5 buffers | Median interval |
|---|---:|---:|---:|---:|---:|---:|---:|
| MJPG 1920×1080 | 30 / 30 | 150 | 9.693120 | 9.084038 | 16.402397 | 16.666642 | 60.000 ms |
| MJPG 1280×1024 | 30 / 30 | 150 | 9.471616 | 9.108003 | 16.359239 | 16.658981 | 60.001 ms |

Первый интервал соответственно 204.022 и 224.019 ms; sequence gaps 0. Отклонение от 30 не объясняется только startup: интервалы около 60 ms сохраняются после прогрева.

Timestamp flags — `ts-monotonic, ts-src-soe`. Это cadence по V4L2 buffer timestamps, не измерение host-delivery latency или end-to-end delay. Причина по этим запускам не локализована. Уникальность изображений и отсутствие скрытых потерь до V4L2 не доказаны.

Wall-time содержит startup и не используется как знаменатель `steady_fps_skip5`. Метрика полного timestamp-окна: `(N − 1) / (ts[-1] − ts[0])`; после исключения первых 5 буферов: `(N − 6) / (ts[-1] − ts[5])`.

Проверять отдельно error flags и short buffers: `seq_gaps=0` и `rc=0` не означают, что все кадры пригодны. CPU streaming-to-`/dev/null` не включает MJPEG decode/Go pipeline. Короткий capture не доказывает фокус, качество ROI, совместную работу с командами Arduino или длительную устойчивость USB.
