# Music Player

Десктопний музичний плеєр на Go. Переписаний з версії на Java/JavaFX.

## Вимоги

- Go 1.26 або новіший (старіший Go 1.21+ сам завантажить потрібну версію)
- компілятор C (`gcc`, наприклад з MSYS2), потрібен бібліотеці Fyne

## Запуск

У корені проєкту:

```bash
go run .
```

Перша збірка триває кілька хвилин.

## Збірка `.exe`

```bash
go build -ldflags "-H=windowsgui" -o music-player.exe .
```

## Тести

```bash
go test ./...
```

## Структура

- `main.go` — запуск застосунку
- `internal/ui` — вікно: плейлист і три скляні острівці над ним (Fyne)
- `internal/ui/widgets` — скляна панель, кнопка, повзунок, рядок треку
- `internal/ui/theme` — темна та світла теми, збереження вибору
- `internal/player` — плейлист і логіка перемикання треків
- `internal/audio` — відтворення (beep); MP3 і WAV декодуються бібліотекою,
  M4A та AAC — засобами Windows (Media Foundation), тому лише у Windows
- `internal/model` — опис треку
