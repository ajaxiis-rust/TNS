package testkit

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"testing"

	"tns65/internal/db"
)

// baseDDL — схема фикстурной полки: таблицы narratives/verses/patterns/characters
// и векторы dim = 1024, как в поставляемых base.<lang>.db (schema/base 0001+0003
// и schema/shared 0002 до их удаления из движка). Базу печёт внешний инструмент,
// в игре она только читается, поэтому тесты читающего пути строят фикстуру здесь.
const baseDDL = `
CREATE TABLE IF NOT EXISTS narratives (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    arc_summary TEXT NOT NULL,
    lang TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS verses (
    id INTEGER PRIMARY KEY,
    narrative_id INTEGER NOT NULL REFERENCES narratives(id),
    text TEXT NOT NULL,
    lang TEXT NOT NULL,
    ord INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS patterns (
    id INTEGER PRIMARY KEY,
    narrative_id INTEGER NOT NULL REFERENCES narratives(id),
    kind TEXT NOT NULL,
    text TEXT NOT NULL,
    lang TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS characters (
    id INTEGER PRIMARY KEY,
    narrative_id INTEGER NOT NULL REFERENCES narratives(id),
    name TEXT NOT NULL,
    traits_json TEXT NOT NULL,
    lang TEXT NOT NULL DEFAULT 'en'
);
CREATE TABLE IF NOT EXISTS vectors (
    id INTEGER PRIMARY KEY,
    owner_table TEXT NOT NULL,
    owner_id INTEGER NOT NULL,
    model TEXT NOT NULL,
    dim INTEGER NOT NULL CHECK (dim = 1024),
    lang TEXT NOT NULL,
    source_text TEXT NOT NULL,
    vec BLOB NOT NULL,
    created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_vectors_owner ON vectors(owner_table, owner_id);
`

// BaseSchema возвращает DDL фикстурной полки (та же схема, что была в
// schema/base 0001+0003 и schema/shared 0002 до их удаления из движка).
func BaseSchema() string { return baseDDL }

// BaseFixture создаёт в dir фикстурную base.db (один нарратив и его вектор
// dim=1024) с sha256-суммой рядом, как у поставляемой полки; возвращает путь.
func BaseFixture(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "base.db")
	w, err := db.OpenWriter(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Exec(BaseSchema()); err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	res, err := w.Exec(`INSERT INTO narratives (name, arc_summary, lang, created_at) VALUES (?,?,?,?)`,
		"fixture", "arc", "ru", "2026-01-01T00:00:00Z")
	if err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	vec := make([]float32, EmbedDim)
	vec[0] = 1
	if _, err := w.Exec(`INSERT INTO vectors (owner_table, owner_id, model, dim, lang, source_text, vec, created_at) VALUES (?,?,?,?,?,?,?,?)`,
		"narratives", id, "bge-m3", EmbedDim, "ru", "arc", float32Blob(vec), "2026-01-01T00:00:00Z"); err != nil {
		_ = w.Close()
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if err := os.WriteFile(path+".sha256", []byte(hex.EncodeToString(sum[:])+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func float32Blob(vec []float32) []byte {
	buf := make([]byte, len(vec)*4)
	for i, v := range vec {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(v))
	}
	return buf
}
