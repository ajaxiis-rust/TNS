package langpack

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

// Pool — базовый пул сида: имя файла результата и строки исходного пула.
type Pool struct {
	Name string
	Text []string
}

// TranslateFunc — слот перевода (модель): исходный текст → текст на языке пакета.
// Слот принадлежит станку и вызывается только сборкой пакета.
type TranslateFunc func(ctx context.Context, text string) (string, error)

// BatchTranslateFunc — слот перевода пачки строк одним вызовом модели (D-123):
// порядок и длина результата совпадают со входом.
type BatchTranslateFunc func(ctx context.Context, texts []string) ([]string, error)

// DefaultBatchSize — строк в одной пачке, когда BatchSize не задан.
const DefaultBatchSize = 32

// DefaultBuildTimeout — срок сборки, когда Timeout не задан (D-123): зависший
// вызов слота не держит сборку бесконечно.
const DefaultBuildTimeout = 10 * time.Minute

// BuildOptions — зависимости сборки: слоты перевода, размер пачки, срок и
// журнал сборки. Нулевое значение — сборка без перевода (passthrough),
// деградация без отказа.
type BuildOptions struct {
	Translate      TranslateFunc
	BatchTranslate BatchTranslateFunc
	BatchSize      int
	Timeout        time.Duration
	Log            io.Writer
}

// cyrillicLangs — языки пакетов с кириллической письменностью.
var cyrillicLangs = map[string]bool{"be": true, "bg": true, "mk": true, "ru": true, "sr": true, "uk": true}

// translateSeed — единственный шаг перевода станка: переводит строку сида на
// язык пакета одним голосом (D-15.1). Живёт только в сборке пакета — конвейер
// живого хода его не вызывает (см. TestBuildHasTranslate).
// Строка, уже написанная на языке пакета, слоту не отдаётся. Слот недоступен
// или отказал — деградация без отказа: строка остаётся как есть, в журнал
// сборки идёт пометка.
func translateSeed(ctx context.Context, s, lang string, opts BuildOptions) string {
	if s == "" || inLanguage(s, lang) {
		return s
	}
	if opts.Translate == nil {
		buildLog(opts.Log, "слот перевода недоступен: строка оставлена как есть")
		return s
	}
	out, err := opts.Translate(ctx, s)
	if err != nil {
		buildLog(opts.Log, "слот перевода отказал (%v): строка оставлена как есть", err)
		return s
	}
	if strings.TrimSpace(out) == "" {
		buildLog(opts.Log, "слот перевода вернул пустую строку: строка оставлена как есть")
		return s
	}
	return out
}

// translatePool переводит строки пула пачками (D-123): строки на языке пакета
// слоту не отдаются. Пачка уходит в слот пачки одним вызовом; слота пачки нет
// или он отказал — запасной путь по строке. Срок сборки проверяется между
// пачками и после последней.
func translatePool(ctx context.Context, text []string, lang string, opts BuildOptions) ([]string, error) {
	out := make([]string, len(text))
	var pending []int
	for i, s := range text {
		if s == "" || inLanguage(s, lang) {
			out[i] = s
			continue
		}
		pending = append(pending, i)
	}

	size := opts.BatchSize
	if size <= 0 {
		size = DefaultBatchSize
	}
	for start := 0; start < len(pending); start += size {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("langpack: build: %w", err)
		}
		end := start + size
		if end > len(pending) {
			end = len(pending)
		}
		idx := pending[start:end]
		lines := make([]string, len(idx))
		for j, k := range idx {
			lines[j] = text[k]
		}

		if opts.BatchTranslate != nil {
			res, err := opts.BatchTranslate(ctx, lines)
			if err == nil && len(res) != len(lines) {
				err = fmt.Errorf("слот вернул %d строк на %d", len(res), len(lines))
			}
			if err == nil {
				for j, k := range idx {
					out[k] = acceptTranslation(text[k], res[j], opts)
				}
				continue
			}
			buildLog(opts.Log, "слот перевода пачки отказал (%v): строки оставлены как есть", err)
			for _, k := range idx {
				out[k] = text[k]
			}
			continue
		}

		for _, k := range idx {
			out[k] = translateSeed(ctx, text[k], lang, opts)
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("langpack: build: %w", err)
	}
	return out, nil
}

// acceptTranslation принимает ответ слота пачки: пустая строка — деградация
// без отказа, исходная строка остаётся.
func acceptTranslation(src, out string, opts BuildOptions) string {
	if strings.TrimSpace(out) == "" {
		buildLog(opts.Log, "слот перевода вернул пустую строку: строка оставлена как есть")
		return src
	}
	return out
}

// inLanguage сообщает, что строка уже на языке пакета: буквы его письменности
// составляют не меньше половины всех букв строки. Такую строку слот не получает.
func inLanguage(s, lang string) bool {
	total, native := 0, 0
	for _, r := range s {
		if !unicode.IsLetter(r) {
			continue
		}
		total++
		if writtenIn(r, lang) {
			native++
		}
	}
	return total > 0 && native*2 >= total
}

// writtenIn — буква принадлежит письменности языка пакета.
func writtenIn(r rune, lang string) bool {
	if cyrillicLangs[lang] {
		return unicode.Is(unicode.Cyrillic, r)
	}
	return unicode.Is(unicode.Latin, r)
}

// buildLog пишет строку в журнал сборки; nil-журнал означает молчание.
func buildLog(w io.Writer, format string, args ...any) {
	if w == nil {
		return
	}
	fmt.Fprintf(w, "langpack build: "+format+"\n", args...)
}

// Build переводит базовые пулы сида одним проходом одним голосом и кладёт
// результат в каталог версии вместе с манифестом, обновляя указатель current.
func Build(ctx context.Context, packDir, version string, pools []Pool, opts BuildOptions) error {
	if err := validateVersion(version); err != nil {
		return err
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultBuildTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	base, err := LoadManifest(filepath.Join(packDir, "manifest.json"))
	if err != nil {
		return err
	}

	versionDir := filepath.Join(packDir, "versions", version)
	if err := os.MkdirAll(versionDir, 0o755); err != nil {
		return err
	}

	files := make(map[string]string, len(pools))
	for _, p := range pools {
		out, err := translatePool(ctx, p.Text, base.Lang, opts)
		if err != nil {
			return err
		}
		data := strings.Join(out, "\n")
		if data != "" {
			data += "\n"
		}
		name := filepath.Base(p.Name)
		path := filepath.Join(versionDir, name)
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			return err
		}
		sum, err := sha256File(path)
		if err != nil {
			return err
		}
		files[name] = sum
	}

	vm := Manifest{
		ID:         base.ID,
		Name:       base.Name,
		Lang:       base.Lang,
		Version:    version,
		Lemmatizer: base.Lemmatizer,
		Files:      files,
	}
	if err := writeManifest(filepath.Join(versionDir, "manifest.json"), &vm); err != nil {
		return err
	}
	return writeCurrent(packDir, version)
}
