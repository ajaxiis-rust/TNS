// Клиентская логика рабочего пространства (T-32-01): дерево глав книги, ленты
// вкладок, редактор главы, палитра команд, счётчик слов и выбор бэкенда.
// Точечные обновления разметки — wex.js; состояние панелей — localStorage.

(function () {
  'use strict';

  const STORAGE = {
    left: 'tns.leftWidth',
    right: 'tns.rightWidth',
    leftCollapsed: 'tns.leftCollapsed',
    rightCollapsed: 'tns.rightCollapsed',
    world: 'tns.world',
    chapter: 'tns.chapter',
  };

  const root = document.documentElement;
  const workspace = document.getElementById('workspace');
  const sidebarLeft = document.getElementById('sidebar-left');
  const sidebarRight = document.getElementById('sidebar-right');
  const bookPanel = document.getElementById('book-panel');
  const bookBackdrop = document.getElementById('book-backdrop');
  const bookButton = document.querySelector('[data-action="toggle-book"]');
  const rpWorld = document.getElementById('rp-world');
  const chatInput = document.getElementById('chat-input');
  const chatForm = document.getElementById('chat-form');
  const fileTree = document.getElementById('file-tree');
  const tabBar = document.getElementById('tab-bar');
  const breadcrumbs = document.getElementById('breadcrumbs');
  const editorPane = document.getElementById('editor-pane');
  const editorContent = document.getElementById('editor-content');
  const outline = document.getElementById('outline-list');
  const wordCount = document.getElementById('word-count');
  const saveStatus = document.getElementById('save-status');
  const saveButton = document.getElementById('save-chapter');
  const bookClaim = document.getElementById('book-claim');
  const bookDigest = document.getElementById('book-digest');
  const bookClaimDrift = document.getElementById('book-claim-drift');
  const bookClaimDriftFill = document.getElementById('book-claim-drift-fill');
  const bookClaimDriftValue = document.getElementById('book-claim-drift-value');
  const bookClaimText = document.getElementById('book-claim-text');
  const bookClaimApprove = document.getElementById('book-claim-approve');
  const bookClaimStatus = document.getElementById('book-claim-status');
  const llmSelect = document.getElementById('llm-select');
  const llmStatus = document.getElementById('llm-status');
  const palette = document.getElementById('command-palette');
  const paletteInput = document.getElementById('palette-input');
  const paletteList = document.getElementById('palette-list');

  const state = { world: '', chapters: [], tabs: [], active: 0, selected: 0, claim: null, proposal: null };

  // --- Панели: ширина, свёрнутость, ресайз ---
  function restoreLayout() {
    const right = Number(localStorage.getItem(STORAGE.right));
    if (right) {
      const width = Math.min(480, Math.max(280, right));
      root.style.setProperty('--right-width', width + 'px');
    }
    if (localStorage.getItem(STORAGE.rightCollapsed) === '1') workspace.classList.add('is-right-collapsed');
    markCollapsed();
  }

  // markCollapsed держит aria-hidden панелей в согласии с их видимостью.
  function markCollapsed() {
    if (sidebarLeft) {
      sidebarLeft.setAttribute('aria-hidden', bookPanel && !bookPanel.hidden ? 'false' : 'true');
    }
    if (sidebarRight) {
      const hidden = isMobile()
        ? !workspace.classList.contains('is-right-open')
        : workspace.classList.contains('is-right-collapsed');
      sidebarRight.setAttribute('aria-hidden', hidden ? 'true' : 'false');
    }
  }

  function isMobile() {
    return window.matchMedia('(max-width: 900px)').matches;
  }

  function openBook() {
    if (!bookPanel || !bookBackdrop) return;
    bookPanel.hidden = false;
    bookBackdrop.hidden = false;
    workspace.classList.add('is-book-open');
    if (bookButton) bookButton.classList.add('active');
    markCollapsed();
    if (!state.active && state.chapters.length) {
      const last = Number(localStorage.getItem(STORAGE.chapter));
      const target = state.chapters.some(function (chapter) {
        return chapter.id === last;
      }) ? last : state.chapters[0].id;
      openChapter(target);
    }
    loadBookDigest();
    loadBookClaim();
    requestAnimationFrame(function () {
      if (editorContent) editorContent.focus();
    });
  }

  function closeBook() {
    if (!bookPanel || !bookBackdrop) return;
    bookPanel.hidden = true;
    bookBackdrop.hidden = true;
    workspace.classList.remove('is-book-open');
    if (bookButton) bookButton.classList.remove('active');
    markCollapsed();
    if (window.Chat && window.Chat.focus) window.Chat.focus();
  }

  function toggleBook() {
    if (bookPanel && bookPanel.hidden) openBook();
    else closeBook();
  }

  function toggleRight() {
    if (isMobile()) {
      const open = workspace.classList.toggle('is-right-open');
      if (open) renderGraphics(currentMapTab());
      markCollapsed();
      return;
    }
    const collapsed = workspace.classList.toggle('is-right-collapsed');
    localStorage.setItem(STORAGE.rightCollapsed, collapsed ? '1' : '0');
    markCollapsed();
    if (!collapsed) requestAnimationFrame(function () {
      renderGraphics(currentMapTab());
    });
  }

  function bindResizers() {
    document.querySelectorAll('.resizer').forEach(function (resizer) {
      resizer.addEventListener('pointerdown', function (event) {
        const side = resizer.dataset.resize;
        resizer.setPointerCapture(event.pointerId);
        resizer.classList.add('is-dragging');

        function onMove(ev) {
          if (side === 'left') {
            const width = Math.min(480, Math.max(160, ev.clientX - 40));
            root.style.setProperty('--left-width', width + 'px');
            localStorage.setItem(STORAGE.left, width);
          } else {
            const width = Math.min(480, Math.max(280, window.innerWidth - ev.clientX));
            root.style.setProperty('--right-width', width + 'px');
            localStorage.setItem(STORAGE.right, width);
          }
        }

        function onUp() {
          resizer.classList.remove('is-dragging');
          resizer.removeEventListener('pointermove', onMove);
          resizer.removeEventListener('pointerup', onUp);
        }

        resizer.addEventListener('pointermove', onMove);
        resizer.addEventListener('pointerup', onUp);
      });
    });
  }

  // --- Мир и главы ---
  function worldFromURL() {
    return new URLSearchParams(window.location.search).get('world') || '';
  }

  function loadWorld() {
    const fromQuery = worldFromURL();
    if (fromQuery) {
      state.world = fromQuery;
      localStorage.setItem(STORAGE.world, fromQuery);
      return Promise.resolve(state.world);
    }
    const saved = localStorage.getItem(STORAGE.world);
    if (saved) {
      state.world = saved;
      return Promise.resolve(state.world);
    }
    return fetch('/api/atlas/worlds')
      .then(function (response) {
        return response.ok ? response.json() : null;
      })
      .then(function (data) {
        state.world = (data && data.active) || '';
        if (state.world) localStorage.setItem(STORAGE.world, state.world);
        return state.world;
      })
      .catch(function () {
        return '';
      });
  }

  function chapterURL(id) {
    return '/api/book/chapter?world=' + encodeURIComponent(state.world) + '&id=' + id;
  }

  function loadToc() {
    if (!state.world) {
      fileTree.textContent = 'Мир не выбран';
      return Promise.resolve([]);
    }
    return fetch('/api/book/toc?world=' + encodeURIComponent(state.world))
      .then(function (response) {
        if (!response.ok) throw new Error(String(response.status));
        return response.json();
      })
      .then(function (data) {
        state.chapters = data.chapters || [];
        renderTree();
        renderOutline();
        if (bookPanel && !bookPanel.hidden && !state.active && state.chapters.length) {
          openChapter(state.chapters[0].id);
        }
        return state.chapters;
      })
      .catch(function (err) {
        fileTree.textContent = 'Содержание недоступно: ' + err.message;
        return [];
      });
  }

  function renderTree() {
    fileTree.innerHTML = '';
    if (!state.chapters.length) {
      fileTree.textContent = 'Глав пока нет';
      return;
    }
    const group = document.createElement('details');
    group.open = true;
    const summary = document.createElement('summary');
    summary.textContent = 'Книга' + (state.world ? ' «' + state.world + '»' : '');
    group.appendChild(summary);
    state.chapters.forEach(function (chapter) {
      const node = document.createElement('div');
      node.className = 'nav-file' + (chapter.id === state.active ? ' is-active' : '');
      node.textContent = chapter.title;
      node.dataset.wexGet = chapterURL(chapter.id);
      node.dataset.wexTarget = '#editor-content';
      node.dataset.wexSlot = 'editor';
      group.appendChild(node);
    });
    fileTree.appendChild(group);
    wex.bind(fileTree);
  }

  function renderOutline() {
    if (!outline) return;
    outline.innerHTML = '';
    state.chapters.forEach(function (chapter) {
      const item = document.createElement('li');
      item.textContent = chapter.title;
      item.dataset.chapterId = String(chapter.id);
      if (chapter.id === state.active) item.classList.add('is-active');
      item.addEventListener('click', function () {
        openChapter(chapter.id);
      });
      outline.appendChild(item);
    });
  }

  function renderTabs() {
    tabBar.innerHTML = '';
    state.tabs.forEach(function (tab) {
      const node = document.createElement('div');
      node.className = 'tab' + (tab.id === state.active ? ' active' : '');
      node.dataset.tabId = String(tab.id);
      const title = document.createElement('span');
      title.textContent = tab.title;
      const close = document.createElement('span');
      close.className = 'tab-close';
      close.textContent = '×';
      close.dataset.closeTab = String(tab.id);
      close.addEventListener('click', function (event) {
        event.stopPropagation();
        closeTab(tab.id);
      });
      node.appendChild(title);
      node.appendChild(close);
      node.addEventListener('click', function () {
        openChapter(tab.id);
      });
      tabBar.appendChild(node);
    });
  }

  function closeTab(id) {
    state.tabs = state.tabs.filter(function (tab) {
      return tab.id !== id;
    });
    if (state.active === id) {
      const next = state.tabs.length ? state.tabs[state.tabs.length - 1].id : 0;
      if (next) {
        openChapter(next);
        return;
      }
      state.active = 0;
      editorContent.textContent = '';
      breadcrumbs.textContent = 'Глава не выбрана';
      saveStatus.textContent = '';
      updateWordCount();
    }
    renderTabs();
    renderTree();
    renderOutline();
  }

  function openChapter(id, openPane) {
    if (!state.world || !id) return Promise.resolve();
    return fetch(chapterURL(id))
      .then(function (response) {
        if (!response.ok) throw new Error(String(response.status));
        return response.json();
      })
      .then(function (data) {
        showChapter(data, openPane);
        return data;
      })
      .catch(function (err) {
        breadcrumbs.textContent = 'Глава недоступна: ' + err.message;
      });
  }

  // showChapter раскладывает открытую главу по вкладке, крошкам и редактору.
  function showChapter(data, openPane) {
    state.active = data.chapter_id;
    editorContent.textContent = data.text || '';
    breadcrumbs.textContent = (state.world ? state.world + ' / ' : '') + data.title;
    if (openPane && bookPanel && bookPanel.hidden) openBook();
    if (!state.tabs.some(function (tab) {
      return tab.id === data.chapter_id;
    })) {
      state.tabs.push({ id: data.chapter_id, title: data.title });
    }
    localStorage.setItem(STORAGE.chapter, String(data.chapter_id));
    saveButton.dataset.wexExtra = JSON.stringify({ world: state.world, chapter_id: data.chapter_id });
    saveStatus.textContent = '';
    updateWordCount();
    renderTabs();
    renderTree();
    renderOutline();
    editorPane.focus();
  }

  // --- Заявка книги и полоса дрейфа (T-37-13) ---
  function renderClaimDrift(value) {
    if (!bookClaimDrift) return;
    if (value === null || value === undefined) {
      bookClaimDrift.hidden = true;
      if (bookClaimDriftFill) bookClaimDriftFill.style.width = '0%';
      if (bookClaimDriftValue) bookClaimDriftValue.textContent = '';
      return;
    }
    const v = Number(value);
    if (isNaN(v)) {
      bookClaimDrift.hidden = true;
      return;
    }
    bookClaimDrift.hidden = false;
    if (bookClaimDriftFill) {
      const width = Math.max(0, Math.min(100, v * 100));
      bookClaimDriftFill.style.width = width.toFixed(1) + '%';
    }
    if (bookClaimDriftValue) bookClaimDriftValue.textContent = v.toFixed(2);
  }

  function loadBookDigest() {
    if (!state.world) return Promise.resolve();
    return fetch('/api/book/digest?world=' + encodeURIComponent(state.world))
      .then(function (response) {
        if (!response.ok) throw new Error(String(response.status));
        return response.json();
      })
      .then(function (data) {
        if (bookDigest) bookDigest.textContent = data.digest || '';
        renderClaimDrift(data.claim_drift);
      })
      .catch(function () {});
  }

  function loadBookClaim() {
    if (!state.world) return Promise.resolve();
    return fetch('/api/book/claim?world=' + encodeURIComponent(state.world))
      .then(function (response) {
        if (!response.ok) throw new Error(String(response.status));
        return response.json();
      })
      .then(function (data) {
        state.claim = data.claim || null;
        state.proposal = data.proposal || null;
        const source = state.proposal || state.claim;
        if (bookClaimText) bookClaimText.value = source ? source.text : '';
        renderClaimDrift(data.claim_drift);
        if (bookClaimStatus) {
          if (state.proposal) {
            bookClaimStatus.textContent = 'Предложение ждёт решения: утвердите или поправьте текст.';
          } else if (state.claim) {
            bookClaimStatus.textContent = 'Заявка утверждена.';
          } else {
            bookClaimStatus.textContent = 'Заявка не задана — напишите 1–3 предложения.';
          }
        }
      })
      .catch(function (err) {
        if (bookClaimStatus) bookClaimStatus.textContent = 'Заявка недоступна: ' + err.message;
      });
  }

  function approveBookClaim() {
    if (!state.world) return;
    const text = bookClaimText ? bookClaimText.value.trim() : '';
    const claimID = state.proposal ? state.proposal.id : (state.claim ? state.claim.id : 0);
    if (!text && !claimID) {
      if (bookClaimStatus) bookClaimStatus.textContent = 'Заявка — 1–3 предложения.';
      return;
    }
    const body = { world: state.world };
    if (claimID) body.claim_id = claimID;
    if (text) body.text = text;
    if (bookClaimStatus) bookClaimStatus.textContent = 'Сохраняю…';
    fetch('/api/book/claim/approve', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(body),
    }).then(function (response) {
      return response.json().catch(function () {
        return {};
      }).then(function (data) {
        if (!response.ok) {
          throw new Error((data && data.error && data.error.message) || String(response.status));
        }
        return data;
      });
    }).then(function (data) {
      state.claim = data.claim || null;
      state.proposal = data.proposal || null;
      if (bookClaimText && state.claim) bookClaimText.value = state.claim.text;
      renderClaimDrift(data.claim_drift);
      if (bookClaimStatus) bookClaimStatus.textContent = 'Заявка утверждена.';
      loadBookDigest();
    }).catch(function (err) {
      if (bookClaimStatus) bookClaimStatus.textContent = 'Не удалось утвердить: ' + err.message;
    });
  }

  // --- Бэкенд ---
  function loadProviders() {
    return Promise.all([
      fetch('/api/providers')
        .then(function (response) {
          return response.ok ? response.json() : { providers: [] };
        })
        .catch(function () {
          return { providers: [] };
        }),
      fetch('/api/providers/routes')
        .then(function (response) {
          return response.ok ? response.json() : { routes: {} };
        })
        .catch(function () {
          return { routes: {} };
        }),
    ]).then(function (results) {
      const cards = results[0].providers || [];
      const routes = results[1].routes || {};
      const options = [{ name: 'local', label: 'локальная модель' }];
      cards.forEach(function (card) {
        options.push({ name: card.name, label: card.label || card.name });
      });
      llmSelect.innerHTML = '';
      options.forEach(function (option) {
        const node = document.createElement('option');
        node.value = option.name;
        node.textContent = option.label;
        llmSelect.appendChild(node);
      });
      const route = routes.chat || [];
      const active = route.length ? route[0] : 'local';
      llmSelect.value = options.some(function (option) {
        return option.name === active;
      })
        ? active
        : 'local';
      showBackend(llmSelect.value);
    });
  }

  function showBackend(name) {
    llmStatus.textContent = '● ' + name;
  }

  // --- Счётчик слов ---
  function updateWordCount() {
    const text = editorContent.innerText.trim();
    wordCount.textContent = (text ? text.split(/\s+/).length : 0) + ' слов';
  }

  // --- Команды палитры: снимки состояния и переходы ---
  function getJSON(path) {
    return fetch(path, { headers: { Accept: 'application/json' } }).then(function (response) {
      return response.json().catch(function () {
        return {};
      }).then(function (body) {
        if (!response.ok) {
          throw new Error((body && body.error && body.error.message) || response.statusText);
        }
        return body;
      });
    });
  }

  function formatWhen(value) {
    if (!value) return '';
    const date = new Date(value);
    if (isNaN(date.getTime())) return String(value);
    return date.toLocaleString('ru-RU', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  }

  function healthWord(health) {
    const value = Number(health) || 0;
    if (value >= 86) return 'великолепное';
    if (value >= 71) return 'отличное';
    if (value >= 56) return 'хорошее';
    if (value >= 41) return 'среднее';
    if (value >= 26) return 'нехорошее';
    if (value >= 11) return 'плохое';
    return 'критическое';
  }

  function placeKindWord(kind) {
    const words = {
      city: 'город',
      town: 'посёлок',
      village: 'деревня',
      settlement: 'поселение',
      camp: 'лагерь',
      road: 'дорога',
      wild: 'дикая местность',
      wilderness: 'дикая местность',
      forest: 'лес',
      mountain: 'горы',
      ruin: 'руины',
      castle: 'замок',
      port: 'порт',
      tavern: 'таверна',
    };
    return words[String(kind || '').toLowerCase()] || kind || '—';
  }

  function showSheetInfo(title, rows) {
    if (bookPanel && !bookPanel.hidden) closeBook();
    if (isMobile() && workspace.classList.contains('is-right-open')) {
      workspace.classList.remove('is-right-open');
      markCollapsed();
    }
    if (window.Chat && window.Chat.showInfo) window.Chat.showInfo(title, rows);
  }

  function openSettings(view) {
    if (window.controlPanel) window.controlPanel.open(view);
  }

  async function showStats() {
    if (!state.world) {
      showSheetInfo('Статистика', [['Мир', 'не выбран']]);
      return;
    }
    try {
      const data = await getJSON('/api/state?world=' + encodeURIComponent(state.world));
      const meta = data.world_state || {};
      const hero = data.hero || {};
      const system = data.system || {};
      const turns = data.turns || [];
      const title = meta.title || data.world || state.world;
      const worldLine = title + (meta.travel_mode ? ' · ' + meta.travel_mode : '');
      const word = healthWord(hero.health);
      const health = hero.health_known
        ? word.charAt(0).toUpperCase() + word.slice(1) + ' · ' + hero.health + '%'
        : 'Неизвестно';
      const place = hero.place
        ? hero.place + (hero.place_kind ? ' · ' + placeKindWord(hero.place_kind) : '')
        : '—';
      const session = system.session_id
        ? '№ ' + system.session_id + (system.started_at ? ' · с ' + formatWhen(system.started_at) : '')
        : '—';
      const last = turns.length ? turns[turns.length - 1] : null;
      showSheetInfo('Статистика', [
        ['Мир', worldLine],
        ['Здоровье', health],
        ['Настроение', hero.mood || '—'],
        ['Состояние', hero.status || '—'],
        ['Место', place],
        ['Сессия', session],
        ['Ходы', turns.length + (last ? ' · последний ' + last.turn_id : '')],
      ]);
    } catch (error) {
      showSheetInfo('Статистика', [['Ошибка', error.message]]);
    }
  }

  async function showLocation() {
    if (!state.world) {
      showSheetInfo('Местоположение', [['Мир', 'не выбран']]);
      return;
    }
    try {
      const stateData = await getJSON('/api/state?world=' + encodeURIComponent(state.world));
      const mapData = await getJSON('/api/atlas/worlds/map?world=' + encodeURIComponent(state.world)).catch(function () {
        return {};
      });
      const meta = stateData.world_state || {};
      const hero = stateData.hero || {};
      const place = (mapData.places || []).filter(function (item) {
        return item.id === hero.place_id;
      })[0] || null;
      const coords = place && place.x != null && place.y != null
        ? place.x + ', ' + place.y
        : mapData.hero && mapData.hero.x != null && mapData.hero.y != null
          ? mapData.hero.x + ', ' + mapData.hero.y
          : '—';
      const route = place && (place.distance_km || place.days)
        ? place.distance_km + ' км · ' + place.days + ' дн.'
        : '—';
      showSheetInfo('Местоположение', [
        ['Мир', meta.title || stateData.world || state.world],
        ['Место', hero.place || (place && place.name) || '—'],
        ['Тип', placeKindWord(hero.place_kind || (place && place.kind))],
        ['Координаты', coords],
        ['Известность', place ? (place.known ? 'известно' : 'ещё не открыто') : '—'],
        ['Путь', route],
        ['Состояние', hero.status || '—'],
      ]);
      if (window.TNSWorkspace) window.TNSWorkspace.showGraphicsTab('map');
    } catch (error) {
      showSheetInfo('Местоположение', [['Ошибка', error.message]]);
    }
  }

  async function showWorlds() {
    try {
      const data = await getJSON('/api/atlas/worlds');
      const worlds = data.worlds || [];
      const rows = [['Активный', data.active || 'не выбран']];
      worlds.forEach(function (world) {
        rows.push([
          world.title || world.slug,
          world.slug + (world.active ? ' · активный' : '') +
            ' · персонажей: ' + (world.characters || 0) +
            ' · мест: ' + (world.places || 0) +
            ' · сессий: ' + (world.sessions || 0),
        ]);
      });
      if (!worlds.length) rows.push(['Миры', 'нет']);
      showSheetInfo('Миры', rows);
    } catch (error) {
      showSheetInfo('Миры', [['Ошибка', error.message]]);
    }
  }

  function showHelp() {
    showSheetInfo('Помощь', [
      ['Статистика', 'здоровье, настроение, место, сессия'],
      ['Местоположение', 'место, координаты и карта'],
      ['Миры', 'список миров и активный'],
      ['Модели и роли', 'открыть привязки ролей'],
      ['Провайдеры', 'ключи, модели и лимиты'],
      ['Скачивание моделей', 'каталог GGUF и загрузки'],
      ['Мониторинг', 'слоты, машины и журнал'],
      ['Станция', 'llama-server и проверки'],
      ['Карта', 'правая панель, карта мира'],
      ['Граф', 'правая панель, связи персонажей'],
      ['Моя книга', 'Ctrl+B'],
      ['Настройки', 'Ctrl+,'],
      ['Палитра', 'Ctrl+P'],
      ['Ввод', 'Enter — отправить · Alt+Enter — новая строка'],
      ['Команды листа', 'наберите / в поле ввода — список и подсказки'],
      ['Команды движка', '/статус, /осмотр, /квесты, /помощь — репликой в лист'],
    ]);
  }

  // Слэш-команды листа: локальные работают на клиенте по /api/* и ход не
  // создают, движковые уходят обычной репликой (turn/commands.go).
  function slashCommands() {
    return [
      {
        name: '/статистика',
        aliases: ['/статы', '/stat'],
        title: 'здоровье, настроение, место, сессия',
        run: showStats,
      },
      {
        name: '/где',
        aliases: ['/местоположение', '/локация', '/место'],
        title: 'место, координаты и карта',
        run: showLocation,
      },
      {
        name: '/миры',
        title: 'список миров и активный',
        run: showWorlds,
      },
      {
        name: '/карта',
        title: 'открыть карту в правой панели',
        run: function () {
          selectGraphicsTab('map');
        },
      },
      {
        name: '/граф',
        title: 'открыть граф отношений',
        run: function () {
          selectGraphicsTab('graph');
        },
      },
      {
        name: '/книга',
        title: 'открыть мою книгу',
        run: toggleBook,
      },
      {
        name: '/модели',
        title: 'модели и роли',
        run: function () {
          openSettings('roles');
        },
      },
      {
        name: '/провайдеры',
        title: 'ключи, модели и лимиты',
        run: function () {
          openSettings('providers');
        },
      },
      {
        name: '/скачать',
        title: 'каталог моделей и загрузки',
        run: function () {
          openSettings('downloads');
        },
      },
      {
        name: '/мониторинг',
        title: 'слоты, машины и журнал',
        run: function () {
          openSettings('monitor');
        },
      },
      {
        name: '/генерация',
        title: 'llama-server и проверки',
        run: function () {
          openSettings('station');
        },
      },
      {
        name: '/настройки',
        aliases: ['/панель'],
        title: 'панель управления',
        run: function () {
          openSettings();
        },
      },
      {
        name: '/справка',
        aliases: ['/команды'],
        title: 'все команды листа',
        run: showHelp,
      },
      { name: '/статус', title: 'ход: состояние героя у мира', engine: true },
      { name: '/осмотр', title: 'ход: осмотреться', engine: true },
      { name: '/квесты', title: 'ход: журнал заданий', engine: true },
      { name: '/помощь', title: 'ход: подсказка мира', engine: true },
    ];
  }

  // --- Палитра команд (Ctrl+P) ---
  function commands() {
    const list = [
      {
        title: 'Статистика',
        shortcut: 'сведения',
        keywords: 'статистика состояние здоровье настроение герой сведения',
        run: showStats,
      },
      {
        title: 'Местоположение',
        shortcut: 'карта',
        keywords: 'местоположение где я место координаты карта',
        run: showLocation,
      },
      {
        title: 'Миры',
        shortcut: 'список',
        keywords: 'миры список вселенные активный',
        run: showWorlds,
      },
      {
        title: 'Карта',
        shortcut: 'панель',
        keywords: 'карта мира правая панель',
        run: function () {
          if (window.TNSWorkspace) window.TNSWorkspace.showGraphicsTab('map');
        },
      },
      {
        title: 'Граф отношений',
        shortcut: 'панель',
        keywords: 'граф отношения связи персонажи правая панель',
        run: function () {
          if (window.TNSWorkspace) window.TNSWorkspace.showGraphicsTab('graph');
        },
      },
      {
        title: 'Модели и роли',
        shortcut: 'настройки',
        keywords: 'модели роли привязки',
        run: function () {
          openSettings('roles');
        },
      },
      {
        title: 'Провайдеры',
        shortcut: 'настройки',
        keywords: 'провайдеры ключи api лимиты',
        run: function () {
          openSettings('providers');
        },
      },
      {
        title: 'Скачивание моделей',
        shortcut: 'настройки',
        keywords: 'скачать скачивание модели загрузки gguf',
        run: function () {
          openSettings('downloads');
        },
      },
      {
        title: 'Мониторинг',
        shortcut: 'настройки',
        keywords: 'мониторинг журнал слоты машины деградации',
        run: function () {
          openSettings('monitor');
        },
      },
      {
        title: 'Генерация',
        shortcut: 'настройки',
        keywords: 'генерация движок llama порты проверки',
        run: function () {
          openSettings('station');
        },
      },
      {
        title: 'Оформление',
        shortcut: 'тема',
        keywords: 'тема оформление светлая тёмная темная внешний вид',
        run: function () {
          openSettings('appearance');
        },
      },
      {
        title: 'Помощь',
        shortcut: '?',
        keywords: 'помощь команды справка',
        run: showHelp,
      },
      {
        title: 'Команды листа',
        shortcut: '/',
        keywords: 'слэш слеш slash команды список подсказки',
        run: function () {
          if (window.Chat && window.Chat.openSlash) window.Chat.openSlash();
        },
      },
      {
        title: 'Панель управления',
        shortcut: 'Ctrl+,',
        run: function () {
          if (window.controlPanel) window.controlPanel.open();
        },
      },
      { title: 'Моя книга', shortcut: 'Ctrl+B', run: toggleBook },
      { title: 'Карта и граф', shortcut: 'Ctrl+Shift+B', run: toggleRight },
      {
        title: 'Сохранить главу',
        shortcut: 'Ctrl+S',
        run: function () {
          saveButton.click();
        },
      },
    ];
    state.chapters.forEach(function (chapter) {
      list.push({
        title: chapter.title,
        shortcut: 'глава',
        run: function () {
          openChapter(chapter.id);
        },
      });
    });
    return list;
  }

  function renderCommands(query) {
    const text = (query || '').trim().toLowerCase();
    const filtered = commands().filter(function (command) {
      const haystack = (command.title + ' ' + (command.keywords || '')).toLowerCase();
      return haystack.indexOf(text) >= 0;
    });
    state.selected = 0;
    paletteList.innerHTML = '';
    filtered.forEach(function (command, index) {
      const item = document.createElement('li');
      item.className = 'palette-item' + (index === 0 ? ' selected' : '');
      const title = document.createElement('span');
      title.textContent = command.title;
      const key = document.createElement('kbd');
      key.textContent = command.shortcut;
      item.appendChild(title);
      item.appendChild(key);
      item.addEventListener('click', function () {
        palette.close();
        command.run();
      });
      paletteList.appendChild(item);
    });
    palette._filtered = filtered;
  }

  function openPalette() {
    paletteInput.value = '';
    renderCommands('');
    palette.showModal();
    paletteInput.focus();
  }

  function moveSelection(step) {
    const items = paletteList.querySelectorAll('.palette-item');
    if (!items.length) return;
    items[state.selected].classList.remove('selected');
    state.selected = (state.selected + step + items.length) % items.length;
    items[state.selected].classList.add('selected');
    items[state.selected].scrollIntoView({ block: 'nearest' });
  }

  function bindPalette() {
    paletteInput.addEventListener('input', function () {
      renderCommands(paletteInput.value);
    });
    paletteInput.addEventListener('keydown', function (event) {
      if (event.key === 'ArrowDown') {
        event.preventDefault();
        moveSelection(1);
      } else if (event.key === 'ArrowUp') {
        event.preventDefault();
        moveSelection(-1);
      } else if (event.key === 'Enter') {
        event.preventDefault();
        const command = (palette._filtered || [])[state.selected];
        palette.close();
        if (command) command.run();
      }
    });
    palette.addEventListener('click', function (event) {
      if (event.target === palette) palette.close();
    });
  }

  // --- Горячие клавиши и Ribbon ---
  function bindKeys() {
    document.addEventListener('click', function (event) {
      const button = event.target.closest('[data-action]');
      if (!button) return;
      if (button.dataset.action === 'toggle-book') toggleBook();
      if (button.dataset.action === 'close-book') closeBook();
      if (button.dataset.action === 'toggle-right') toggleRight();
      if (button.dataset.action === 'open-palette') openPalette();
      if (button.dataset.action === 'refresh-graphics') renderGraphics(currentMapTab());
    });

    document.addEventListener('keydown', function (event) {
      const key = event.key.toLowerCase();
      if (event.key === 'Escape' && bookPanel && !bookPanel.hidden && !document.querySelector('dialog[open]')) {
        closeBook();
        return;
      }
      if ((event.ctrlKey || event.metaKey) && key === 'p') {
        event.preventDefault();
        if (palette.open) {
          palette.close();
        } else {
          openPalette();
        }
      } else if ((event.ctrlKey || event.metaKey) && key === 'b') {
        event.preventDefault();
        if (event.shiftKey) {
          toggleRight();
        } else {
          toggleBook();
        }
      } else if ((event.ctrlKey || event.metaKey) && key === 's') {
        event.preventDefault();
        if (bookPanel && !bookPanel.hidden) saveButton.click();
      }
    });
  }

  // --- Карта и граф ---
  function currentMapTab() {
    const active = document.querySelector('[data-map-tab].is-active');
    return active ? active.dataset.mapTab : 'map';
  }

  function renderGraphics(tab) {
    const world = state.world || '';
    if (tab === 'graph' && window.TNSGraph) {
      window.TNSGraph.render(world);
    } else if (window.TNSMap) {
      window.TNSMap.render(world);
    }
  }

  function selectGraphicsTab(name) {
    if (bookPanel && !bookPanel.hidden) closeBook();
    document.querySelectorAll('[data-map-tab]').forEach(function (tab) {
      const on = tab.dataset.mapTab === name;
      tab.classList.toggle('is-active', on);
      tab.setAttribute('aria-selected', on ? 'true' : 'false');
    });
    document.querySelectorAll('[data-map-panel]').forEach(function (panel) {
      const on = panel.dataset.mapPanel === name;
      panel.classList.toggle('is-active', on);
      panel.hidden = !on;
    });
    if (isMobile()) {
      if (!workspace.classList.contains('is-right-open')) {
        workspace.classList.add('is-right-open');
        markCollapsed();
      }
    } else if (workspace.classList.contains('is-right-collapsed')) {
      workspace.classList.remove('is-right-collapsed');
      localStorage.setItem(STORAGE.rightCollapsed, '0');
      markCollapsed();
    }
    requestAnimationFrame(function () {
      renderGraphics(name);
    });
  }

  function bindGraphics() {
    document.querySelectorAll('[data-map-tab]').forEach(function (tab) {
      tab.addEventListener('click', function () {
        selectGraphicsTab(tab.dataset.mapTab);
      });
    });
    // Карта и граф читают цвета из CSS-переменных: после смены темы их нужно
    // перерисовать, иначе холст останется в старой палитре.
    document.addEventListener('tns:theme', function () {
      renderGraphics(currentMapTab());
    });
  }

  window.TNSWorkspace = { showGraphicsTab: selectGraphicsTab, slashCommands: slashCommands };

  // --- Чат: авторастущая строка и Enter без Shift ---
  function growChatInput() {
    if (!chatInput) return;
    chatInput.style.height = 'auto';
    chatInput.style.height = chatInput.scrollHeight + 'px';
    const log = document.getElementById('chat-log');
    if (log && !chatInput.disabled) log.scrollTop = log.scrollHeight;
  }

  function insertChatNewline() {
    if (!chatInput) return;
    const start = chatInput.selectionStart == null ? chatInput.value.length : chatInput.selectionStart;
    const end = chatInput.selectionEnd == null ? start : chatInput.selectionEnd;
    chatInput.setRangeText('\n', start, end, 'end');
    chatInput.dispatchEvent(new Event('input', { bubbles: true }));
    chatInput.focus();
  }

  function bindChatComposer() {
    if (!chatInput || !chatForm) return;
    chatInput.addEventListener('input', growChatInput);
    chatInput.addEventListener('keydown', function (event) {
      // Список слэш-команд перехватывает стрелки, Tab, Esc и Enter.
      if (window.Chat && window.Chat.slashKey && window.Chat.slashKey(event)) return;
      if (event.key !== 'Enter' || event.isComposing) return;
      if (event.altKey || event.shiftKey) {
        event.preventDefault();
        insertChatNewline();
        return;
      }
      event.preventDefault();
      if (typeof chatForm.requestSubmit === 'function') chatForm.requestSubmit();
      else chatForm.dispatchEvent(new Event('submit', { cancelable: true, bubbles: true }));
    });
    chatForm.addEventListener('submit', function () {
      setTimeout(growChatInput, 0);
    });
    const newline = document.getElementById('chat-newline');
    if (newline) newline.addEventListener('click', insertChatNewline);
    const log = document.getElementById('chat-log');
    if (log) {
      log.addEventListener('click', function (event) {
        // Клик по пустому полю листа ставит курсор в конец хвоста.
        if (event.target !== log) return;
        chatInput.focus();
        const end = chatInput.value.length;
        chatInput.setSelectionRange(end, end);
        chatInput.dispatchEvent(new Event('input', { bubbles: true }));
      });
    }
    growChatInput();
  }

  function syncWorld() {
    window.__activeSlug = state.world || '';
    if (rpWorld) {
      rpWorld.textContent = state.world ? 'мир ' + state.world : 'мир не выбран';
    }
    if (window.Chat) window.Chat.refresh();
    renderGraphics(currentMapTab());
  }

  // --- Ответы wex ---
  wex.json('/api/book/chapter', function (data) {
    showChapter(data);
  });
  wex.json('/api/book/save', function (data, target) {
    target.textContent = 'сохранено, версия ' + data.version;
  });
  wex.json('/api/llm/select', function (data, target) {
    target.textContent = '● ' + data.provider + ': выбор применится после перезапуска ядра';
    showBackend(data.provider);
  });

  // --- Запуск ---
  restoreLayout();
  bindResizers();
  bindPalette();
  bindKeys();
  bindGraphics();
  bindChatComposer();
  if (bookBackdrop) bookBackdrop.addEventListener('click', closeBook);
  if (bookClaimApprove) bookClaimApprove.addEventListener('click', approveBookClaim);
  editorContent.addEventListener('input', updateWordCount);
  updateWordCount();

  loadWorld().then(function () {
    syncWorld();
    loadToc();
    loadProviders();
  });
})();
