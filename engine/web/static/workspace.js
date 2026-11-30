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
  const fileTree = document.getElementById('file-tree');
  const tabBar = document.getElementById('tab-bar');
  const breadcrumbs = document.getElementById('breadcrumbs');
  const editorPane = document.getElementById('editor-pane');
  const editorContent = document.getElementById('editor-content');
  const outline = document.getElementById('outline-list');
  const wordCount = document.getElementById('word-count');
  const saveStatus = document.getElementById('save-status');
  const saveButton = document.getElementById('save-chapter');
  const llmSelect = document.getElementById('llm-select');
  const llmStatus = document.getElementById('llm-status');
  const palette = document.getElementById('command-palette');
  const paletteInput = document.getElementById('palette-input');
  const paletteList = document.getElementById('palette-list');

  const state = { world: '', chapters: [], tabs: [], active: 0, selected: 0 };

  // --- Панели: ширина, свёрнутость, ресайз ---
  function restoreLayout() {
    const left = localStorage.getItem(STORAGE.left);
    const right = localStorage.getItem(STORAGE.right);
    if (left) root.style.setProperty('--left-width', left + 'px');
    if (right) root.style.setProperty('--right-width', right + 'px');
    if (localStorage.getItem(STORAGE.leftCollapsed) === '1') workspace.classList.add('is-left-collapsed');
    if (localStorage.getItem(STORAGE.rightCollapsed) === '1') workspace.classList.add('is-right-collapsed');
    markCollapsed();
  }

  // markCollapsed держит aria-hidden панелей в согласии с классом сетки.
  function markCollapsed() {
    sidebarLeft.setAttribute('aria-hidden', workspace.classList.contains('is-left-collapsed') ? 'true' : 'false');
    sidebarRight.setAttribute('aria-hidden', workspace.classList.contains('is-right-collapsed') ? 'true' : 'false');
  }

  function toggleLeft() {
    const collapsed = workspace.classList.toggle('is-left-collapsed');
    localStorage.setItem(STORAGE.leftCollapsed, collapsed ? '1' : '0');
    markCollapsed();
  }

  function toggleRight() {
    const collapsed = workspace.classList.toggle('is-right-collapsed');
    localStorage.setItem(STORAGE.rightCollapsed, collapsed ? '1' : '0');
    markCollapsed();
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
            const width = Math.min(480, Math.max(180, window.innerWidth - ev.clientX));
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

  function openChapter(id) {
    if (!state.world || !id) return Promise.resolve();
    return fetch(chapterURL(id))
      .then(function (response) {
        if (!response.ok) throw new Error(String(response.status));
        return response.json();
      })
      .then(function (data) {
        showChapter(data);
        return data;
      })
      .catch(function (err) {
        breadcrumbs.textContent = 'Глава недоступна: ' + err.message;
      });
  }

  // showChapter раскладывает открытую главу по вкладке, крошкам и редактору.
  function showChapter(data) {
    state.active = data.chapter_id;
    editorContent.textContent = data.text || '';
    breadcrumbs.textContent = (state.world ? state.world + ' / ' : '') + data.title;
    document.title = 'TNS — ' + data.title;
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

  // --- Палитра команд (Ctrl+P) ---
  function commands() {
    const list = [
      { title: 'Переключить левую панель', shortcut: 'Ctrl+B', run: toggleLeft },
      { title: 'Переключить правую панель', shortcut: 'Ctrl+Shift+B', run: toggleRight },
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
      return command.title.toLowerCase().indexOf(text) >= 0;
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
      if (button.dataset.action === 'toggle-left') toggleLeft();
      if (button.dataset.action === 'toggle-right') toggleRight();
      if (button.dataset.action === 'open-palette') openPalette();
    });

    document.addEventListener('keydown', function (event) {
      const key = event.key.toLowerCase();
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
          toggleLeft();
        }
      } else if ((event.ctrlKey || event.metaKey) && key === 's') {
        event.preventDefault();
        saveButton.click();
      }
    });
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
  editorContent.addEventListener('input', updateWordCount);
  updateWordCount();

  loadWorld().then(function () {
    loadToc().then(function () {
      const last = Number(localStorage.getItem(STORAGE.chapter));
      if (last) openChapter(last);
    });
    loadProviders();
  });
})();
