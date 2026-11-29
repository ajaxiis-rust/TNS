package webapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"tns65/internal/db"
	"tns65/internal/turn"
)

// seedFinaleLayer кладёт слой finale героя хэндлом core — так же, как стадия
// finale конвейера.
func seedFinaleLayer(t *testing.T, path, payload string) {
	t.Helper()
	core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
	if err != nil {
		t.Fatalf("OpenWriterAs(core): %v", err)
	}
	defer core.Close()
	if _, err := core.Exec("character_layers",
		`INSERT INTO character_layers (character_id, layer, payload_json) VALUES (0, 'finale', ?)`,
		payload); err != nil {
		t.Fatalf("INSERT character_layers: %v", err)
	}
}

// TestFinaleHandler — «Проверка» T-26-09: выбор применяется к базе мира (accept
// пишет эпилог и метку пика, слой finale меняется), без открытого меню — 409.
func TestFinaleHandler(t *testing.T) {
	t.Run("accept пишет эпилог и метку пика", func(t *testing.T) {
		path := seedChatWorld(t)
		seedFinaleLayer(t, path, `{"farewell":true}`)

		const epilogue = "И жили они долго и счастливо."
		const peak = "Сцена с печатью в таверне."
		body := `{"world":"alpha","path":"accept","epilogue":"` + epilogue + `","peak":"` + peak + `"}`
		rr := chatRequest(t, testSvc.handleFinale, http.MethodPost, finalePath, body)
		if rr.Code != http.StatusOK {
			t.Fatalf("POST %s: status = %d, want 200; body=%s", finalePath, rr.Code, rr.Body.String())
		}

		var out finaleResponse
		if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
			t.Fatalf("bad JSON: %v", err)
		}
		if out.Finale.Choice != turn.FinaleAccept || out.Finale.Open || out.Finale.ChapterID == 0 {
			t.Fatalf("finale = %+v, want выбор accept при закрытом меню", out.Finale)
		}

		core, err := db.OpenWriterAs(path, db.DBWorld, db.WriterCore, nil)
		if err != nil {
			t.Fatalf("OpenWriterAs(core): %v", err)
		}
		defer core.Close()

		var kind string
		if err := core.QueryRow(`SELECT kind FROM book_chapters WHERE id = ?`, out.Finale.ChapterID).Scan(&kind); err != nil {
			t.Fatalf("SELECT book_chapters: %v", err)
		}
		if kind != "epilogue" {
			t.Fatalf("вид главы = %q, want epilogue", kind)
		}
		var note string
		if err := core.QueryRow(
			`SELECT note FROM book_peaks WHERE chapter_id = ?`, out.Finale.ChapterID).Scan(&note); err != nil {
			t.Fatalf("SELECT book_peaks: %v", err)
		}
		if note != peak {
			t.Fatalf("метка пика = %q, want %q", note, peak)
		}

		var raw string
		if err := core.QueryRow(
			`SELECT payload_json FROM character_layers WHERE character_id = 0 AND layer = 'finale'`).Scan(&raw); err != nil {
			t.Fatalf("SELECT character_layers: %v", err)
		}
		var menu turn.FinaleMenu
		if err := json.Unmarshal([]byte(raw), &menu); err != nil {
			t.Fatalf("разбор слоя finale: %v", err)
		}
		if menu.Choice != turn.FinaleAccept || menu.Open {
			t.Fatalf("слой finale = %+v, want выбор accept при закрытом меню", menu)
		}
	})

	t.Run("меню не открыто — 409", func(t *testing.T) {
		seedChatWorld(t)
		body := `{"world":"alpha","path":"accept","epilogue":"эпилог"}`
		rr := chatRequest(t, testSvc.handleFinale, http.MethodPost, finalePath, body)
		if rr.Code != http.StatusConflict {
			t.Fatalf("POST %s без меню: status = %d, want 409; body=%s", finalePath, rr.Code, rr.Body.String())
		}
		var bodyErr errorBody
		if err := json.Unmarshal(rr.Body.Bytes(), &bodyErr); err != nil {
			t.Fatalf("bad JSON: %v", err)
		}
		if bodyErr.Error.Code != codeConflict {
			t.Fatalf("код ошибки = %q, want %q", bodyErr.Error.Code, codeConflict)
		}
	})
}
