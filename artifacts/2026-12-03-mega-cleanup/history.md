# История до очистки

Первый локальный baseline commit: **`d4396d2393add0c80ca8fbec93664a14697a6580`**. Он сохраняет прежние source/artifacts до удаления исторических каталогов. Новые ignored toolchains/dependencies/caches и secrets не добавлялись; legacy tracked .build paths были унаследованы из Init в baseline и удалены вторым шагом. Текущая точка входа — [STATE.md](STATE.md), список удаления — [cleanup-plan.md](cleanup-plan.md).

Для чтения полного UART/bootloader evidence без изменения working tree:

```sh
git show d4396d2393add0c80ca8fbec93664a14697a6580:artifacts/2026-12-02-mega-uart-check/report.md
```

Другие имена исторических каталогов:

```sh
git ls-tree --name-only d4396d2393add0c80ca8fbec93664a14697a6580:artifacts
```

Чтобы сохранить отдельный каталог для просмотра вне актуального дерева:

```sh
git archive --format=tar --output=/tmp/telescope-history.tar d4396d2393add0c80ca8fbec93664a14697a6580 artifacts/2026-12-02-mega-uart-check
```

Архив извлекать в отдельный пустой каталог; не требуется возвращать старые инструкции и binaries в текущий workspace. Эти команды — справка, не выполненные нами действия. Snapshot сохраняет исторические результаты, но не превращает нынешний candidate 1.2.1 или новый PWM/NTC plan в validated release.
