"use strict";

// Чат (T-08-15): реплика уходит в конвейер POST /api/turn, ответ мира приходит
// порциями по WS-топику turn.stream, панель мир/герой/система читается из
// GET /api/state, сигналы сцены — лайк/дизлайк. Кнопку BOOK создаёт app.js
// (T-07-10); сообщения вставляются перед нижней строкой действий листа.
(function () {
  var TURN_TOPIC = "turn.stream";
  var THUMB_UP = "M7 10v10H4V10h3Zm0 0 4-7c1.4 0 2.2 1 2 2.4L12.5 9H19a2 2 0 0 1 2 2.3l-1 6A2 2 0 0 1 18 19H7";
  var THUMB_DOWN = "M17 14V4h3v10h-3Zm0 0-4 7c-1.4 0-2.2-1-2-2.4l.5-3.6H5a2 2 0 0 1-2-2.3l1-6A2 2 0 0 1 6 5h11";
  // Текст меню открытого финала (T-37-19, D-200): finaleMenuReply стадии
  // finale; по нему chat.js рендерит три кнопки выбора пути.
  var FINALE_MENU_REPLY = "Герой завершил путь. Мир спрашивает однажды: принять финал — эпилог твоей книги; переиграть — мир, который помнит прошлого героя; новый мир — новая анкета.";

  function byId(id) {
    return document.getElementById(id);
  }

  var chatLog = byId("chat-log");
  var chatTail = byId("chat-tail");
  var chatForm = byId("chat-form");
  var chatInput = byId("chat-input");
  var chatSend = byId("chat-send");
  var chatCount = byId("chat-count");
  var pending = false;
  var touched = false;
  var pageActions = null;
  var commandBox = null;
  var finaleBox = null;
  var finaleChosenSlugs = {};
  var slashBox = byId("chat-slash");
  var slashListEl = byId("chat-slash-list");
  var slashItems = [];
  var slashIndex = 0;

  // turn_id ходов, уже показанных из состояния (канонический рендер).
  var committedTurns = {};

  // Челнок по тишине (шаг 3): минута без буквенной клавиши после пролога или
  // пустого чата — мир отвечает первым записью банка.
  var CHELNOK_DELAY_MS = 60000;
  var chelnokTimer = null;
  var chelnokDone = false;

  function activeSlug() {
    return window.__activeSlug || localStorage.getItem("tns.world") || "";
  }

  // Лимит реплики (IMP-7): формула и лимит — в tokenlimit.js, те же числа
  // считает сервер.
  function tokenLimit() {
    return (window.TokenLimit && window.TokenLimit.DEFAULT_LIMIT) || 2000;
  }

  function tokenEstimate(text) {
    return window.TokenLimit ? window.TokenLimit.estimate(text) : 0;
  }

  function tokenHint(tokens, limit) {
    if (window.TokenLimit) {
      return window.TokenLimit.hint(window.TokenLimit.KINDS.playerMessage, tokens, limit);
    }
    return "Реплика игрока длиннее " + limit + " токенов: сократите текст";
  }

  function updateCount() {
    var tokens = tokenEstimate(chatInput ? chatInput.value : "");
    var limit = tokenLimit();
    var over = tokens > limit;
    if (chatCount) {
      chatCount.textContent = tokens + " / " + limit;
      chatCount.classList.toggle("is-over", over);
    }
    if (chatInput) {
      chatInput.classList.toggle("is-invalid", over);
      chatInput.setAttribute("aria-invalid", over ? "true" : "false");
    }
  }

  function apiJSON(path, options) {
    var opts = options || {};
    opts.headers = opts.headers || {};
    opts.headers.Accept = "application/json";
    return fetch(path, opts).then(function (res) {
      return res.json().catch(function () {
        return {};
      }).then(function (body) {
        if (!res.ok) {
          var msg = (body && body.error && body.error.message) || res.statusText;
          throw new Error(msg);
        }
        return body;
      });
    });
  }

  function postJSON(path, body) {
    return apiJSON(path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body)
    });
  }

  function pageActionsEl() {
    if (!pageActions || !pageActions.parentNode) {
      // Сигналы сцены живут в нижней панели рабочего пространства.
      pageActions = byId("chat-scene-actions");
      if (!pageActions) {
        pageActions = document.createElement("div");
        pageActions.className = "page-actions";
        pageActions.hidden = true;
        chatLog.appendChild(pageActions);
      }
    }
    return pageActions;
  }

  function insertIntoLog(node) {
    if (chatTail && chatTail.parentNode === chatLog) {
      chatLog.insertBefore(node, chatTail);
    } else {
      var actions = pageActionsEl();
      if (actions && actions.parentNode === chatLog) {
        chatLog.insertBefore(node, actions);
      } else {
        chatLog.appendChild(node);
      }
    }
    chatLog.scrollTop = chatLog.scrollHeight;
  }

  // Информационная заметка команды: не ход истории, а снимок из /api/*.
  function clearCommand() {
    if (commandBox && commandBox.parentNode) commandBox.parentNode.removeChild(commandBox);
    commandBox = null;
  }

  function showInfo(title, rows) {
    clearCommand();
    var box = document.createElement("section");
    box.className = "chat-command";
    var head = document.createElement("h3");
    head.textContent = title;
    box.appendChild(head);
    var list = document.createElement("dl");
    var items = rows && rows.length ? rows : [["—", "нет данных"]];
    items.forEach(function (row) {
      var dt = document.createElement("dt");
      dt.textContent = row[0];
      var dd = document.createElement("dd");
      dd.textContent = row[1];
      list.appendChild(dt);
      list.appendChild(dd);
    });
    box.appendChild(list);
    commandBox = box;
    insertIntoLog(box);
  }

  // --- Слэш-команды листа (/статистика, /где, /карта …) ---
  // Локальные команды показывают заметку из /api/* и ход не создают; команды
  // движка (/статус, /осмотр, /квесты, /помощь) уходят обычной репликой.
  function slashCommands() {
    var ws = window.TNSWorkspace;
    return ws && ws.slashCommands ? ws.slashCommands() : [];
  }

  function slashQuery() {
    if (!chatInput) return null;
    var first = chatInput.value.split("\n")[0];
    if (first.charAt(0) !== "/") return null;
    if (/\s/.test(first)) return null;
    return first.toLowerCase();
  }

  function hideSlash() {
    slashItems = [];
    slashIndex = 0;
    if (slashBox) slashBox.hidden = true;
    if (slashListEl) slashListEl.innerHTML = "";
  }

  function moveSlash(step) {
    if (!slashItems.length) return;
    slashIndex = (slashIndex + step + slashItems.length) % slashItems.length;
    var nodes = slashListEl.querySelectorAll(".chat-slash__item");
    Array.prototype.forEach.call(nodes, function (node, i) {
      node.classList.toggle("is-active", i === slashIndex);
      node.setAttribute("aria-selected", i === slashIndex ? "true" : "false");
    });
    if (nodes[slashIndex]) nodes[slashIndex].scrollIntoView({ block: "nearest" });
  }

  function completeSlash(cmd) {
    if (!chatInput || !cmd) return;
    chatInput.value = cmd.name + " ";
    var end = chatInput.value.length;
    chatInput.setSelectionRange(end, end);
    chatInput.dispatchEvent(new Event("input", { bubbles: true }));
    chatInput.focus();
  }

  function runSlash(cmd, send) {
    if (!cmd) return;
    completeSlash(cmd);
    hideSlash();
    if (!send) return;
    if (typeof chatForm.requestSubmit === "function") {
      chatForm.requestSubmit();
    } else {
      chatForm.dispatchEvent(new Event("submit", { cancelable: true, bubbles: true }));
    }
  }

  function renderSlash() {
    if (!slashBox || !slashListEl) return;
    var query = slashQuery();
    if (query == null) {
      hideSlash();
      return;
    }
    var text = query.toLowerCase();
    slashItems = slashCommands().filter(function (cmd) {
      var names = [cmd.name].concat(cmd.aliases || []);
      return names.some(function (name) {
        return name.toLowerCase().indexOf(text) === 0;
      });
    });
    slashIndex = 0;
    slashListEl.innerHTML = "";
    if (!slashItems.length) {
      hideSlash();
      return;
    }
    slashItems.forEach(function (cmd, i) {
      var item = document.createElement("li");
      item.className = "chat-slash__item" + (i === 0 ? " is-active" : "");
      item.setAttribute("role", "option");
      item.setAttribute("aria-selected", i === 0 ? "true" : "false");
      var name = document.createElement("span");
      name.className = "chat-slash__name";
      name.textContent = cmd.name;
      var title = document.createElement("span");
      title.className = "chat-slash__title";
      title.textContent = cmd.title || "";
      item.appendChild(name);
      item.appendChild(title);
      if (cmd.engine) {
        var tag = document.createElement("span");
        tag.className = "chat-slash__tag";
        tag.textContent = "движок";
        item.appendChild(tag);
      }
      // pointerdown с preventDefault держит фокус в поле, чтобы клик не гасил список.
      item.addEventListener("pointerdown", function (event) {
        event.preventDefault();
      });
      item.addEventListener("click", function () {
        runSlash(cmd, true);
      });
      slashListEl.appendChild(item);
    });
    slashBox.hidden = false;
  }

  // Клавиши поправки, пока открыт список команд: true — событие обработано.
  function slashKey(event) {
    if (!slashBox || slashBox.hidden) return false;
    if (event.key === "ArrowDown") {
      event.preventDefault();
      moveSlash(1);
      return true;
    }
    if (event.key === "ArrowUp") {
      event.preventDefault();
      moveSlash(-1);
      return true;
    }
    if (event.key === "Escape") {
      event.preventDefault();
      hideSlash();
      return true;
    }
    if (event.key === "Tab") {
      event.preventDefault();
      completeSlash(slashItems[slashIndex]);
      hideSlash();
      return true;
    }
    if (event.key === "Enter" && !event.isComposing) {
      event.preventDefault();
      runSlash(slashItems[slashIndex], true);
      return true;
    }
    return false;
  }

  function findLocalCommand(text) {
    var token = (text.split(/\s+/)[0] || "").toLowerCase();
    if (token.charAt(0) !== "/") return null;
    var found = null;
    slashCommands().forEach(function (cmd) {
      if (found || cmd.engine) return;
      var names = [cmd.name].concat(cmd.aliases || []);
      if (names.some(function (name) {
        return name.toLowerCase() === token;
      })) {
        found = cmd;
      }
    });
    return found;
  }

  function openSlash() {
    if (!chatInput) return;
    if (!chatInput.value.trim()) {
      chatInput.value = "/";
      updateCount();
    }
    chatInput.focus();
    var end = chatInput.value.length;
    chatInput.setSelectionRange(end, end);
    renderSlash();
  }

  function focusTail() {
    if (!chatInput) return;
    // На сенсорном экране не открываем клавиатуру до первого касания листа.
    if (window.matchMedia && window.matchMedia("(pointer: coarse)").matches && !touched) return;
    var book = byId("book-panel");
    if (book && !book.hidden) return;
    if (document.querySelector("dialog[open]")) return;
    try {
      chatInput.focus({ preventScroll: true });
    } catch (err) {
      chatInput.focus();
    }
    chatLog.scrollTop = chatLog.scrollHeight;
  }

  function signalButton(sceneID, kind, label) {
    var dict = window.I18N || {};
    var btn = document.createElement("button");
    btn.type = "button";
    btn.className = "chat-signal chat-signal--" + kind;
    btn.setAttribute("data-kind", kind);
    btn.title = dict["chat." + kind + ".hint"] || label;
    btn.setAttribute("data-tip", btn.title);
    btn.setAttribute("aria-label", label);
    btn.setAttribute("aria-pressed", "false");
    btn.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true" focusable="false"><path d="' +
      (kind === "like" ? THUMB_UP : THUMB_DOWN) + '"/></svg>';
    btn.addEventListener("click", function () {
      postJSON("/api/scene/" + sceneID + "/signal", { kind: kind }).then(function () {
        var box = btn.parentNode;
        if (box) {
          box.querySelectorAll(".chat-signal").forEach(function (other) {
            other.classList.remove("is-active");
            other.setAttribute("aria-pressed", "false");
          });
        }
        btn.classList.add("is-active");
        btn.setAttribute("aria-pressed", "true");
      }).catch(function () {});
    });
    return btn;
  }

  function renderPageActions(sceneID) {
    var box = pageActionsEl();
    box.textContent = "";
    if (!sceneID) {
      box.hidden = true;
      return;
    }
    var dict = window.I18N || {};
    box.appendChild(signalButton(sceneID, "like", dict["chat.like"] || "Понравилось"));
    box.appendChild(signalButton(sceneID, "dislike", dict["chat.dislike"] || "Мимо"));
    box.hidden = false;
    chatLog.scrollTop = chatLog.scrollHeight;
  }

  function finaleStorageKey() {
    return "tns.finale." + activeSlug();
  }

  function finaleAlreadyChosen() {
    if (finaleChosenSlugs[activeSlug()]) {
      return true;
    }
    try {
      return !!localStorage.getItem(finaleStorageKey());
    } catch (err) {
      return false;
    }
  }

  function markFinaleChosen() {
    finaleChosenSlugs[activeSlug()] = true;
    try {
      localStorage.setItem(finaleStorageKey(), "1");
    } catch (err) {}
  }

  // Меню открытого финала (T-37-19, D-200): при reply финала рендерить три
  // кнопки выбора пути, клик — POST /api/turn/finale с выбранным вариантом.
  function finaleButton(path, label) {
    var btn = document.createElement("button");
    btn.type = "button";
    btn.className = "icon-btn chat-finale__btn";
    btn.style.marginRight = "6px";
    btn.setAttribute("data-finale-path", path);
    btn.textContent = label;
    btn.addEventListener("click", function () {
      var box = finaleBox;
      if (box) {
        box.querySelectorAll("button").forEach(function (other) {
          other.disabled = true;
        });
      }
      postJSON("/api/turn/finale", { world: activeSlug(), path: path }).then(function () {
        markFinaleChosen();
        refresh();
      }).catch(function (err) {
        if (box) {
          box.querySelectorAll("button").forEach(function (other) {
            other.disabled = false;
          });
        }
        appendMessage("system", err.message);
        focusTail();
      });
    });
    return btn;
  }

  function renderFinaleMenu(turn) {
    if (finaleBox && finaleBox.parentNode) {
      finaleBox.parentNode.removeChild(finaleBox);
    }
    finaleBox = null;
    if (!turn || (turn.reply_text || "").trim() !== FINALE_MENU_REPLY) {
      return;
    }
    if (finaleAlreadyChosen()) {
      return;
    }
    var box = document.createElement("div");
    box.className = "chat-command chat-finale";
    box.id = "chat-finale";
    var title = document.createElement("h3");
    title.textContent = "Выбор финала";
    box.appendChild(title);
    box.appendChild(finaleButton("accept", "Принять финал"));
    box.appendChild(finaleButton("replay", "Переиграть"));
    box.appendChild(finaleButton("new_world", "Новый мир"));
    insertIntoLog(box);
    finaleBox = box;
  }

  function fillMessage(body, role, text) {
    if (role !== "system" && window.TNSMarkdown) {
      body.innerHTML = window.TNSMarkdown.render(text || "");
      return;
    }
    body.textContent = role === "player" ? (text || "Ты") : text;
  }

  function appendMessage(role, text) {
    var msg = document.createElement("div");
    msg.className = "chat-msg chat-msg--" + role;
    var body = document.createElement("div");
    body.className = "chat-msg__text";
    fillMessage(body, role, text);
    msg.appendChild(body);
    insertIntoLog(msg);
    return msg;
  }

  // Пустая страница: без мира и без ходов лист остаётся листом, но с
  // честной подсказкой вместо пустоты.
  function clearEmpty() {
    var box = byId("chat-empty");
    if (box && box.parentNode) {
      box.parentNode.removeChild(box);
    }
  }

  function emptyNote(kind) {
    clearEmpty();
    var box = document.createElement("div");
    box.className = "chat-empty";
    box.id = "chat-empty";
    var kicker = document.createElement("div");
    kicker.className = "chat-empty__kicker";
    kicker.textContent = kind === "no-world" ? "Пустая страница" : "Начало";
    var text = document.createElement("p");
    text.className = "chat-empty__text";
    text.textContent = kind === "no-world"
      ? "Мир ещё не выбран. Создайте мир в Атласе — и эта страница начнётся."
      : "Скажите первое слово — история начнётся.";
    box.appendChild(kicker);
    box.appendChild(text);
    if (chatTail && chatTail.parentNode === chatLog) chatLog.insertBefore(box, chatTail);
    else chatLog.appendChild(box);
  }

  // Буквенная клавиша — одна буква латиницы или кириллицы (A–Z / А–Я).
  function isLetterKey(text) {
    return /^[A-Za-z\u0401\u0410-\u044F\u0451]$/.test(text || "");
  }

  function stopChelnok() {
    if (chelnokTimer) {
      clearTimeout(chelnokTimer);
      chelnokTimer = null;
    }
  }

  // Таймер тишины ставится только на пустой чат и снимается первой же буквой;
  // уже идущий отсчёт перерисовка состояния не перезапускает.
  function armChelnok() {
    if (chelnokTimer || chelnokDone || !activeSlug()) {
      return;
    }
    chelnokTimer = setTimeout(fireChelnok, CHELNOK_DELAY_MS);
  }

  // fireChelnok — POST /api/chelnok: текст банка либо нейтральное пробуждение
  // приходит сообщением мира.
  function fireChelnok() {
    chelnokTimer = null;
    if (chelnokDone) {
      return;
    }
    chelnokDone = true;
    postJSON("/api/chelnok", { world: activeSlug() }).then(function (data) {
      if (data && data.text) {
        appendMessage("world", data.text);
      }
    }).catch(function () {});
  }

  // Первая буква до минуты тишины отменяет Челнока до конца страницы.
  function onLetterKey(event) {
    if (!isLetterKey(event.key)) {
      return;
    }
    chelnokDone = true;
    stopChelnok();
  }

  function renderReturn(summary) {
    var box = byId("chat-return");
    if (!summary) {
      if (box) {
        box.hidden = true;
      }
      return;
    }
    if (!box) {
      box = document.createElement("div");
      box.className = "chat-return";
      box.id = "chat-return";
      chatLog.insertBefore(box, chatLog.firstChild);
    }
    box.textContent = summary;
    box.hidden = false;
  }

  function renderState(data) {
    var dict = window.I18N || {};

    var world = byId("world-panel");
    if (world) {
      var ws = data.world_state || {};
      var label = ws.title || data.world || "";
      if (ws.travel_mode) {
        label = label + " · " + ws.travel_mode;
      }
      world.textContent = label;
    }

    var hero = byId("hero-panel");
    if (hero) {
      var h = data.hero || {};
      var parts = [];
      if (h.place_id) {
        parts.push((dict["chat.place"] || "место") + " " + h.place_id);
      }
      if (h.mood) {
        parts.push(h.mood);
      }
      if (h.status) {
        parts.push(h.status);
      }
      hero.textContent = parts.join(" · ");
    }

    var system = byId("system-panel");
    if (system) {
      var s = data.system || {};
      var text = "";
      if (s.session_id) {
        text = (dict["chat.session"] || "сессия") + " " + s.session_id;
      }
      system.textContent = text;
    }

    rebuildLog(data);
  }

  // Канонический рендер журнала: состояние перечитывается после хода и при
  // возврате; сводка рисуется до первой реплики, действия сцены — внизу листа.
  function rebuildLog(data) {
    committedTurns = {};
    clearCommand();
    clearEmpty();
    var nodes = chatLog.querySelectorAll(".chat-msg, .chat-return");
    nodes.forEach(function (node) {
      node.parentNode.removeChild(node);
    });

    renderReturn(data.return_summary || "");

    var lastSceneID = "";
    var turns = data.turns || [];
    var lastTurn = null;
    // Пролог — первое сообщение чата (шаг 3, B-04): лог пересобирается с нуля
    // на каждом состоянии, поэтому пролог ставится первым всегда и не двоится.
    if (data.prologue) {
      appendMessage("world", data.prologue);
    }
    turns.forEach(function (t) {
      committedTurns[t.turn_id] = true;
      appendMessage("player", t.player_text);
      appendMessage("world", t.reply_text);
      if (t.scene_id) {
        lastSceneID = t.scene_id;
      }
      lastTurn = t;
    });

    renderFinaleMenu(lastTurn);
    renderPageActions(lastSceneID);
    requestAnimationFrame(focusTail);

    // Пустой чат (пролог или лист без ходов) запускает Челнока; первый ход
    // снимает таймер навсегда.
    if (turns.length === 0) {
      armChelnok();
    } else {
      chelnokDone = true;
      stopChelnok();
    }
  }

  // Живая доставка: черновые чанки генерации дописывают абзац мира по
  // stream_id; после хода rebuildLog собирает лист заново, и авторитетным
  // остаётся текст ответа хода из /api/state.
  function onChunk(payload) {
    var streamID = payload.stream_id;
    var turnID = payload.turn_id;
    if (!streamID && committedTurns[turnID]) {
      return;
    }
    var key = streamID ? "stream:" + streamID : "turn:" + turnID;
    var msg = chatLog.querySelector('[data-turn-id="' + key + '"]');
    if (!msg) {
      msg = document.createElement("div");
      msg.className = "chat-msg chat-msg--world is-streaming";
      msg.setAttribute("data-turn-id", key);
      var body = document.createElement("div");
      body.className = "chat-msg__text";
      msg.appendChild(body);
      insertIntoLog(msg);
    }
    var text = msg.querySelector(".chat-msg__text");
    text.textContent += (payload.text || "");
    chatLog.scrollTop = chatLog.scrollHeight;
  }

  function subscribeStream() {
    if (!window.WebSocket) {
      return;
    }
    var proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    var ws = new WebSocket(proto + "//" + window.location.host + "/ws");
    ws.onopen = function () {
      ws.send(JSON.stringify({ type: "subscribe", topics: [TURN_TOPIC] }));
    };
    ws.onmessage = function (event) {
      var msg = null;
      try {
        msg = JSON.parse(event.data);
      } catch (err) {
        return;
      }
      if (msg && msg.topic === TURN_TOPIC && msg.event_type === "chunk" && msg.payload) {
        onChunk(msg.payload);
      }
    };
    ws.onclose = function () {
      // Обрыв WS не теряет ход: переподключение подтянет состояние из /api/state.
      setTimeout(subscribeStream, 1000);
    };
  }

  function setPending(value) {
    pending = value;
    if (chatTail) chatTail.classList.toggle("is-pending", value);
    if (chatInput) {
      chatInput.disabled = value;
    }
    if (chatSend) {
      chatSend.disabled = value;
    }
    var newline = byId("chat-newline");
    if (newline) {
      newline.disabled = value;
    }
  }

  function submitTurn(event) {
    event.preventDefault();
    if (pending) {
      return;
    }
    var text = chatInput ? chatInput.value.trim() : "";
    if (!text) {
      return;
    }
    // Локальная слэш-команда: заметка из /api/*, ход истории не создаётся.
    var local = findLocalCommand(text);
    if (local) {
      if (chatInput) {
        chatInput.value = "";
      }
      updateCount();
      hideSlash();
      local.run();
      focusTail();
      return;
    }
    // Превышение лимита: реплика не уходит, игрок сразу видит подсказку.
    var tokens = tokenEstimate(text);
    var limit = tokenLimit();
    if (tokens > limit) {
      updateCount();
      appendMessage("system", tokenHint(tokens, limit));
      focusTail();
      return;
    }
    if (!activeSlug()) {
      emptyNote("no-world");
      focusTail();
      return;
    }
    if (chatInput) {
      chatInput.value = "";
    }
    updateCount();
    setPending(true);
    var optimistic = appendMessage("player", text);
    postJSON("/api/turn", { world: activeSlug(), text: text }).then(function () {
      setPending(false);
      refresh();
    }).catch(function (err) {
      setPending(false);
      if (optimistic && optimistic.parentNode) optimistic.parentNode.removeChild(optimistic);
      if (chatInput && !chatInput.value) {
        chatInput.value = text;
        updateCount();
        chatInput.dispatchEvent(new Event("input", { bubbles: true }));
      }
      appendMessage("system", err.message);
      focusTail();
    });
  }

  function refresh() {
    var slug = activeSlug();
    if (!slug) {
      emptyNote("no-world");
      focusTail();
      return Promise.resolve();
    }
    return apiJSON("/api/state?world=" + encodeURIComponent(slug)).then(renderState).catch(function () {}).then(function () {
      focusTail();
    });
  }

  function init() {
    var dict = window.I18N || {};
    if (chatSend) {
      chatSend.setAttribute("aria-label", dict["chat.send"] || "Отправить");
      chatSend.title = chatSend.getAttribute("aria-label");
      chatSend.setAttribute("data-tip", chatSend.title);
    }
    if (chatCount) {
      chatCount.title = dict["chat.tokens_hint"] || ("Лимит реплики — " + tokenLimit() + " токенов");
    }
    if (chatInput) {
      chatInput.addEventListener("input", updateCount);
      chatInput.addEventListener("focus", function () {
        touched = true;
      });
      chatInput.addEventListener("input", function () {
        touched = true;
      });
      chatInput.addEventListener("input", renderSlash);
      chatInput.addEventListener("blur", function () {
        setTimeout(hideSlash, 120);
      });
    }
    updateCount();
    if (chatForm) {
      chatForm.addEventListener("submit", submitTurn);
    }
    document.addEventListener("keydown", onLetterKey);
    subscribeStream();
    refresh();
  }

  window.Chat = {
    refresh: refresh,
    focus: focusTail,
    showInfo: showInfo,
    clearCommand: clearCommand,
    slashKey: slashKey,
    openSlash: openSlash,
  };

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", init);
  } else {
    init();
  }
})();
