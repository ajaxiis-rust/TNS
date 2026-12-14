package turn

import (
	"context"
	"sync"
	"testing"

	"tns65/internal/llmparams"
	"tns65/internal/models"
	"tns65/internal/testkit"
)

// paramsProseSlot — слот Ткача, запоминающий параметры генерации (T-37-07):
// StreamParams ловит params, Stream — признак вызова без параметров.
type paramsProseSlot struct {
	mu     sync.Mutex
	ch     chan string
	params []models.GenerateParams
	plain  int
}

func (s *paramsProseSlot) Stream(_ context.Context, _ string) (<-chan string, error) {
	s.mu.Lock()
	s.plain++
	s.mu.Unlock()
	return s.ch, nil
}

func (s *paramsProseSlot) StreamParams(_ context.Context, _ string, params models.GenerateParams) (<-chan string, error) {
	s.mu.Lock()
	s.params = append(s.params, params)
	s.mu.Unlock()
	return s.ch, nil
}

func (s *paramsProseSlot) lastParams() []models.GenerateParams {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]models.GenerateParams(nil), s.params...)
}

// TestWeaverParamsDelivery — T-37-07: живой ход Ткача зовёт StreamParams с
// параметрами, разрешёнными по роли weaver (состав роли главнее config.yaml).
func TestWeaverParamsDelivery(t *testing.T) {
	t.Run("роль weaver главнее станковых параметров", func(t *testing.T) {
		llmparams.SetConfig(llmparams.ParseSettings("llm:\n" +
			"  gen_max_tokens: 256\n  gen_temperature: 0.3\n  gen_top_p: 0.9\n" +
			"  gen_top_k: 40\n  gen_reasoning: 0\n"))
		llmparams.SetRoleConfigs(map[string]llmparams.RoleConfig{
			roleWeaver: {Temperature: 0.75},
		})
		t.Cleanup(func() {
			llmparams.SetConfig(llmparams.Config{})
			llmparams.SetRoleConfigs(nil)
		})

		ch := make(chan string, 1)
		ch <- "Он шагает навстречу."
		close(ch)
		slot := &paramsProseSlot{ch: ch}

		reply, degraded := streamWeaver(context.Background(), slot, "промпт", testkit.NewClock(), fallbackReply, nil)
		if degraded {
			t.Fatal("успешная генерация помечена деградацией")
		}
		if reply != "Он шагает навстречу." {
			t.Fatalf("ответ = %q", reply)
		}
		if slot.plain != 0 {
			t.Fatalf("вызовов Stream без параметров = %d, want 0", slot.plain)
		}
		params := slot.lastParams()
		if len(params) != 1 {
			t.Fatalf("вызовов StreamParams = %d, want 1", len(params))
		}
		got := params[0]
		if got.Temperature == nil || *got.Temperature != 0.75 {
			t.Fatalf("temperature = %v, want 0.75 (роль weaver)", got.Temperature)
		}
		if got.MaxTokens == nil || *got.MaxTokens != 256 ||
			got.TopP == nil || *got.TopP != 0.9 ||
			got.TopK == nil || *got.TopK != 40 ||
			got.Reasoning == nil || *got.Reasoning != 0 {
			t.Fatalf("params из config.yaml = %+v, ожидались max_tokens=256 top_p=0.9 top_k=40 reasoning=0", got)
		}
	})

	t.Run("без состава роли берутся станковые параметры", func(t *testing.T) {
		llmparams.SetConfig(llmparams.ParseSettings("llm:\n  gen_temperature: 0.4\n  gen_max_tokens: 128\n"))
		llmparams.SetRoleConfigs(nil)
		t.Cleanup(func() {
			llmparams.SetConfig(llmparams.Config{})
			llmparams.SetRoleConfigs(nil)
		})

		ch := make(chan string, 1)
		ch <- "ответ."
		close(ch)
		slot := &paramsProseSlot{ch: ch}

		if _, degraded := streamWeaver(context.Background(), slot, "промпт", testkit.NewClock(), fallbackReply, nil); degraded {
			t.Fatal("успешная генерация помечена деградацией")
		}
		params := slot.lastParams()
		if len(params) != 1 {
			t.Fatalf("вызовов StreamParams = %d, want 1", len(params))
		}
		if params[0].Temperature == nil || *params[0].Temperature != 0.4 {
			t.Fatalf("temperature = %v, want 0.4", params[0].Temperature)
		}
		if params[0].MaxTokens == nil || *params[0].MaxTokens != 128 {
			t.Fatalf("max_tokens = %v, want 128", params[0].MaxTokens)
		}
	})

	t.Run("слот без StreamParams получает прежний Stream", func(t *testing.T) {
		ch := make(chan string, 1)
		ch <- "старый слот."
		close(ch)
		slot := &fakeProseSlot{ch: ch}

		reply, degraded := streamWeaver(context.Background(), slot, "промпт", testkit.NewClock(), fallbackReply, nil)
		if degraded || reply != "старый слот." {
			t.Fatalf("старый слот: ответ = %q, деградация = %v", reply, degraded)
		}
		if got := slot.lastPrompt(); got != "промпт" {
			t.Fatalf("промпт = %q, want промпт", got)
		}
	})
}
