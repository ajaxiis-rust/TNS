package workshop_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"tns65/internal/db"
	"tns65/internal/testkit"
	"tns65/internal/workshop"
)

// TestValidateDigest — D-025: проверка 5–6 предложений живёт в мастерской.
func TestValidateDigest(t *testing.T) {
	if err := workshop.ValidateDigest("Раз. Два. Три. Четыре. Пять."); err != nil {
		t.Fatalf("ValidateDigest(5) = %v, want nil", err)
	}
	for _, text := range []string{"Раз. Два. Три.", "Р. Д. Т. Ч. П. Ш. С."} {
		if err := workshop.ValidateDigest(text); !errors.Is(err, workshop.ErrDigestSentences) {
			t.Fatalf("ValidateDigest(%q) = %v, want ErrDigestSentences", text, err)
		}
	}
}

// TestEditorRejectsShortDigest — D-025: Редактор не пишет дайджест вне 5–6
// предложений ни в book_chapters, ни версией текста.
func TestEditorRejectsShortDigest(t *testing.T) {
	workshop.SetLemmatizer(fakeEditLemmatizer{forms: editorLexicon()})
	defer workshop.SetLemmatizer(nil)

	dir := t.TempDir()
	worldPath := filepath.Join(dir, "world(a).db")
	newDB(t, worldPath, "world", "shared")
	world, err := db.OpenWriterAs(worldPath, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(world): %v", err)
	}
	defer world.Close()

	insertEditorChapter(t, world, 1)
	insertEditorText(t, world, 1, 1, "Иван шёл по этому городу и увидел ёлку.")

	slot := testkit.NewFakeSlot()
	slot.SetResponse(workshop.EditorRole, `{"edits":[]}`)
	slot.SetResponse(workshop.EditorDigestRole, `{"summary":"Иван шёл. Город спал. Ночь пришла."}`)

	if _, err := workshop.EditChapter(context.Background(), world, slot, 1); !errors.Is(err, workshop.ErrDigestSentences) {
		t.Fatalf("EditChapter(3 предложения) = %v, want ErrDigestSentences", err)
	}

	var digest sql.NullString
	if err := world.QueryRow(`SELECT digest FROM book_chapters WHERE id = 1`).Scan(&digest); err != nil {
		t.Fatalf("SELECT digest: %v", err)
	}
	if digest.Valid {
		t.Fatalf("дайджест записан мимо проверки: %q", digest.String)
	}
	var versions int
	if err := world.QueryRow(`SELECT COUNT(*) FROM book_text WHERE chapter_id = 1 AND edited_by = 'editor'`).Scan(&versions); err != nil {
		t.Fatalf("COUNT book_text: %v", err)
	}
	if versions != 0 {
		t.Fatalf("версий Редактора = %d, want 0 при отказе дайджеста", versions)
	}
}
