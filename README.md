### YA URL SHORTENER

Учебный сокращатель ссылок.
## Запуск
Для использования быстрых команд понадобится [justfile](https://github.com/casey/just).
`just run` - быстрый запуск в докере
`just sqlc-generate` - генерация репозиторных файлов с помощью [sqlc](https://sqlc.dev/)
`just test` - запуск юнит-тестов
`just lint` - запуск линтера


### Profiler

Нагрузка: `GET /api/user/urls` через `hey`. Профили: `profiles/base.pprof` → `profiles/result.pprof`.

Оптимизация: переиспользование `gzip.Writer` через `sync.Pool` в middleware сжатия.

Сравнение (`alloc_space`, отрицательное = меньше аллокаций):

```bash
go tool pprof -top -alloc_space -diff_base=profiles/base.pprof profiles/result.pprof
```

| Δ flat | Функция |
|-------:|---------|
| **-6436 MB** | `compress/flate.newFastEnc`
| **-5195 MB** | `compress/flate.(*fastGen).reset`
| **-4347 MB** | `compress/flate.NewWriter`
| **-1055 MB** | `compress/flate.(*compressor).init`
| **≈ −16.9 GB** | суммарно по diff

Профили лежат в `profiles/`.
