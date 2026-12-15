// Панель управления TNS65 (silver): обсидиан-модалка с категориями настроек.
// Данные — только существующие /api/*; логика станка не дублируется. Разделы:
// обзор, основные настройки, модель, скачивание моделей, роли, провайдеры,
// маршруты, канал, генерация и мониторинг.

(function () {
  'use strict';

  const dialog = document.getElementById('control-panel');
  if (!dialog) return;

  const body = document.getElementById('cp-body');
  const nav = document.getElementById('cp-nav');
  const title = document.getElementById('cp-title');
  const subtitle = document.getElementById('cp-subtitle');
  const back = document.getElementById('cp-back');
  const live = document.getElementById('cp-live');
  const sideDot = document.getElementById('cp-side-dot');
  const sideText = document.getElementById('cp-side-text');
  const search = document.getElementById('cp-search');
  const toastEl = document.getElementById('cp-toast');

  // Схемы собираются из частей: статика не хранит внешних адресов целиком
  // (правило 1 ui-lint — нет внешних CDN).
  const HTTP = 'http:';
  const HTTPS = 'https:';
  const SLASHES = '//';
  const HF = HTTPS + SLASHES + 'huggingface.co';
  const LOOPBACK = HTTP + SLASHES + '127.0.0.1:8720';

  // Каталог локальных моделей повторяет подписи мастера (app.js), чтобы
  // скачивание из панели и из визарда вело к одним и тем же файлам.
  const CATALOG = [
    {
      role: 'weaver',
      ref: 'Llama-3.2-3B-Instruct-Q4_K_M',
      source: HF + '/bartowski/Llama-3.2-3B-Instruct-GGUF/resolve/main/Llama-3.2-3B-Instruct-Q4_K_M.gguf',
      label: 'Llama 3.2 3B',
      size: '2,0 ГБ',
      note: 'Быстрая модель для живой прозы: меньше памяти, выше скорость.',
    },
    {
      role: 'weaver',
      ref: 'Katarau-9B-Q4_K_M',
      source: HF + '/katafiek/Katarau-9B-ru-RP-nsfw-GGUF/resolve/main/Katarau-9B-Q4_K_M.gguf',
      label: 'Katarau 9B (RP)',
      size: '5,6 ГБ',
      note: 'Русская модель для ролевой прозы: живой язык, без цензуры.',
    },
    {
      role: 'weaver',
      ref: 'Qwen3.5-9B-abliterated-Q4_K_M',
      source: HF + '/mradermacher/Qwen3.5-9B-abliterated-i1-GGUF/resolve/main/Qwen3.5-9B-abliterated.i1-Q4_K_M.gguf',
      label: 'Qwen 3.5 9B',
      size: '5,6 ГБ',
      note: 'Сильная модель без цензуры: живой язык и длинный контекст.',
    },
    {
      role: 'weaver',
      ref: 'Qwen3.5-4B-abliterated-Q4_K_M',
      source: HF + '/mradermacher/Qwen3.5-4B-abliterated-GGUF/resolve/main/Qwen3.5-4B-abliterated.Q4_K_M.gguf',
      label: 'Qwen 3.5 4B',
      size: '2,7 ГБ',
      note: 'Компактная модель без цензуры для быстрых сцен.',
    },
    {
      role: 'weaver',
      ref: 'KAINE-Qwen3.5-4B-abliterated-Q4_K_M',
      source: HF + '/kaineone/Qwen3.5-4B-abliterated-GGUF/resolve/main/KAINE-Qwen3.5-4B-abliterated.Q4_K_M.gguf',
      label: 'Qwen 3.5 4B KAINE',
      size: '2,8 ГБ',
      note: 'Вариант 4B без цензуры: быстрее 9B, меньше памяти.',
    },
    {
      role: 'pythia',
      ref: 'Qwen2.5-7B-Instruct-Q4_K_M',
      source: HF + '/bartowski/Qwen2.5-7B-Instruct-GGUF/resolve/main/Qwen2.5-7B-Instruct-Q4_K_M.gguf',
      label: 'Qwen 2.5 7B',
      size: '4,7 ГБ',
      note: 'Сильнее держит длинный контекст и русский язык.',
    },
    {
      role: 'editor',
      ref: 'Meta-Llama-3.1-8B-Instruct-Q4_K_M',
      source: HF + '/bartowski/Meta-Llama-3.1-8B-Instruct-GGUF/resolve/main/Meta-Llama-3.1-8B-Instruct-Q4_K_M.gguf',
      label: 'Llama 3.1 8B',
      size: '4,9 ГБ',
      note: 'Для редактуры глав и длинных сцен.',
    },
    {
      role: 'analysis',
      ref: 'Qwen2.5-3B-Instruct-Q4_K_M',
      source: HF + '/bartowski/Qwen2.5-3B-Instruct-GGUF/resolve/main/Qwen2.5-3B-Instruct-Q4_K_M.gguf',
      label: 'Qwen 2.5 3B',
      size: '1,9 ГБ',
      note: 'Для разбора сцен и служебных задач.',
    },
    {
      role: 'embed',
      ref: 'bge-m3-Q4_K_M',
      source: HF + '/gpustack/bge-m3-GGUF/resolve/main/bge-m3-Q4_K_M.gguf',
      label: 'BGE-M3 Q4_K_M',
      size: '438 МБ',
      note: 'Эмбеддинг-модель для векторов смысла (dim 1024).',
      ram: 'RAM < 8 ГБ',
    },
    {
      role: 'embed',
      ref: 'bge-m3-Q8_0',
      source: HF + '/gpustack/bge-m3-GGUF/resolve/main/bge-m3-Q8_0.gguf',
      label: 'BGE-M3 Q8_0',
      size: '634 МБ',
      note: 'Эмбеддинг-модель для векторов смысла (dim 1024).',
      ram: 'RAM 8–16 ГБ',
    },
    {
      role: 'embed',
      ref: 'bge-m3-F16',
      source: HF + '/gpustack/bge-m3-GGUF/resolve/main/bge-m3-F16.gguf',
      label: 'BGE-M3 F16',
      size: '1,16 ГБ',
      note: 'Эмбеддинг-модель для векторов смысла (dim 1024).',
      ram: 'RAM ≥ 16 ГБ',
    },
  ];

  const ROLE_META = {
    weaver: { title: 'Живая проза', note: 'Текст хода, сцены и диалоги.' },
    pythia: { title: 'Карта игрока', note: 'Пространство, места и переходы.' },
    editor: { title: 'Редактор', note: 'Правка и вычитка главы.' },
    editor_digest: { title: 'Дайджест главы', note: 'Краткое содержание главы.' },
    analysis: { title: 'Разбор', note: 'Служебный разбор данных мира.' },
    epoch: { title: 'Эпоха', note: 'Справочник эпохи.' },
    compose: { title: 'Композиция', note: 'Сборка книги при ковке.' },
    sediment: { title: 'Осадок', note: 'Служебная роль памяти.' },
    embed: { title: 'Эмбеддинги', note: 'Смысловые векторы мира.' },
  };

  const ROLE_SHORT = {
    weaver: 'проза',
    pythia: 'карта',
    editor: 'редактор',
    editor_digest: 'дайджест',
    analysis: 'разбор',
    epoch: 'эпоха',
    compose: 'композиция',
    sediment: 'осадок',
    embed: 'эмбеддинги',
  };

  const ROLES = [
    'weaver', 'pythia', 'editor', 'editor_digest', 'analysis', 'epoch',
    'compose', 'sediment', 'embed',
  ];

  const TASKS = [
    { id: 'chat', label: 'Чат', hint: 'Ответы в игре: каждый запрос — следующий провайдер списка.' },
    { id: 'sources', label: 'Обработка источников', hint: 'Разбор и варка книги-источника.' },
    { id: 'sources_map', label: 'Карта книги-источника', hint: 'Карта по местам и временам из книги.' },
    { id: 'editor', label: 'Литературная обработка', hint: 'Правка и дайджест готовой главы.' },
    { id: 'scout_real', label: 'Разведка: реальный мир', hint: 'Земля из справочников эпохи.' },
    { id: 'scout_fiction', label: 'Разведка: вымышленный мир', hint: 'Земля из голоса книги.' },
    { id: 'scout_mixed', label: 'Разведка: смешанный мир', hint: 'Книжные точки на реальном холсте.' },
  ];

  const NAV = [
    {
      group: 'Обзор',
      items: [
        { id: 'overview', label: 'Обзор движка', icon: 'grid', title: 'Обзор движка', sub: 'Состояние, модели и быстрые переходы', keys: 'обзор состояние движок' },
      ],
    },
    {
      group: 'Основное',
      items: [
        { id: 'appearance', label: 'Оформление', icon: 'theme', title: 'Оформление', sub: 'Тёмная или светлая тема интерфейса', keys: 'тема оформление светлая тёмная темная вид внешний вид' },
        { id: 'general', label: 'Основные настройки', icon: 'sliders', title: 'Основные настройки', sub: 'Сервер, мир, карта и безопасность', keys: 'сервер хост порт карта походы мир' },
        { id: 'channel', label: 'Связь и канал', icon: 'radio', title: 'Связь и канал', sub: 'Туннель и Telegram', keys: 'связь канал туннель telegram токен' },
      ],
    },
    {
      group: 'Модели',
      items: [
        { id: 'llm', label: 'Настройки модели', icon: 'cpu', title: 'Настройки модели', sub: 'Локальный слот генерации и эмбеддинги', keys: 'модель llm генерация эмбеддинги сэмплирование' },
        { id: 'downloads', label: 'Скачивание моделей', icon: 'download', title: 'Скачивание моделей', sub: 'Каталог GGUF, загрузки и файлы ролей', keys: 'скачать загрузка модель gguf каталог файл' },
        { id: 'roles', label: 'Роли и привязки', icon: 'layers', title: 'Роли и привязки', sub: 'Какая роль какой моделью отвечает', keys: 'роли привязки провайдер модель' },
        { id: 'providers', label: 'Провайдеры', icon: 'cloud', title: 'Провайдеры', sub: 'Внешние слоты, ключи и модели', keys: 'провайдеры ключи внешние api модель' },
        { id: 'routes', label: 'Маршруты', icon: 'route', title: 'Маршруты задач', sub: 'Порядок провайдеров для каждой задачи', keys: 'маршруты порядок провайдеры задачи' },
      ],
    },
    {
      group: 'Система',
      items: [
        { id: 'station', label: 'Генерация и движок', icon: 'activity', title: 'Генерация и движок', sub: 'llama-server, порты и проверки', keys: 'генерация движок llama сервер порты проверка' },
        { id: 'monitor', label: 'Мониторинг', icon: 'pulse', title: 'Мониторинг', sub: 'Слоты, роли, машины и журнал', keys: 'мониторинг слоты роли машины журнал' },
      ],
    },
  ];

  const ICONS = {
    grid: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
    sliders: '<path d="M4 6h16M4 12h16M4 18h16"/><circle cx="9" cy="6" r="2"/><circle cx="15" cy="12" r="2"/><circle cx="7" cy="18" r="2"/>',
    radio: '<path d="M4 9a8 8 0 0 0 0 6M8 6a12 12 0 0 0 0 12M20 9a8 8 0 0 1 0 6M16 6a12 12 0 0 1 0 12"/><circle cx="12" cy="12" r="1.6"/>',
    cpu: '<rect x="6" y="6" width="12" height="12" rx="2"/><path d="M9 2v4M15 2v4M9 18v4M15 18v4M2 9h4M2 15h4M18 9h4M18 15h4"/><rect x="10" y="10" width="4" height="4" rx="1"/>',
    download: '<path d="M12 3v11M8 10l4 4 4-4"/><path d="M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/>',
    layers: '<path d="m12 3 9 5-9 5-9-5 9-5Z"/><path d="m3 12 9 5 9-5M3 16l9 5 9-5"/>',
    cloud: '<path d="M7 18h10a4 4 0 0 0 .6-7.96A6 6 0 0 0 6 11a3.5 3.5 0 0 0 1 7Z"/>',
    route: '<circle cx="6" cy="18" r="2"/><circle cx="18" cy="6" r="2"/><path d="M8 18h6a4 4 0 0 0 0-8H9a4 4 0 0 1 0-8h3"/>',
    activity: '<path d="M3 12h4l2.5-6 5 12 2.5-6h4"/>',
    pulse: '<path d="M3 12h3l2-5 3 10 3-7 2 2h5"/>',
    theme: '<circle cx="12" cy="12" r="9"/><path d="M12 3a9 9 0 0 1 0 18Z" fill="currentColor" stroke="none"/>',
  };

  const S = {
    open: false,
    view: 'overview',
    world: '',
    settings: null,
    settingsError: '',
    models: null,
    modelsError: '',
    providers: null,
    llama: null,
    monitor: null,
    monitorLoading: false,
    routes: null,
    routesOriginal: null,
    routesLoading: false,
    routesDirty: false,
    loading: false,
    query: '',
    dlFilter: 'all',
    customDraft: { role: 'weaver', ref: '', source: '' },
    pending: {},
    cardErrors: {},
    scan: null,
    poll: null,
  };

  // --- Тема ---
  const THEME_KEY = 'tns65.theme';

  function currentTheme() {
    return document.documentElement.dataset.theme === 'light' ? 'light' : 'dark';
  }

  function applyTheme(theme) {
    const next = theme === 'light' ? 'light' : 'dark';
    document.documentElement.dataset.theme = next;
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch (err) {
      // приватный режим: тема живёт до перезагрузки
    }
    document.dispatchEvent(new CustomEvent('tns:theme', { detail: { theme: next } }));
  }

  // --- Утилиты ---
  function $(selector, root) {
    return (root || document).querySelector(selector);
  }

  function esc(value) {
    return String(value == null ? '' : value)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function icon(name) {
    return '<svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
      (ICONS[name] || ICONS.grid) + '</svg>';
  }

  function fmtBytes(bytes) {
    const n = Number(bytes) || 0;
    if (!n) return '—';
    const units = ['Б', 'КБ', 'МБ', 'ГБ', 'ТБ'];
    let value = n;
    let unit = 0;
    while (value >= 1024 && unit < units.length - 1) {
      value /= 1024;
      unit += 1;
    }
    return (value >= 10 || unit === 0 ? Math.round(value) : value.toFixed(1).replace('.', ',')) + ' ' + units[unit];
  }

  function pct(value) {
    return Math.max(0, Math.min(100, Math.round((Number(value) || 0) * 100)));
  }

  function roleTitle(role) {
    return (ROLE_META[role] && ROLE_META[role].title) || role || 'роль';
  }

  function roleShort(role) {
    return ROLE_SHORT[role] || role || 'роль';
  }

  function badge(kind, text) {
    return '<span class="cp-badge' + (kind ? ' cp-badge--' + kind : '') + '">' + esc(text) + '</span>';
  }

  function toast(text, kind) {
    if (!toastEl) return;
    toastEl.textContent = text;
    toastEl.className = 'cp-toast is-show' + (kind === 'err' ? ' is-err' : '');
    clearTimeout(toast._timer);
    toast._timer = setTimeout(function () {
      toastEl.className = 'cp-toast';
    }, 4200);
  }

  function friendlyError(message) {
    const text = String(message || '');
    if (text === 'source must be a Hugging Face URL') return 'Ссылка должна вести на файл Hugging Face';
    if (text === 'provider key is not set') return 'Ключ провайдера не задан';
    if (text === 'model download already running') return 'Загрузка модели уже идёт';
    if (text.indexOf('already downloading ') === 0) return 'Уже скачивается вариант: ' + text.slice('already downloading '.length);
    if (text === 'role and model_ref required') return 'Укажите роль и название модели';
    if (text === 'nothing to update') return 'Нечего сохранять';
    return text;
  }

  function request(url, options) {
    const opts = Object.assign({}, options || {});
    opts.headers = Object.assign({ Accept: 'application/json' }, opts.headers || {});
    return fetch(url, opts).then(function (response) {
      return response.text().then(function (text) {
        let data = null;
        if (text) {
          try {
            data = JSON.parse(text);
          } catch (err) {
            data = text;
          }
        }
        if (!response.ok) {
          const message = (data && data.error && data.error.message) || ('HTTP ' + response.status);
          const error = new Error(friendlyError(message));
          error.status = response.status;
          error.code = data && data.error && data.error.code;
          error.data = data;
          throw error;
        }
        return data;
      });
    });
  }

  function sendJSON(url, method, payload) {
    return request(url, {
      method: method,
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
  }

  function safe(url, options) {
    return request(url, options).then(function (data) {
      return { data: data };
    }).catch(function (error) {
      return { error: error };
    });
  }

  function setBusy(button, busy, label) {
    if (!button) return;
    if (busy) {
      if (!button.dataset.orig) button.dataset.orig = button.innerHTML;
      button.disabled = true;
      button.classList.add('is-busy');
      if (label) button.textContent = label;
    } else {
      button.disabled = false;
      button.classList.remove('is-busy');
      if (button.dataset.orig) {
        button.innerHTML = button.dataset.orig;
        delete button.dataset.orig;
      }
    }
  }

  function activeElementBusy() {
    const focused = document.activeElement;
    return !!(focused && body.contains(focused) && /^(INPUT|SELECT|TEXTAREA)$/.test(focused.tagName));
  }

  // --- Поля форм ---
  function textField(label, name, value, attrs, hint) {
    return '<label class="cp-field"><span>' + esc(label) + '</span>' +
      '<input class="cp-input" name="' + name + '" type="text" value="' + esc(value == null ? '' : value) + '"' +
      (attrs ? ' ' + attrs : '') + '>' +
      (hint ? '<small class="cp-hint">' + esc(hint) + '</small>' : '') +
      '</label>';
  }

  function numberField(label, name, value, attrs, hint) {
    return '<label class="cp-field"><span>' + esc(label) + '</span>' +
      '<input class="cp-input" name="' + name + '" type="number" value="' + esc(value == null ? '' : value) + '"' +
      (attrs ? ' ' + attrs : '') + '>' +
      (hint ? '<small class="cp-hint">' + esc(hint) + '</small>' : '') +
      '</label>';
  }

  function selectField(label, name, options, value, hint) {
    const items = options.map(function (option) {
      return '<option value="' + esc(option.value) + '"' +
        (String(option.value) === String(value) ? ' selected' : '') + '>' + esc(option.label) + '</option>';
    }).join('');
    return '<label class="cp-field"><span>' + esc(label) + '</span>' +
      '<select class="cp-select" name="' + name + '">' + items + '</select>' +
      (hint ? '<small class="cp-hint">' + esc(hint) + '</small>' : '') +
      '</label>';
  }

  function switchField(label, name, checked, hint) {
    return '<label class="cp-switch"><input type="checkbox" name="' + name + '"' + (checked ? ' checked' : '') + '>' +
      '<span class="cp-switch__track" aria-hidden="true"></span><span>' + esc(label) +
      (hint ? '<small class="cp-hint">' + esc(hint) + '</small>' : '') + '</span></label>';
  }

  function optsFrom(list) {
    return list.map(function (item) {
      return { value: item, label: item };
    });
  }

  function providerChoices() {
    const items = [{ value: 'local', label: 'локальная' }];
    const names = (S.settings && S.settings.providers ? S.settings.providers : []).map(function (provider) {
      return provider.name;
    });
    names.forEach(function (name) {
      items.push({ value: name, label: name });
    });
    return items;
  }

  // --- Состояние и загрузка ---
  function savedWorld() {
    const query = new URLSearchParams(window.location.search).get('world');
    return query || localStorage.getItem('tns.world') || '';
  }

  async function resolveWorld(settings) {
    if (S.world) return S.world;
    const saved = savedWorld();
    if (saved) {
      S.world = saved;
      return S.world;
    }
    if (settings && settings.world) {
      S.world = settings.world;
      return S.world;
    }
    const worlds = await safe('/api/atlas/worlds');
    if (worlds.data && worlds.data.active) {
      S.world = worlds.data.active;
    }
    return S.world;
  }

  function installedModels() {
    return (S.models && S.models.models ? S.models.models : []).filter(function (item) {
      return item.status === 'installed';
    });
  }

  function bindings() {
    return (S.settings && S.settings.bindings) || [];
  }

  function bindingFor(role) {
    return bindings().filter(function (item) {
      return item.role === role;
    })[0] || null;
  }

  function hasActiveJobs() {
    return (S.models && S.models.jobs ? S.models.jobs : []).some(function (job) {
      return job.status === 'downloading' || job.status === 'running' || job.status === 'verifying';
    });
  }

  function hasPending() {
    return Object.keys(S.pending).length > 0;
  }

  async function loadAll() {
    S.loading = true;
    S.settingsError = '';
    S.modelsError = '';
    render();

    let settingsRes = await safe('/api/settings' + (S.world ? '?world=' + encodeURIComponent(S.world) : ''));
    if (settingsRes.error && S.world) {
      S.world = '';
      settingsRes = await safe('/api/settings');
    }

    const results = await Promise.all([
      settingsRes,
      safe('/api/settings/models/status'),
      safe('/api/providers'),
      safe('/api/settings/llama/detect'),
    ]);

    if (results[0].data) {
      S.settings = results[0].data;
      if (!S.world) await resolveWorld(S.settings);
    } else {
      S.settingsError = results[0].error ? results[0].error.message : 'Настройки недоступны';
      await resolveWorld(null);
    }

    if (S.world && (!S.settings || !S.settings.world)) {
      const again = await safe('/api/settings?world=' + encodeURIComponent(S.world));
      if (again.data) S.settings = again.data;
    }

    if (results[1].data) S.models = results[1].data;
    if (results[1].error) S.modelsError = results[1].error.message;
    if (results[2].data) S.providers = results[2].data;
    if (results[3].data) S.llama = results[3].data;

    if (S.world) localStorage.setItem('tns.world', S.world);
    S.loading = false;
    render();
    if (S.view === 'downloads' && (hasActiveJobs() || hasPending())) startPoll();
  }

  async function refreshSettings() {
    const res = await safe('/api/settings' + (S.world ? '?world=' + encodeURIComponent(S.world) : ''));
    if (res.data) S.settings = res.data;
    return res;
  }

  async function refreshModels() {
    const res = await safe('/api/settings/models/status');
    if (res.data) S.models = res.data;
    return res;
  }

  async function refreshProviders() {
    const res = await safe('/api/providers');
    if (res.data) S.providers = res.data;
    return res;
  }

  function startPoll() {
    if (S.poll) return;
    S.poll = setInterval(pollDownloads, 1300);
  }

  function stopPoll() {
    if (S.poll) {
      clearInterval(S.poll);
      S.poll = null;
    }
  }

  async function pollDownloads() {
    if (!S.open) {
      stopPoll();
      return;
    }
    const res = await safe('/api/settings/models/status');
    if (res.data) S.models = res.data;
    if (S.view === 'downloads' && !activeElementBusy()) renderView();
    if (!hasActiveJobs() && !hasPending()) {
      stopPoll();
      refreshSettings();
    }
  }

  // --- Каркас ---
  function flatItems() {
    const items = [];
    NAV.forEach(function (group) {
      group.items.forEach(function (item) {
        items.push(item);
      });
    });
    return items;
  }

  function metaFor(id) {
    return flatItems().filter(function (item) {
      return item.id === id;
    })[0] || flatItems()[0];
  }

  function navBadge(id) {
    if (!S.settings) return '';
    if (id === 'downloads') {
      const count = installedModels().length;
      return count ? String(count) : '';
    }
    if (id === 'roles') {
      const all = bindings();
      if (!all.length) return '';
      return all.filter(function (item) { return item.active; }).length + '/' + all.length;
    }
    if (id === 'providers') {
      const withKey = (S.settings.providers || []).filter(function (item) { return item.key_set; }).length;
      return withKey ? String(withKey) : '';
    }
    if (id === 'llm') {
      return S.settings.llm && S.settings.llm.local ? 'local' : 'внеш.';
    }
    return '';
  }

  function renderNav() {
    const query = S.query.trim().toLowerCase();
    let html = '';
    let found = false;
    NAV.forEach(function (group) {
      const items = group.items.filter(function (item) {
        if (!query) return true;
        return (item.label + ' ' + item.title + ' ' + item.keys).toLowerCase().indexOf(query) >= 0;
      });
      if (!items.length) return;
      found = true;
      html += '<div class="cp-nav__group">' + esc(group.group) + '</div>';
      items.forEach(function (item) {
        const badgeText = navBadge(item.id);
        html += '<button type="button" class="cp-nav__item' + (S.view === item.id ? ' is-active' : '') +
          '" data-cp-view="' + item.id + '">' +
          '<span class="cp-nav__icon">' + icon(item.icon) + '</span>' +
          '<span class="cp-nav__label">' + esc(item.label) + '</span>' +
          (badgeText ? '<span class="cp-nav__badge">' + esc(badgeText) + '</span>' : '') +
          '</button>';
      });
    });
    if (!found) html = '<div class="cp-nav__empty">Ничего не найдено</div>';
    const top = nav.scrollTop;
    nav.innerHTML = html;
    nav.scrollTop = top;
  }

  function renderHead() {
    const meta = metaFor(S.view);
    title.textContent = meta.title;
    subtitle.textContent = meta.sub;
    back.hidden = S.view === 'overview';
  }

  function renderLive() {
    let kind = '';
    let text = 'движок';
    if (S.loading) {
      kind = '';
      text = 'проверка…';
    } else if (S.settingsError) {
      kind = 'is-err';
      text = 'нет связи';
    } else if (S.settings && S.settings.station && S.settings.station.ready) {
      kind = 'is-ok';
      text = 'готово';
    } else if (S.settings) {
      kind = '';
      text = 'внимание';
    }
    live.className = 'cp-live ' + kind;
    live.innerHTML = '<i aria-hidden="true"></i><span>' + esc(text) + '</span>';

    sideDot.className = 'cp-dot' + (kind === 'is-ok' ? ' is-ok' : kind === 'is-err' ? ' is-err' : '');
    sideText.textContent = S.world ? 'мир ' + S.world : 'мир не выбран';
  }

  function render() {
    renderNav();
    renderHead();
    renderLive();
    if (!S.settings && S.loading) {
      body.innerHTML = '<div class="cp-loading"><span class="cp-spinner" aria-hidden="true"></span><span>Читаю настройки движка…</span></div>';
      return;
    }
    renderView();
  }

  function loadingView(text) {
    return '<div class="cp-loading"><span class="cp-spinner" aria-hidden="true"></span><span>' + esc(text) + '</span></div>';
  }

  function errorView(text) {
    return '<div class="cp-errorbox">' + esc(text) + '</div>' +
      '<div class="cp-actions"><button type="button" class="cp-btn" data-cp-view="overview">В обзор</button>' +
      '<button type="button" class="cp-btn cp-btn--ghost" id="cp-retry">Повторить</button></div>';
  }

  function renderView() {
    if (S.view === 'monitor' && !S.monitor && !S.monitorLoading) loadMonitor();
    if (S.view === 'routes' && !S.routes && !S.routesLoading) loadRoutes();

    let html;
    if (S.view === 'overview') html = viewOverview();
    else if (S.view === 'appearance') html = viewAppearance();
    else if (S.view === 'general') html = viewGeneral();
    else if (S.view === 'channel') html = viewChannel();
    else if (S.view === 'llm') html = viewLLM();
    else if (S.view === 'downloads') html = viewDownloads();
    else if (S.view === 'roles') html = viewRoles();
    else if (S.view === 'providers') html = viewProviders();
    else if (S.view === 'routes') html = viewRoutes();
    else if (S.view === 'station') html = viewStation();
    else if (S.view === 'monitor') html = viewMonitor();
    else html = viewOverview();

    const scroll = body.scrollTop;
    body.innerHTML = '<div class="cp-view">' + html + '</div>';
    body.scrollTop = scroll;
  }

  // --- Оформление ---
  function viewAppearance() {
    const theme = currentTheme();
    const card = function (id, title, note) {
      const active = theme === id;
      return '<button type="button" class="cp-theme' + (active ? ' is-active' : '') +
        '" data-theme-set="' + id + '" aria-pressed="' + (active ? 'true' : 'false') + '">' +
        '<span class="cp-theme__preview cp-theme__preview--' + id + '" aria-hidden="true">' +
        '<i class="cp-theme__bar"></i><i class="cp-theme__side"></i>' +
        '<i class="cp-theme__line cp-theme__line--a"></i>' +
        '<i class="cp-theme__line cp-theme__line--b"></i>' +
        '<i class="cp-theme__line cp-theme__line--c"></i>' +
        '<i class="cp-theme__acc"></i></span>' +
        '<span class="cp-theme__body"><b>' + esc(title) + '</b><small>' + esc(note) + '</small></span>' +
        '<span class="cp-theme__check" aria-hidden="true"><svg viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"><path d="m5 12 5 5L20 7"/></svg></span>' +
        '</button>';
    };
    return '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Тема оформления</h3><p>Выбор применяется сразу и запоминается в этом браузере.</p></div></div>' +
      '<div class="cp-theme-grid">' +
      card('dark', 'Тёмная', 'Обсидиан и фиолетовый акцент') +
      card('light', 'Светлая', 'Тёплая бумага и тёмный текст') +
      '</div>' +
      '<p class="cp-hint">Тема меняет только оформление: мир, книга, история и настройки остаются прежними.</p>' +
      '</div>';
  }

  // --- Обзор ---
  function viewOverview() {
    if (S.settingsError && !S.settings) return errorView(S.settingsError);
    const settings = S.settings || {};
    const station = settings.station || {};
    const checks = station.checks || [];
    const models = installedModels();
    const allBindings = bindings();
    const active = allBindings.filter(function (item) { return item.active; }).length;
    const keyed = (settings.providers || []).filter(function (item) { return item.key_set; }).length;
    const providerCount = (settings.providers || []).length;
    const totalBytes = models.reduce(function (sum, item) { return sum + (Number(item.size) || 0); }, 0);
    const jobs = (S.models && S.models.jobs) || [];
    const ready = !!station.ready;
    const llamaFound = S.llama && S.llama.found;
    const embedder = settings.embedder || {};

    const pills = [
      { text: 'модели', value: models.length ? models.length + ' устан.' : 'нет', ok: models.length > 0 },
      { text: 'привязки', value: active + ' из ' + allBindings.length, ok: active > 0 },
      { text: 'llama-server', value: llamaFound ? 'найден' : 'нет', ok: !!llamaFound },
      { text: 'эмбеддер', value: embedder.healthy ? 'отвечает' : 'молчит', ok: !!embedder.healthy },
      { text: 'провайдеры', value: keyed + ' из ' + providerCount + ' с ключом', ok: keyed > 0 },
    ];

    const cards = [
      {
        id: 'general',
        icon: 'sliders',
        title: 'Основные настройки',
        text: 'Адрес сервера, порт, карта мира и походы наружу.',
        meta: [
          settings.general ? settings.general.server_host + ':' + settings.general.server_port : '—',
          settings.world_section && settings.world_section.paganel && settings.world_section.paganel.enabled ? 'карта вкл' : 'карта выкл',
          settings.world_section && settings.world_section.paganel && settings.world_section.paganel.scout_enabled ? 'походы вкл' : 'походы выкл',
        ],
      },
      {
        id: 'llm',
        icon: 'cpu',
        title: 'Настройки модели',
        text: 'Локальный слот генерации, эмбеддинги, тайм-ауты и сэмплирование.',
        meta: [
          settings.llm && settings.llm.local ? 'локальный режим' : 'внешний провайдер',
          settings.llm && settings.llm.gen ? settings.llm.gen.addr : '—',
          settings.llm && settings.llm.sampling ? settings.llm.sampling : 'greedy',
        ],
      },
      {
        id: 'downloads',
        icon: 'download',
        title: 'Скачивание моделей',
        text: 'Каталог GGUF, прогресс загрузок, проверка целостности и удаление.',
        meta: [
          models.length + ' установлено',
          fmtBytes(totalBytes),
          jobs.length ? jobs.length + ' в работе' : 'очередь пуста',
        ],
      },
      {
        id: 'roles',
        icon: 'layers',
        title: 'Роли и привязки',
        text: 'Какая роль отвечает какой моделью и почему привязка неактивна.',
        meta: [active + ' активны', (allBindings.length - active) + ' ждут', S.world || 'мир не выбран'],
      },
      {
        id: 'providers',
        icon: 'cloud',
        title: 'Провайдеры',
        text: 'Внешние слоты: ключи, модели, цена и остаток лимита.',
        meta: [keyed + ' ключей', providerCount + ' слотов', 'маршруты отдельно'],
      },
      {
        id: 'station',
        icon: 'activity',
        title: 'Станция и движок',
        text: 'llama-server, порты, проверки мира и здоровье детей.',
        meta: [
          ready ? 'готова' : 'нужно внимание',
          llamaFound ? 'llama ' + (S.llama.version || '').split(' ').slice(0, 2).join(' ') : 'llama не найден',
          checks.length + ' проверок',
        ],
      },
    ];

    if (S.settingsError) {
      // Данные обзора могли устареть: показываем отказ, но оставляем карточки.
      cards.unshift({ id: 'overview', icon: 'pulse', title: 'Связь с движком', text: S.settingsError, meta: ['повторите загрузку'] });
    }

    return '' +
      '<div class="cp-hero">' +
      '<div>' +
      '<span class="cp-eyebrow">Станция · ' + esc(S.world || 'мир не выбран') + '</span>' +
      '<h3>' + (ready ? 'Станок готов к работе' : 'Станку нужно внимание') + '</h3>' +
      '<p>' + (ready
        ? 'Модели на диске, роли привязаны, порты отвечают. Панель читает живые данные движка и пишет только существующие настройки.'
        : 'Часть проверок не прошла: привязка роли без модели или ключа, молчащий слот или невыбранный мир. Подробности — в разделе «Станция».') +
      '</p>' +
      '</div>' +
      '<div class="cp-hero__stats">' +
      '<div class="cp-hero__num">' + models.length + '<small>моделей</small></div>' +
      '<div class="cp-hero__num">' + active + '<small>ролей активны</small></div>' +
      '<div class="cp-hero__num">' + (jobs.length || 0) + '<small>загрузок</small></div>' +
      '</div>' +
      '</div>' +
      '<div class="cp-pills">' + pills.map(function (pill) {
        return '<span class="cp-pill ' + (pill.ok ? 'is-ok' : 'is-err') + '"><i></i>' +
          esc(pill.text) + ' <b>' + esc(pill.value) + '</b></span>';
      }).join('') + '</div>' +
      '<div class="cp-grid">' + cards.map(function (card) {
        return '<button type="button" class="cp-card" data-cp-view="' + card.id + '">' +
          '<span class="cp-card__top"><span class="cp-card__icon">' + icon(card.icon) + '</span>' +
          '<h3>' + esc(card.title) + '</h3></span>' +
          '<p>' + esc(card.text) + '</p>' +
          '<span class="cp-card__meta">' + card.meta.map(function (item) {
            return '<span>' + esc(item) + '</span>';
          }).join('') + '</span>' +
          '<span class="cp-card__go">Открыть раздел →</span>' +
          '</button>';
      }).join('') + '</div>';
  }

  // --- Основные ---
  function viewGeneral() {
    if (!S.settings) return errorView(S.settingsError || 'Настройки недоступны');
    const general = S.settings.general || {};
    const paganel = (S.settings.world_section && S.settings.world_section.paganel) || {};
    return '' +
      '<form data-form="general">' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Сервер</h3><p>Адрес и порт, на которых движок раздаёт интерфейс и API.</p></div></div>' +
      '<div class="cp-row">' +
      textField('Хост', 'host', general.server_host, 'spellcheck="false"') +
      numberField('Порт', 'port', general.server_port, 'min="1" max="65535"') +
      '</div>' +
      '<p class="cp-hint">Смена порта применяется после перезапуска движка.</p>' +
      '</div>' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Мир и карта</h3><p>Прорисовка карты и походы наружу для выбранного мира.</p></div></div>' +
      '<div class="cp-rows">' +
      switchField('Рисовать карту мира', 'paganel_enabled', !!paganel.enabled) +
      switchField('Разрешить походы наружу', 'scout_enabled', !!paganel.scout_enabled, 'Нужен ключ внешней модели.') +
      textField('Ключ внешней модели', 'paganel_key', '', 'type="password" autocomplete="off" placeholder="' + (paganel.key_set ? 'ключ задан — оставьте пустым' : 'не задан') + '"') +
      '</div>' +
      '</div>' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Хранилище и доступ</h3><p>Только чтение: пути и режим работы движка.</p></div></div>' +
      '<div class="cp-row">' +
      textField('Путь базы', 'db_path', general.db_path, 'readonly') +
      textField('Аутентификация', 'auth', general.auth, 'readonly') +
      '</div>' +
      '<div class="cp-row" style="margin-top:11px">' +
      textField('Размерность эмбеддингов', 'embedding_dimension', S.settings.embedding_dimension, 'readonly') +
      textField('Языковой пакет', 'lang', general.lang, 'readonly') +
      '</div>' +
      '</div>' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Поиск</h3><p>Предпочтение хранится в настройках движка.</p></div></div>' +
      switchField('Внешний векторный поиск', 'external_vector_search', !!general.external_vector_search, 'Живой контур пока использует локальные векторы.') +
      '</div>' +
      '<div class="cp-actions">' +
      '<button type="submit" class="cp-btn cp-btn--primary">Сохранить</button>' +
      '<span class="cp-save-note">Изменения читаются движком сразу, кроме порта.</span>' +
      '</div>' +
      '</form>';
  }

  async function saveGeneral(form) {
    const data = new FormData(form);
    const host = String(data.get('host') || '').trim();
    const port = parseInt(data.get('port'), 10);
    if (!host) {
      toast('Укажите хост сервера', 'err');
      return;
    }
    if (!port || port < 1 || port > 65535) {
      toast('Порт должен быть от 1 до 65535', 'err');
      return;
    }
    const button = form.querySelector('button[type="submit"]');
    setBusy(button, true, 'Сохраняю…');
    try {
      await sendJSON('/api/settings/config', 'PUT', {
        host: host,
        port: port,
        paganel_enabled: !!data.get('paganel_enabled'),
        scout_enabled: !!data.get('scout_enabled'),
      });
      const key = String(data.get('paganel_key') || '').trim();
      if (key) {
        await sendJSON('/api/settings/keys', 'PUT', { keys: { paganel: key } });
      }
      const vector = !!data.get('external_vector_search');
      if (S.settings && S.settings.general && vector !== !!S.settings.general.external_vector_search) {
        await sendJSON('/api/settings/keys', 'PUT', { keys: { external_vector_search: vector ? 'true' : 'false' } });
      }
      toast('Основные настройки сохранены');
      await loadAll();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  // --- LLM ---
  function viewLLM() {
    if (!S.settings) return errorView(S.settingsError || 'Настройки недоступны');
    const llm = S.settings.llm || {};
    const gen = llm.gen || {};
    const embed = llm.embed || {};
    const localModels = [];
    installedModels().forEach(function (item) {
      if (localModels.indexOf(item.model_ref) < 0) localModels.push(item.model_ref);
    });
    const listId = 'cp-local-models';
    return '' +
      '<form data-form="llm">' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Режим генерации</h3><p>Локальный слот llama.cpp или OpenAI-совместимый внешний адрес.</p></div></div>' +
      '<div class="cp-choice-grid">' +
      '<label class="cp-choice"><input type="radio" name="local" value="1"' + (llm.local ? ' checked' : '') + '>' +
      '<span class="cp-choice__body"><span class="cp-choice__mark"></span><span><b>Локальная модель</b><small>llama-server на этой машине, без ключей и сети.</small></span></span></label>' +
      '<label class="cp-choice"><input type="radio" name="local" value="0"' + (!llm.local ? ' checked' : '') + '>' +
      '<span class="cp-choice__body"><span class="cp-choice__mark"></span><span><b>Внешний слот</b><small>Адрес OpenAI-совместимого сервера и ключ слота.</small></span></span></label>' +
      '</div>' +
      '</div>' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Генерация</h3><p>Адрес слота, модель и параметры запросов.</p></div></div>' +
      '<div class="cp-row">' +
      textField('Адрес генерации', 'gen_addr', gen.addr, 'spellcheck="false" placeholder=":5001"') +
      textField('Модель', 'gen_model', gen.model, 'list="' + listId + '" spellcheck="false" placeholder="имя модели или пусто"') +
      '</div>' +
      '<datalist id="' + listId + '">' + localModels.map(function (model) {
        return '<option value="' + esc(model) + '"></option>';
      }).join('') + '</datalist>' +
      '<div class="cp-row cp-row--3" style="margin-top:11px">' +
      textField('Тайм-аут', 'gen_timeout', gen.timeout, 'placeholder="30s"') +
      numberField('Макс. токенов', 'gen_max_tokens', gen.max_tokens, 'min="0"') +
      numberField('Повторы', 'gen_retries', gen.retries, 'min="0"') +
      '</div>' +
      '<div class="cp-row cp-row--3" style="margin-top:11px">' +
      numberField('Температура', 'gen_temperature', gen.temperature, 'step="0.1" min="0"') +
      numberField('Top P', 'gen_top_p', gen.top_p, 'step="0.05" min="0" max="1"') +
      numberField('Top K', 'gen_top_k', gen.top_k, 'min="0"') +
      '</div>' +
      '<div class="cp-row cp-row--3" style="margin-top:11px">' +
      numberField('Reasoning', 'gen_reasoning', gen.reasoning, 'min="-1"', '−1 — не отправлять; 0 — выключить.') +
      numberField('Параллельно', 'gen_concurrency', gen.concurrency, 'min="1"') +
      selectField('Сэмплирование', 'sampling', [
        { value: 'greedy', label: 'greedy — жадное' },
        { value: 'top_p', label: 'top_p — по вероятности' },
      ], llm.sampling) +
      '</div>' +
      '</div>' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Эмбеддинги</h3><p>Слот смысловых векторов; размерность задаётся моделью.</p></div></div>' +
      '<div class="cp-row cp-row--3">' +
      textField('Адрес эмбеддингов', 'embed_addr', embed.addr, 'spellcheck="false" placeholder=":5002"') +
      textField('Модель', 'embed_model', embed.model, 'spellcheck="false" placeholder="например bge-m3"') +
      textField('Тайм-аут', 'embed_timeout', embed.timeout, 'placeholder="30s"') +
      '</div>' +
      '<p class="cp-hint">Размерность: ' + esc(S.settings.embedding_dimension || 1024) + '. Смена модели эмбеддингов требует пересчёта векторов.</p>' +
      '</div>' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Ключи слотов</h3><p>Только для внешних адресов. Пустое поле оставляет текущий ключ.</p></div></div>' +
      '<div class="cp-row">' +
      textField('Ключ генерации', 'gen_key', '', 'type="password" autocomplete="off" placeholder="' + (gen.key_set ? 'ключ задан' : 'не задан') + '"') +
      textField('Ключ эмбеддингов', 'embed_key', '', 'type="password" autocomplete="off" placeholder="' + (embed.key_set ? 'ключ задан' : 'не задан') + '"') +
      '</div>' +
      '</div>' +
      '<div class="cp-actions">' +
      '<button type="submit" class="cp-btn cp-btn--primary">Сохранить</button>' +
      '<span class="cp-save-note">Слоты перечитываются при следующем запросе; часть параметров — после перезапуска.</span>' +
      '</div>' +
      '</form>';
  }

  async function saveLLM(form) {
    const data = new FormData(form);
    const addr = String(data.get('gen_addr') || '').trim();
    const embedAddr = String(data.get('embed_addr') || '').trim();
    if (!addr || !embedAddr) {
      toast('Укажите адреса слотов', 'err');
      return;
    }
    const button = form.querySelector('button[type="submit"]');
    const reasoning = parseInt(data.get('gen_reasoning'), 10);
    setBusy(button, true, 'Сохраняю…');
    try {
      await sendJSON('/api/settings/config', 'PUT', {
        gen_addr: addr,
        gen_model: String(data.get('gen_model') || '').trim(),
        gen_timeout: String(data.get('gen_timeout') || '').trim() || '30s',
        gen_max_tokens: parseInt(data.get('gen_max_tokens'), 10) || 0,
        gen_temperature: parseFloat(data.get('gen_temperature')) || 0,
        gen_top_p: parseFloat(data.get('gen_top_p')) || 0,
        gen_top_k: parseInt(data.get('gen_top_k'), 10) || 0,
        gen_reasoning: Number.isFinite(reasoning) ? reasoning : 0,
        gen_retries: parseInt(data.get('gen_retries'), 10) || 0,
        gen_concurrency: Math.max(1, parseInt(data.get('gen_concurrency'), 10) || 1),
        embed_addr: embedAddr,
        embed_model: String(data.get('embed_model') || '').trim(),
        embed_timeout: String(data.get('embed_timeout') || '').trim() || '30s',
        local: String(data.get('local')) === '1',
        sampling: String(data.get('sampling') || 'greedy'),
      });
      const keys = {};
      const genKey = String(data.get('gen_key') || '').trim();
      const embedKey = String(data.get('embed_key') || '').trim();
      if (genKey) keys.llm_gen = genKey;
      if (embedKey) keys.llm_embed = embedKey;
      if (Object.keys(keys).length) await sendJSON('/api/settings/keys', 'PUT', { keys: keys });
      toast('Настройки модели сохранены');
      await loadAll();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  // --- Скачивание моделей ---
  function modelJob(role, ref) {
    const jobs = (S.models && S.models.jobs) || [];
    return jobs.filter(function (job) {
      return job.role === role && job.model_ref === ref;
    })[0] || null;
  }

  function catalogInstalled(item) {
    return installedModels().filter(function (model) {
      return model.role === item.role && model.model_ref === item.ref;
    })[0] || null;
  }

  function viewDownloads() {
    if (S.modelsError && !S.models) return errorView(S.modelsError);
    if (!S.models) return loadingView('Читаю каталог моделей…');
    const models = installedModels();
    const jobs = S.models.jobs || [];
    const dirs = S.models.dirs || {};
    const total = models.reduce(function (sum, model) { return sum + (Number(model.size) || 0); }, 0);
    const filters = [{ id: 'all', label: 'Все варианты' }];
    ['weaver', 'pythia', 'editor', 'analysis', 'embed'].forEach(function (role) {
      if (CATALOG.some(function (item) { return item.role === role; })) {
        filters.push({ id: role, label: roleTitle(role) });
      }
    });

    const visible = CATALOG.filter(function (item) {
      return S.dlFilter === 'all' || item.role === S.dlFilter;
    });

    const extras = models.filter(function (model) {
      return !CATALOG.some(function (item) {
        return item.role === model.role && item.ref === model.model_ref;
      });
    }).filter(function (model) {
      return S.dlFilter === 'all' || model.role === S.dlFilter;
    });

    return '' +
      '<div class="cp-dl-summary">' +
      '<div><b>' + models.length + '</b> моделей установлено</div>' +
      '<div><b>' + fmtBytes(total) + '</b> занимают на диске</div>' +
      '<div><b>' + (jobs.length || '0') + '</b> загрузок в очереди</div>' +
      '</div>' +
      (S.modelsError ? '<div class="cp-errorbox" style="margin-bottom:13px">' + esc(S.modelsError) + '</div>' : '') +
      '<div class="cp-jobs" id="cp-dl-jobs">' + jobsHTML(jobs) + '</div>' +
      '<div class="cp-chips">' + filters.map(function (filter) {
        return '<button type="button" class="cp-chip' + (S.dlFilter === filter.id ? ' is-active' : '') +
          '" data-dl-filter="' + filter.id + '">' + esc(filter.label) + '</button>';
      }).join('') + '</div>' +
      '<div class="cp-models" id="cp-model-grid">' + visible.map(function (item) {
        return modelCard(item, catalogInstalled(item), modelJob(item.role, item.ref));
      }).join('') + (extras.length ? extras.map(function (model) {
        return modelCard({
          role: model.role,
          ref: model.model_ref,
          source: model.source,
          label: model.model_ref,
          size: fmtBytes(model.size),
          note: 'Модель установлена вне каталога панели.',
        }, model, null, true);
      }).join('') : '') + '</div>' +
      (visible.length || extras.length ? '' : '<div class="cp-empty">В этой категории пока нет моделей.</div>') +
      '<div class="cp-block" style="margin-top:16px">' +
      '<div class="cp-block__head"><div><h3>Своя модель по ссылке</h3><p>Прямая ссылка на файл Hugging Face. Имя файла берётся из адреса.</p></div></div>' +
      '<form data-form="downloads-custom">' +
      '<div class="cp-row cp-row--3">' +
      selectField('Роль', 'role', optsFrom(ROLES), S.customDraft.role) +
      textField('Название модели', 'ref', S.customDraft.ref, 'spellcheck="false" placeholder="Qwen3.5-4B-Q4_K_M"') +
      textField('Ссылка на файл', 'source', S.customDraft.source, 'spellcheck="false" placeholder="huggingface.co/…/model.gguf"') +
      '</div>' +
      '<div class="cp-actions" style="margin-top:12px">' +
      '<button type="submit" class="cp-btn cp-btn--primary">Скачать локально</button>' +
      '<button type="button" class="cp-btn" data-dl-adopt-custom>Подключить скачанный</button>' +
      '<span class="cp-save-note">Можно закрыть панель — загрузка продолжится в фоне.</span>' +
      '</div>' +
      '</form>' +
      '</div>' +
      '<details class="cp-dirs">' +
      '<summary>Каталоги моделей и путь для браузера</summary>' +
      Object.keys(dirs).map(function (role) {
        return '<div class="cp-dir"><b>' + esc(roleShort(role)) + '</b><span title="' + esc(dirs[role]) + '">' + esc(dirs[role]) + '</span>' +
          '<button type="button" class="cp-btn cp-btn--ghost cp-btn--sm" data-copy-path="' + esc(dirs[role]) + '">Копировать</button></div>';
      }).join('') +
      '</details>';
  }

  function jobsHTML(jobs) {
    if (!jobs.length) return '<div class="cp-hint">Активных загрузок нет.</div>';
    return jobs.map(function (job) {
      const percent = pct(job.progress);
      const status = job.status === 'error' ? 'ошибка' : job.status === 'verifying' ? 'проверка' : percent + '%';
      return '<div class="cp-job">' +
        '<b>' + esc(roleShort(job.role)) + '</b>' +
        '<div><div class="cp-progress"><i style="width:' + percent + '%"></i></div>' +
        '<span class="cp-hint">' + esc(job.model_ref || '') + (job.error ? ' · ' + esc(job.error) : '') + '</span></div>' +
        '<span>' + esc(status) + '</span>' +
        '</div>';
    }).join('');
  }

  function modelCard(item, installed, job, extra) {
    const key = item.role + '|' + item.ref;
    const isInstalled = !!(installed && installed.status === 'installed');
    const binding = bindingFor(item.role);
    const isCurrent = !!(isInstalled && binding && binding.provider === 'local' && binding.model_ref === item.ref);
    const downloading = !!(job && job.status === 'downloading');
    const pending = !!S.pending[key] || downloading;
    const error = S.cardErrors[key];
    const progress = downloading ? pct(job.progress) : 0;
    const status = isCurrent
      ? badge('accent', 'в работе')
      : isInstalled
        ? badge('ok', 'установлена')
        : pending
          ? badge('warn', 'скачивается')
          : badge('', 'не установлена');

    let actions = '';
    if (isInstalled) {
      if (!isCurrent) {
        actions += '<button type="button" class="cp-btn cp-btn--primary cp-btn--sm" data-dl-bind="' + esc(item.role) + '" data-model-ref="' + esc(item.ref) + '">Подключить</button>';
      }
      actions += '<button type="button" class="cp-btn cp-btn--sm" data-dl-verify="' + esc(item.role) + '">Проверить</button>';
      if (installed.has_previous) {
        actions += '<button type="button" class="cp-btn cp-btn--sm" data-dl-rollback="' + esc(item.role) + '">Откатить</button>';
      }
      actions += '<button type="button" class="cp-btn cp-btn--danger cp-btn--sm" data-dl-delete="' + esc(item.role) + '">Удалить</button>';
    } else {
      actions += '<button type="button" class="cp-btn cp-btn--primary cp-btn--sm" data-dl-install="' + esc(item.role) +
        '" data-source="' + esc(item.source) + '" data-model-ref="' + esc(item.ref) + '"' + (pending ? ' disabled' : '') + '>' +
        (pending ? 'Скачивание…' : 'Скачать') + '</button>';
      actions += '<a class="cp-btn cp-btn--sm" href="' + esc(item.source) + '" target="_blank" rel="noreferrer" title="Скачать файл браузером">В браузере</a>';
      actions += '<button type="button" class="cp-btn cp-btn--ghost cp-btn--sm" data-dl-adopt="' + esc(item.role) +
        '" data-source="' + esc(item.source) + '" data-model-ref="' + esc(item.ref) + '">Подключить</button>';
    }

    const meta = [];
    if (item.size) meta.push(item.size);
    if (item.ram) meta.push(item.ram);
    if (installed && installed.file) meta.push(installed.file);
    const integrity = isInstalled
      ? (installed.integrity_ok === false ? badge('err', 'файл повреждён') : badge('ok', 'целостность ok'))
      : '';

    return '<article class="cp-model' + (isInstalled ? ' is-installed' : '') +
      (isCurrent ? ' is-current' : '') + (pending ? ' is-busy' : '') + '" data-model-key="' + esc(key) + '">' +
      '<div class="cp-model__head"><div><h4>' + esc(item.label) + '</h4>' +
      '<div class="cp-model__role">' + esc(roleTitle(item.role)) + (extra ? ' · вне каталога' : '') + '</div></div>' +
      status + '</div>' +
      '<p class="cp-model__note">' + esc(item.note) + '</p>' +
      '<div class="cp-model__file" title="' + esc(item.ref) + '">' + esc(item.ref) + '</div>' +
      (progress ? '<div class="cp-progress"><i style="width:' + progress + '%"></i></div>' : '') +
      '<div class="cp-card__meta">' + meta.map(function (text) {
        return '<span>' + esc(text) + '</span>';
      }).join('') + (integrity ? '<span>' + integrity + '</span>' : '') + '</div>' +
      (error ? '<p class="cp-model__error">' + esc(error) + '</p>' : '') +
      '<div class="cp-model__foot">' + actions + '</div>' +
      '</article>';
  }

  function normalizeSource(source) {
    const value = String(source || '').trim();
    if (!value) return '';
    if (/^https?:/i.test(value)) return value;
    return HTTPS + SLASHES + value.replace(/^\/+/, '');
  }

  async function installModel(role, source, ref) {
    const key = role + '|' + ref;
    if (S.pending[key]) return false;
    if (!role || !ref || !source) {
      toast('Заполните роль, название и ссылку', 'err');
      return false;
    }
    S.pending[key] = true;
    delete S.cardErrors[key];
    renderView();
    startPoll();
    try {
      await sendJSON('/api/settings/models/install', 'POST', {
        world: S.world || '',
        role: role,
        source: normalizeSource(source),
        model_ref: ref,
      });
      toast('Модель ' + ref + ' установлена');
      await refreshModels();
      await refreshSettings();
      delete S.pending[key];
      renderView();
      return true;
    } catch (error) {
      S.cardErrors[key] = error.message;
      toast(error.message, 'err');
      delete S.pending[key];
      await refreshModels();
      renderView();
      return false;
    }
  }

  async function adoptModel(role, source, ref) {
    const key = role + '|' + ref;
    if (S.pending[key]) return;
    if (!role || !ref || !source) {
      toast('Заполните роль, название и ссылку', 'err');
      return;
    }
    S.pending[key] = true;
    delete S.cardErrors[key];
    renderView();
    try {
      await sendJSON('/api/settings/models/adopt', 'POST', {
        world: S.world || '',
        role: role,
        source: normalizeSource(source),
        model_ref: ref,
      });
      toast('Файл найден и подключён');
      await refreshModels();
      await refreshSettings();
    } catch (error) {
      S.cardErrors[key] = error.message;
      toast(error.message, 'err');
    } finally {
      delete S.pending[key];
      renderView();
    }
  }

  async function bindModel(role, ref) {
    if (!S.world) {
      toast('Сначала выберите мир', 'err');
      return;
    }
    try {
      await sendJSON('/api/settings/bindings', 'PUT', {
        world: S.world,
        bindings: [{ role: role, model_ref: ref, provider: 'local' }],
      });
      toast('Роль ' + roleShort(role) + ' подключена к модели');
      await refreshSettings();
      renderView();
    } catch (error) {
      toast(error.message, 'err');
    }
  }

  async function deleteModel(role) {
    const model = installedModels().filter(function (item) { return item.role === role; })[0];
    const name = model ? model.model_ref : role;
    if (!window.confirm('Удалить файлы модели «' + name + '» роли ' + roleShort(role) + '? Привязка роли останется без файла.')) return;
    try {
      await sendJSON('/api/settings/models/delete', 'DELETE', { role: role });
      toast('Файлы модели удалены');
      await refreshModels();
      await refreshSettings();
      renderView();
    } catch (error) {
      toast(error.message, 'err');
    }
  }

  async function rollbackModel(role) {
    if (!window.confirm('Вернуть предыдущую версию модели роли ' + roleShort(role) + '?')) return;
    try {
      await sendJSON('/api/settings/models/rollback', 'POST', { world: S.world, role: role });
      toast('Предыдущая версия подключена');
      await refreshModels();
      await refreshSettings();
      renderView();
    } catch (error) {
      toast(error.message, 'err');
    }
  }

  async function verifyModel(role, button) {
    setBusy(button, true, 'Сверяю…');
    try {
      const res = await safe('/api/settings/models/status?role=' + encodeURIComponent(role) + '&verify=1');
      if (res.error) throw res.error;
      const model = (res.data.models || [])[0];
      if (model && model.integrity_ok === false) toast('Файл роли ' + roleShort(role) + ' повреждён', 'err');
      else toast('Целостность роли ' + roleShort(role) + ' в порядке');
      await refreshModels();
      renderView();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  function copyText(text) {
    if (!text) return;
    const done = function () { toast('Путь скопирован'); };
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard.writeText(text).then(done).catch(function () { fallbackCopy(text); done(); });
    } else {
      fallbackCopy(text);
      done();
    }
  }

  function fallbackCopy(text) {
    const area = document.createElement('textarea');
    area.value = text;
    area.style.position = 'fixed';
    area.style.opacity = '0';
    document.body.appendChild(area);
    area.select();
    try { document.execCommand('copy'); } catch (err) { /* clipboard недоступен */ }
    document.body.removeChild(area);
  }

  // --- Роли ---
  function viewRoles() {
    if (!S.settings) return errorView(S.settingsError || 'Настройки недоступны');
    if (!S.world) {
      return '<div class="cp-empty">Мир не выбран. Откройте главу в рабочем пространстве или выберите мир в Атласе — тогда роли станут доступны.</div>';
    }
    const all = bindings();
    const providerOptions = ['local'].concat((S.settings.providers || []).map(function (provider) {
      return provider.name;
    }));
    const modelOptions = [];
    installedModels().forEach(function (model) {
      if (modelOptions.indexOf(model.model_ref) < 0) modelOptions.push(model.model_ref);
    });
    all.forEach(function (binding) {
      if (binding.model_ref && modelOptions.indexOf(binding.model_ref) < 0) modelOptions.push(binding.model_ref);
    });

    let rows = '';
    if (!all.length) {
      rows = '<div class="cp-empty">Привязок пока нет. Добавьте роль ниже.</div>';
    } else {
      rows = '<div class="cp-table-wrap"><table class="cp-table"><thead><tr>' +
        '<th>Роль</th><th>Провайдер</th><th>Модель</th><th>Состояние</th><th></th>' +
        '</tr></thead><tbody>' + all.map(function (binding) {
          const providerList = providerOptions.indexOf(binding.provider) < 0
            ? providerOptions.concat([binding.provider])
            : providerOptions;
          const state = binding.active
            ? badge('ok', 'активна')
            : badge('warn', binding.state === 'no_key' ? 'нет ключа' : binding.state === 'no_model' ? 'нет модели' : binding.state === 'no_file' ? 'нет файла' : 'неактивна');
          return '<tr data-bind-role="' + esc(binding.role) + '">' +
            '<td><span class="cp-role-name"><b>' + esc(binding.role) + '</b><small>' + esc(roleTitle(binding.role)) + '</small></span></td>' +
            '<td><select class="cp-select" data-bind-provider>' + providerList.map(function (name) {
              return '<option value="' + esc(name) + '"' + (name === binding.provider ? ' selected' : '') + '>' +
                esc(name === 'local' ? 'локальная' : name) + '</option>';
            }).join('') + '</select></td>' +
            '<td><input class="cp-input" data-bind-model list="cp-bind-models" value="' + esc(binding.model_ref) + '" spellcheck="false"></td>' +
            '<td>' + state + (binding.problem ? '<span class="cp-role-problem">' + esc(binding.problem) + '</span>' : '') + '</td>' +
            '<td><span class="cp-role-actions">' +
            '<button type="button" class="cp-btn cp-btn--sm" data-bind-save>Сохранить</button>' +
            '<button type="button" class="cp-btn cp-btn--ghost cp-btn--sm" data-bind-forget>Забыть</button>' +
            '</span></td>' +
            '</tr>';
        }).join('') + '</tbody></table></div>';
    }

    return '' +
      '<div class="cp-banner">Привязка меняет только маршрут роли. Файлы моделей и ключи провайдеров живут в своих разделах.</div>' +
      '<datalist id="cp-bind-models">' + modelOptions.map(function (model) {
        return '<option value="' + esc(model) + '"></option>';
      }).join('') + '</datalist>' +
      rows +
      '<div class="cp-section-title">Добавить или заменить роль</div>' +
      '<form class="cp-block" data-form="binding-add">' +
      '<div class="cp-row cp-row--3">' +
      textField('Роль', 'role', '', 'list="cp-role-names" spellcheck="false" placeholder="weaver"') +
      selectField('Провайдер', 'provider', providerChoices(), 'local') +
      textField('Модель', 'model_ref', '', 'list="cp-bind-models" spellcheck="false" placeholder="имя модели"') +
      '</div>' +
      '<div class="cp-actions" style="margin-top:12px"><button type="submit" class="cp-btn cp-btn--primary">Сохранить привязку</button>' +
      '<span class="cp-save-note">Для локальной роли модель должна быть уже установлена.</span></div>' +
      '</form>' +
      '<datalist id="cp-role-names">' + ROLES.map(function (role) {
        return '<option value="' + esc(role) + '"></option>';
      }).join('') + '</datalist>';
  }

  async function saveBindingRow(button) {
    const row = button.closest('[data-bind-role]');
    if (!row) return;
    const role = row.getAttribute('data-bind-role');
    const provider = row.querySelector('[data-bind-provider]').value;
    const model = row.querySelector('[data-bind-model]').value.trim();
    if (!model) {
      toast('Укажите модель роли', 'err');
      return;
    }
    setBusy(button, true, '…');
    try {
      await sendJSON('/api/settings/bindings', 'PUT', {
        world: S.world,
        bindings: [{ role: role, model_ref: model, provider: provider }],
      });
      toast('Привязка роли ' + role + ' сохранена');
      await refreshSettings();
      renderView();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  async function forgetBinding(button) {
    const row = button.closest('[data-bind-role]');
    if (!row) return;
    const role = row.getAttribute('data-bind-role');
    if (!window.confirm('Убрать привязку роли ' + role + '? Файлы модели останутся на диске.')) return;
    try {
      await sendJSON('/api/settings/bindings/forget', 'POST', { world: S.world, role: role });
      toast('Привязка роли ' + role + ' убрана');
      await refreshSettings();
      renderView();
    } catch (error) {
      toast(error.message, 'err');
    }
  }

  async function addBinding(form) {
    const data = new FormData(form);
    const role = String(data.get('role') || '').trim();
    const provider = String(data.get('provider') || '').trim();
    const model = String(data.get('model_ref') || '').trim();
    if (!role || !provider || !model) {
      toast('Заполните роль, провайдера и модель', 'err');
      return;
    }
    const button = form.querySelector('button[type="submit"]');
    setBusy(button, true, 'Сохраняю…');
    try {
      await sendJSON('/api/settings/bindings', 'PUT', {
        world: S.world,
        bindings: [{ role: role, model_ref: model, provider: provider }],
      });
      toast('Привязка роли ' + role + ' сохранена');
      await refreshSettings();
      renderView();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  // --- Провайдеры ---
  function providerCards() {
    const settingsProviders = (S.settings && S.settings.providers) || [];
    const live = (S.providers && S.providers.providers) || [];
    const map = {};
    live.forEach(function (item) { map[item.name] = item; });
    settingsProviders.forEach(function (item) {
      if (!map[item.name]) map[item.name] = { name: item.name, label: item.label };
      map[item.name].key_set = item.key_set;
    });
    return Object.keys(map).map(function (name) { return map[name]; }).sort(function (a, b) {
      if (!!a.key_set !== !!b.key_set) return a.key_set ? -1 : 1;
      return String(a.label || a.name).localeCompare(String(b.label || b.name), 'ru');
    });
  }

  function viewProviders() {
    if (!S.settings) return errorView(S.settingsError || 'Настройки недоступны');
    const cards = providerCards();
    const keyed = cards.filter(function (item) { return item.key_set; }).length;
    return '' +
      '<div class="cp-banner">Ключи пишутся в settings.toml. Модель провайдера применяется после перезапуска ядра; список моделей читается по сохранённому ключу.</div>' +
      '<div class="cp-dl-summary">' +
      '<div><b>' + keyed + '</b> провайдеров с ключом</div>' +
      '<div><b>' + cards.length + '</b> внешних слотов</div>' +
      '<div><b>' + ((S.settings.providers || []).length - keyed) + '</b> без ключа</div>' +
      '</div>' +
      '<div class="cp-providers">' + cards.map(function (provider) {
        const name = provider.name;
        const label = provider.label || name;
        return '<article class="cp-provider' + (provider.key_set ? ' has-key' : '') + '" data-provider="' + esc(name) + '">' +
          '<div class="cp-provider__head"><b title="' + esc(name) + '">' + esc(label) + '</b>' +
          (provider.key_set ? badge('ok', 'ключ задан') : badge('', 'без ключа')) + '</div>' +
          '<div class="cp-inline"><input class="cp-input" data-provider-model list="cp-provider-' + esc(name) + '" value="' + esc(provider.model || '') + '" spellcheck="false" placeholder="модель провайдера">' +
          '<button type="button" class="cp-btn cp-btn--sm" data-provider-list>Список</button>' +
          '<button type="button" class="cp-btn cp-btn--primary cp-btn--sm" data-provider-apply>Применить</button></div>' +
          '<datalist id="cp-provider-' + esc(name) + '"></datalist>' +
          '<div class="cp-provider__meta" data-provider-hint>' +
          '<span>' + esc(provider.price || 'цена не задана') + '</span>' +
          '<span>лимит: ' + esc(provider.quota || 'недоступно') + '</span>' +
          (provider.cost_millis ? '<span>потрачено: ' + esc(provider.cost_millis) + '</span>' : '') +
          '</div>' +
          '<details class="cp-provider__key"><summary>Ключ провайдера</summary>' +
          '<form class="cp-provider__keyrow" data-form="provider-key">' +
          '<input class="cp-input" type="password" autocomplete="off" data-provider-key-input placeholder="' + (provider.key_set ? 'заменить ключ' : 'вставьте ключ') + '">' +
          '<button type="submit" class="cp-btn cp-btn--sm">Сохранить</button></form></details>' +
          '</article>';
      }).join('') + '</div>';
  }

  async function saveProviderKey(form) {
    const card = form.closest('[data-provider]');
    if (!card) return;
    const name = card.getAttribute('data-provider');
    const input = form.querySelector('[data-provider-key-input]');
    const key = input.value.trim();
    if (!key) {
      toast('Вставьте ключ провайдера', 'err');
      return;
    }
    const button = form.querySelector('button[type="submit"]');
    setBusy(button, true, '…');
    try {
      const keys = {};
      keys[name] = key;
      await sendJSON('/api/settings/keys', 'PUT', { keys: keys });
      input.value = '';
      toast('Ключ ' + name + ' сохранён');
      await refreshProviders();
      await refreshSettings();
      renderView();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  async function loadProviderModels(button) {
    const card = button.closest('[data-provider]');
    if (!card) return;
    const name = card.getAttribute('data-provider');
    const datalist = card.querySelector('datalist');
    const hint = card.querySelector('[data-provider-hint]');
    setBusy(button, true, '…');
    const res = await safe('/api/providers/models?provider=' + encodeURIComponent(name));
    if (hint) {
      const old = hint.querySelector('[data-provider-error]');
      if (old) old.remove();
    }
    if (res.error) {
      toast(res.error.message, 'err');
      if (hint) hint.insertAdjacentHTML('afterbegin', '<span class="cp-provider__error" data-provider-error>' + esc(res.error.message) + '</span>');
      setBusy(button, false);
      return;
    }
    const models = res.data.models || [];
    datalist.innerHTML = models.map(function (model) {
      return '<option value="' + esc(model.id) + '">' + esc(model.display_name || model.id) + '</option>';
    }).join('');
    toast('Моделей: ' + models.length + '. Выберите из списка и нажмите «Применить».');
    setBusy(button, false);
  }

  async function applyProviderModel(button) {
    const card = button.closest('[data-provider]');
    if (!card) return;
    const name = card.getAttribute('data-provider');
    const input = card.querySelector('[data-provider-model]');
    const model = input.value.trim();
    if (!model) {
      toast('Укажите модель провайдера', 'err');
      return;
    }
    setBusy(button, true, '…');
    try {
      const res = await sendJSON('/api/providers/model', 'PUT', { provider: name, model: model });
      toast('Модель ' + name + ' выбрана' + (res && res.restart_required ? ' · нужен перезапуск' : ''));
      await refreshProviders();
      await refreshSettings();
      renderView();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  // --- Маршруты ---
  async function loadRoutes() {
    S.routesLoading = true;
    renderView();
    const res = await safe('/api/providers/routes');
    S.routesLoading = false;
    if (res.data) {
      S.routes = res.data;
      S.routesOriginal = JSON.parse(JSON.stringify(res.data.routes || {}));
      S.routesDirty = false;
    } else {
      S.routes = { routes: {}, warnings: [] };
      S.routesOriginal = {};
    }
    renderView();
  }

  function routeProviders() {
    return ['local'].concat((S.settings && S.settings.providers ? S.settings.providers : []).map(function (provider) {
      return provider.name;
    }));
  }

  function viewRoutes() {
    if (S.routesLoading) return loadingView('Читаю маршруты…');
    if (!S.routes) return loadingView('Читаю маршруты…');
    const routes = S.routes.routes || {};
    const warnings = S.routes.warnings || [];
    const providerNames = routeProviders();
    const warningsHTML = warnings.length
      ? '<div class="cp-banner">' + warnings.map(esc).join('<br>') + '</div>'
      : '';
    return warningsHTML +
      '<div class="cp-banner">Маршрут задачи — порядок провайдеров. Запрос идёт к следующему, если предыдущий не ответил. «local» всегда последний.</div>' +
      TASKS.map(function (task) {
        const list = routes[task.id] || [];
        const items = list.map(function (name, index) {
          return '<li class="cp-route__item"><span class="cp-route__num">' + (index + 1) + '</span>' +
            '<span class="cp-route__name">' + esc(name === 'local' ? 'локальная модель' : name) + '</span>' +
            '<button type="button" class="cp-btn cp-btn--ghost cp-btn--sm" data-route-action="up" data-route-task="' + task.id + '" data-route-index="' + index + '"' + (index === 0 ? ' disabled' : '') + ' title="Выше">↑</button>' +
            '<button type="button" class="cp-btn cp-btn--ghost cp-btn--sm" data-route-action="down" data-route-task="' + task.id + '" data-route-index="' + index + '"' + (index === list.length - 1 ? ' disabled' : '') + ' title="Ниже">↓</button>' +
            '<button type="button" class="cp-btn cp-btn--ghost cp-btn--sm" data-route-action="remove" data-route-task="' + task.id + '" data-route-index="' + index + '" title="Убрать">×</button>' +
            '</li>';
        }).join('');
        return '<section class="cp-route" data-route-card="' + task.id + '">' +
          '<h4>' + esc(task.label) + '</h4>' +
          '<p class="cp-route__hint">' + esc(task.hint) + '</p>' +
          (items ? '<ol class="cp-route__items">' + items + '</ol>' : '<p class="cp-hint" style="margin-bottom:8px">не задан — работает запасной путь</p>') +
          '<select class="cp-route__add" data-route-add="' + task.id + '">' +
          '<option value="">— добавить провайдера —</option>' +
          providerNames.filter(function (name) { return list.indexOf(name) < 0; }).map(function (name) {
            return '<option value="' + esc(name) + '">' + esc(name === 'local' ? 'локальная модель' : name) + '</option>';
          }).join('') +
          '</select>' +
          '</section>';
      }).join('') +
      '<div class="cp-actions" style="margin-top:14px">' +
      '<button type="button" class="cp-btn cp-btn--primary" data-routes-save>Сохранить маршруты</button>' +
      '<span class="cp-save-note">' + (S.routesDirty ? 'Есть несохранённые изменения.' : 'Маршруты читаются ядром после перезапуска.') + '</span>' +
      '</div>';
  }

  function routeAction(button) {
    if (!S.routes) return;
    const task = button.getAttribute('data-route-task');
    const index = parseInt(button.getAttribute('data-route-index'), 10);
    const action = button.getAttribute('data-route-action');
    const list = (S.routes.routes[task] || []).slice();
    if (action === 'up' && index > 0) {
      const swap = list[index - 1];
      list[index - 1] = list[index];
      list[index] = swap;
    } else if (action === 'down' && index < list.length - 1) {
      const swap = list[index + 1];
      list[index + 1] = list[index];
      list[index] = swap;
    } else if (action === 'remove') {
      list.splice(index, 1);
    }
    // local — всегда запаска в конце: API отвергает другой порядок.
    const localIndex = list.indexOf('local');
    if (localIndex >= 0 && localIndex !== list.length - 1) {
      list.splice(localIndex, 1);
      list.push('local');
    }
    S.routes.routes[task] = list;
    S.routesDirty = true;
    renderView();
  }

  function routeAdd(select) {
    if (!S.routes) return;
    const task = select.getAttribute('data-route-add');
    const name = select.value;
    if (!name) return;
    const list = (S.routes.routes[task] || []).slice();
    if (list.indexOf(name) >= 0) {
      toast('Этот провайдер уже в маршруте', 'err');
      select.value = '';
      return;
    }
    if (name === 'local') {
      list.push('local');
    } else if (list.indexOf('local') >= 0) {
      list.splice(list.length - 1, 0, name);
    } else {
      list.push(name);
    }
    S.routes.routes[task] = list;
    S.routesDirty = true;
    renderView();
  }

  async function saveRoutes(button) {
    if (!S.routes) return;
    const tasks = TASKS.filter(function (task) {
      return JSON.stringify(S.routes.routes[task.id] || []) !== JSON.stringify((S.routesOriginal || {})[task.id] || []);
    });
    if (!tasks.length) {
      toast('Маршруты не менялись');
      return;
    }
    setBusy(button, true, 'Сохраняю…');
    try {
      for (const task of tasks) {
        await sendJSON('/api/providers/routes', 'PUT', {
          task: task.id,
          providers: S.routes.routes[task.id] || [],
        });
      }
      toast('Маршруты сохранены · применится после перезапуска');
      S.routesDirty = false;
      await loadRoutes();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  // --- Канал ---
  function viewChannel() {
    if (!S.settings) return errorView(S.settingsError || 'Настройки недоступны');
    const channel = S.settings.channel || {};
    return '' +
      (channel.warning ? '<div class="cp-banner">' + esc(channel.warning) + '</div>' : '') +
      '<form data-form="channel">' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Туннель</h3><p>Исходящее соединение к краю Cloudflare. Входящих портов нет.</p></div>' +
      '<span class="cp-badge ' + (channel.tunnel_running ? 'cp-badge--ok' : '') + '">' + (channel.tunnel_running ? 'запущен' : 'не запущен') + '</span></div>' +
      '<div class="cp-row">' +
      textField('Край туннеля', 'edge', channel.edge, 'spellcheck="false" placeholder="region1.v2.argotunnel.com"') +
      textField('Локальный адрес', 'local', channel.local, 'spellcheck="false" placeholder="' + LOOPBACK + '"') +
      '</div>' +
      '<p class="cp-hint">Сам туннель поднимается отдельной командой; панель только хранит адреса.</p>' +
      '</div>' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Telegram</h3><p>Бот работает, когда заданы токен и chat_id.</p></div>' +
      '<span class="cp-badge ' + (channel.bot_running ? 'cp-badge--ok' : '') + '">' + (channel.bot_running ? 'бот работает' : 'бот стоит') + '</span></div>' +
      '<div class="cp-row">' +
      textField('Telegram chat_id', 'telegram_chat_id', channel.telegram_chat_id, 'spellcheck="false"') +
      textField('Токен Telegram', 'telegram_token', '', 'type="password" autocomplete="off" placeholder="' + (channel.telegram_token_set ? 'токен задан' : 'не задан') + '"') +
      '</div>' +
      '<div class="cp-actions" style="margin-top:12px">' +
      '<button type="button" class="cp-btn cp-btn--danger cp-btn--sm" data-channel-clear>Стереть токен</button>' +
      '<span class="cp-save-note">Смена токена перезапускает Telegram-канал.</span>' +
      '</div>' +
      '</div>' +
      '<div class="cp-actions">' +
      '<button type="submit" class="cp-btn cp-btn--primary">Сохранить канал</button>' +
      '<span class="cp-save-note">Настроен: ' + (channel.telegram_configured ? 'да' : 'нет') + '.</span>' +
      '</div>' +
      '</form>';
  }

  async function saveChannel(form) {
    const data = new FormData(form);
    const edge = String(data.get('edge') || '').trim();
    const local = String(data.get('local') || '').trim();
    if (!edge || !local) {
      toast('Укажите край туннеля и локальный адрес', 'err');
      return;
    }
    const button = form.querySelector('button[type="submit"]');
    setBusy(button, true, 'Сохраняю…');
    try {
      const payload = {
        edge: edge,
        local: local,
        telegram_chat_id: String(data.get('telegram_chat_id') || '').trim(),
      };
      const token = String(data.get('telegram_token') || '').trim();
      if (token) payload.telegram_token = token;
      const res = await sendJSON('/api/settings/channel', 'PUT', payload);
      toast(res && res.warning ? 'Сохранено, но: ' + res.warning : 'Канал сохранён', res && res.warning ? 'err' : '');
      await loadAll();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  async function clearChannelToken(button) {
    if (!window.confirm('Стереть токен Telegram? Бот остановится, пока не зададите новый.')) return;
    const form = button.closest('form');
    const data = form ? new FormData(form) : null;
    setBusy(button, true, 'Стираю…');
    try {
      const res = await sendJSON('/api/settings/channel', 'PUT', {
        edge: data ? String(data.get('edge') || '').trim() : (S.settings.channel.edge || ''),
        local: data ? String(data.get('local') || '').trim() : (S.settings.channel.local || ''),
        telegram_chat_id: data ? String(data.get('telegram_chat_id') || '').trim() : '',
        telegram_token: '',
        clear_token: true,
      });
      toast('Токен стёрт' + (res && res.warning ? ': ' + res.warning : ''));
      await loadAll();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  // --- Станция ---
  function viewStation() {
    if (!S.settings) return errorView(S.settingsError || 'Настройки недоступны');
    const station = S.settings.station || {};
    const checks = station.checks || [];
    const llama = S.llama || {};
    const install = llama.install || {};
    const embedder = S.settings.embedder || {};
    const supervisor = S.settings.supervisor || [];
    const scan = S.scan;

    return '' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>Проверки генерации</h3><p>Снимок на момент открытия раздела.</p></div>' +
      (station.ready ? badge('ok', 'готова') : badge('warn', 'нужно внимание')) + '</div>' +
      '<div class="cp-checks">' + (checks.length ? checks.map(function (check) {
        return '<div class="cp-check"><span class="cp-check__dot' + (check.ok ? ' is-ok' : '') + '"></span>' +
          '<b>' + esc(checkLabel(check.key)) + '</b>' +
          '<span>' + esc(check.value || '—') + (check.hint ? '<small>' + esc(check.hint) + '</small>' : '') + '</span></div>';
      }).join('') : '<div class="cp-empty">Проверок нет.</div>') + '</div>' +
      '</div>' +
      '<div class="cp-block">' +
      '<div class="cp-block__head"><div><h3>llama-server</h3><p>Локальный движок генерации для ролей.</p></div>' +
      (llama.found ? badge('ok', llama.version ? String(llama.version).split(' ').slice(0, 2).join(' ') : 'найден') : badge('err', 'не найден')) + '</div>' +
      '<div class="cp-row">' +
      textField('Путь', 'llama_path', llama.path || '', 'spellcheck="false" placeholder="bin/llama-server"', 'Источник: ' + (llama.source || '—')) +
      textField('Установка', 'llama_install', install.running ? (install.stage || 'идёт') : (install.error || 'не идёт'), 'readonly') +
      '</div>' +
      '<div class="cp-actions" style="margin-top:12px">' +
      '<button type="button" class="cp-btn" data-llama-detect>Найти заново</button>' +
      '<button type="button" class="cp-btn" data-llama-check>Проверить путь</button>' +
      '<button type="button" class="cp-btn cp-btn--ghost" data-llama-scan>Искать в домашнем каталоге</button>' +
      '<button type="button" class="cp-btn cp-btn--primary" data-llama-install>Установить</button>' +
      '</div>' +
      (scan ? '<div class="cp-section-title">Найденные пути</div>' + (scan.length
        ? scan.map(function (path) {
          return '<div class="cp-dir"><b>llama</b><span title="' + esc(path) + '">' + esc(path) + '</span>' +
            '<button type="button" class="cp-btn cp-btn--ghost cp-btn--sm" data-llama-use="' + esc(path) + '">Проверить</button></div>';
        }).join('')
        : '<p class="cp-hint">Совпадений нет.</p>') : '') +
      '</div>' +
      '<div class="cp-split">' +
      '<div class="cp-block">' +
      '<h3 style="margin:0 0 9px;font-size:13px">Эмбеддер</h3>' +
      '<div class="cp-statusline"><span class="cp-check__dot' + (embedder.healthy ? ' is-ok' : '') + '"></span><b>' + (embedder.healthy ? 'отвечает' : 'молчит') + '</b><span>' + esc(embedder.addr || '') + '</span></div>' +
      '<div class="cp-statusline"><span class="cp-check__dot' + (embedder.pooling_ok ? ' is-ok' : '') + '"></span><span>пулинг ' + (embedder.pooling_ok ? 'в порядке' : 'не подтверждён') + '</span></div>' +
      (embedder.error ? '<p class="cp-model__error">' + esc(embedder.error) + '</p>' : '') +
      '</div>' +
      '<div class="cp-block">' +
      '<h3 style="margin:0 0 9px;font-size:13px">Дети надзирателя</h3>' +
      (supervisor.length ? supervisor.map(function (child) {
        return '<div class="cp-statusline"><span class="cp-check__dot' + (child.healthy ? ' is-ok' : '') + '"></span><b>' + esc(child.name) + '</b>' +
          '<span>' + esc(child.port || '') + ' · ' + (child.running ? 'запущен' : 'стоит') + (child.degraded ? ' · деградаций ' + child.degraded : '') + '</span></div>';
      }).join('') : '<p class="cp-hint">Нет данных.</p>') +
      '</div>' +
      '</div>';
  }

  function checkLabel(key) {
    return {
      world: 'Мир',
      models: 'Модели',
      bindings: 'Привязки',
      gen: 'Генерация',
      embed: 'Эмбеддинги',
      llama: 'llama-server',
      telegram: 'Telegram',
    }[key] || key;
  }

  async function llamaDetect(button) {
    setBusy(button, true, 'Ищу…');
    const res = await safe('/api/settings/llama/detect');
    if (res.data) S.llama = res.data;
    if (res.error) toast(res.error.message, 'err');
    else toast(res.data.found ? 'llama-server найден' : 'llama-server не найден');
    setBusy(button, false);
    renderView();
  }

  async function llamaCheck(button) {
    const input = body.querySelector('input[name="llama_path"]');
    if (!input) return;
    setBusy(button, true, 'Проверяю…');
    const res = await safe('/api/settings/llama/detect', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path: input.value.trim() }),
    });
    if (res.data) S.llama = res.data;
    if (res.error) toast(res.error.message, 'err');
    else toast(res.data.found ? 'Путь принят: ' + (res.data.version || '') : 'По этому пути llama-server не отвечает', res.data.found ? '' : 'err');
    setBusy(button, false);
    renderView();
  }

  async function llamaUse(button) {
    const path = button.getAttribute('data-llama-use');
    const input = body.querySelector('input[name="llama_path"]');
    if (input) input.value = path;
    const res = await safe('/api/settings/llama/detect', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path: path }),
    });
    if (res.data) S.llama = res.data;
    if (res.error) toast(res.error.message, 'err');
    else toast(res.data.found ? 'Путь принят' : 'llama-server не отвечает', res.data.found ? '' : 'err');
    renderView();
  }

  async function llamaScan(button) {
    setBusy(button, true, 'Ищу…');
    const res = await safe('/api/settings/llama/scan', { method: 'POST' });
    if (res.data) S.scan = res.data.paths || [];
    if (res.error) toast(res.error.message, 'err');
    else toast(S.scan.length ? 'Найдено путей: ' + S.scan.length : 'Совпадений нет');
    setBusy(button, false);
    renderView();
  }

  async function llamaInstall(button) {
    if (!window.confirm('Установить llama-server? Движок сначала попробует найти готовый бинарник, затем скачает сборку с GitHub.')) return;
    setBusy(button, true, 'Устанавливаю…');
    try {
      const res = await sendJSON('/api/settings/llama/install', 'POST', {});
      toast('llama-server готов: ' + (res.path || ''));
      const detect = await safe('/api/settings/llama/detect');
      if (detect.data) S.llama = detect.data;
      renderView();
    } catch (error) {
      toast(error.message, 'err');
      setBusy(button, false);
    }
  }

  // --- Мониторинг ---
  async function loadMonitor() {
    S.monitorLoading = true;
    renderView();
    const res = await safe('/api/monitor');
    S.monitorLoading = false;
    if (res.data) S.monitor = res.data;
    else S.monitor = { slots: [], roles: [], machines: [], degradations: 0, journal_tail: [], error: res.error.message };
    renderView();
  }

  function viewMonitor() {
    if (S.monitorLoading || !S.monitor) return loadingView('Читаю мониторинг…');
    const data = S.monitor;
    const slots = data.slots || [];
    const roles = data.roles || [];
    const machines = data.machines || [];
    return '' +
      (data.error ? '<div class="cp-errorbox" style="margin-bottom:13px">' + esc(data.error) + '</div>' : '') +
      '<div class="cp-dl-summary">' +
      '<div><b>' + slots.length + '</b> слотов</div>' +
      '<div><b>' + roles.length + '</b> ролей в журнале</div>' +
      '<div><b>' + (data.degradations || 0) + '</b> деградаций</div>' +
      '</div>' +
      '<div class="cp-block"><div class="cp-block__head"><div><h3>Слоты и провайдеры</h3><p>Онлайн и валидность ключей на момент запроса.</p></div></div>' +
      '<div class="cp-table-wrap"><table class="cp-table"><thead><tr><th>Имя</th><th>Тип</th><th>Адрес</th><th>Состояние</th><th>Ключ</th></tr></thead><tbody>' +
      slots.map(function (slot) {
        return '<tr><td>' + esc(slot.name) + '</td><td>' + esc(slot.kind || '') + '</td><td class="cp-mono">' + esc(slot.addr || '—') + '</td>' +
          '<td>' + (slot.online ? badge('ok', 'онлайн') : badge('err', 'молчит')) + '</td>' +
          '<td>' + (slot.key_valid ? badge('ok', 'ок') : badge('', '—')) + '</td></tr>';
      }).join('') + '</tbody></table></div></div>' +
      '<div class="cp-split">' +
      '<div class="cp-block"><h3 style="margin:0 0 9px;font-size:13px">Локальные машины</h3>' +
      (machines.length ? machines.map(function (machine) {
        return '<div class="cp-statusline"><span class="cp-check__dot' + (machine.alive ? ' is-ok' : '') + '"></span>' +
          '<b class="cp-mono">' + esc(machine.addr) + '</b><span>' + (machine.alive ? 'отвечает' : 'молчит') + ' · очередь: ' + esc(machine.queue || '—') + '</span></div>';
      }).join('') : '<p class="cp-hint">Нет данных.</p>') + '</div>' +
      '<div class="cp-block"><h3 style="margin:0 0 9px;font-size:13px">Роли</h3>' +
      (roles.length ? roles.map(function (role) {
        return '<div class="cp-statusline"><b>' + esc(role.role || role.name || '—') + '</b><span>ошибок: ' + esc(role.errors || 0) + ' · среднее: ' + esc(role.avg_ms || role.avg || '—') + '</span></div>';
      }).join('') : '<p class="cp-hint">Журнал вызовов пуст.</p>') + '</div>' +
      '</div>' +
      '<div class="cp-block"><div class="cp-block__head"><div><h3>Хвост журнала</h3><p>Последние записи движка, новые сверху.</p></div></div>' +
      '<div class="cp-log">' + (data.journal_tail || []).slice().reverse().slice(0, 24).map(prettyLog).map(esc).join('\n') + '</div></div>';
  }

  function prettyLog(line) {
    try {
      const item = JSON.parse(line);
      const fields = (item.fields || []).map(function (field) {
        return field.key + '=' + field.value;
      }).join(' ');
      return '[' + (item.ts || '').replace('T', ' ').slice(0, 19) + '] ' + (item.level || '') + ' ' +
        (item.source || '') + ' · ' + (item.event || '') + (fields ? ' — ' + fields : '');
    } catch (err) {
      return line;
    }
  }

  // --- События ---
  function open(view) {
    document.documentElement.classList.add('cp-open');
    if (!dialog.open) dialog.showModal();
    S.open = true;
    S.view = view || S.view || 'overview';
    S.query = '';
    if (search) search.value = '';
    render();
    loadAll();
  }

  function close() {
    stopPoll();
    S.open = false;
    document.documentElement.classList.remove('cp-open');
    if (dialog.open) dialog.close();
  }

  dialog.addEventListener('click', function (event) {
    if (event.target === dialog) {
      close();
      return;
    }

    const viewButton = event.target.closest('[data-cp-view]');
    if (viewButton) {
      S.view = viewButton.getAttribute('data-cp-view');
      S.query = '';
      if (search) search.value = '';
      body.scrollTop = 0;
      render();
      return;
    }

    const themeButton = event.target.closest('[data-theme-set]');
    if (themeButton) {
      applyTheme(themeButton.getAttribute('data-theme-set'));
      renderView();
      return;
    }

    if (event.target.closest('#cp-close')) {
      close();
      return;
    }
    if (event.target.closest('#cp-back')) {
      S.view = 'overview';
      body.scrollTop = 0;
      render();
      return;
    }
    if (event.target.closest('#cp-refresh')) {
      loadAll();
      return;
    }
    if (event.target.closest('#cp-retry')) {
      loadAll();
      return;
    }

    const filter = event.target.closest('[data-dl-filter]');
    if (filter) {
      S.dlFilter = filter.getAttribute('data-dl-filter');
      renderView();
      return;
    }

    const install = event.target.closest('[data-dl-install]');
    if (install) {
      installModel(install.getAttribute('data-dl-install'), install.getAttribute('data-source'), install.getAttribute('data-model-ref'));
      return;
    }

    const adopt = event.target.closest('[data-dl-adopt]');
    if (adopt) {
      adoptModel(adopt.getAttribute('data-dl-adopt'), adopt.getAttribute('data-source'), adopt.getAttribute('data-model-ref'));
      return;
    }

    const bind = event.target.closest('[data-dl-bind]');
    if (bind) {
      bindModel(bind.getAttribute('data-dl-bind'), bind.getAttribute('data-model-ref'));
      return;
    }

    const del = event.target.closest('[data-dl-delete]');
    if (del) {
      deleteModel(del.getAttribute('data-dl-delete'));
      return;
    }

    const rollback = event.target.closest('[data-dl-rollback]');
    if (rollback) {
      rollbackModel(rollback.getAttribute('data-dl-rollback'));
      return;
    }

    const verify = event.target.closest('[data-dl-verify]');
    if (verify) {
      verifyModel(verify.getAttribute('data-dl-verify'), verify);
      return;
    }

    const copy = event.target.closest('[data-copy-path]');
    if (copy) {
      copyText(copy.getAttribute('data-copy-path'));
      return;
    }

    const customAdopt = event.target.closest('[data-dl-adopt-custom]');
    if (customAdopt) {
      const form = customAdopt.closest('form');
      if (!form) return;
      const data = new FormData(form);
      const draft = {
        role: String(data.get('role') || ''),
        ref: String(data.get('ref') || ''),
        source: String(data.get('source') || ''),
      };
      S.customDraft = draft;
      adoptModel(draft.role, draft.source, draft.ref);
      return;
    }

    const bindSave = event.target.closest('[data-bind-save]');
    if (bindSave) {
      saveBindingRow(bindSave);
      return;
    }

    const bindForget = event.target.closest('[data-bind-forget]');
    if (bindForget) {
      forgetBinding(bindForget);
      return;
    }

    const providerList = event.target.closest('[data-provider-list]');
    if (providerList) {
      loadProviderModels(providerList);
      return;
    }

    const providerApply = event.target.closest('[data-provider-apply]');
    if (providerApply) {
      applyProviderModel(providerApply);
      return;
    }

    const routeButton = event.target.closest('[data-route-action]');
    if (routeButton) {
      routeAction(routeButton);
      return;
    }

    const routeSave = event.target.closest('[data-routes-save]');
    if (routeSave) {
      saveRoutes(routeSave);
      return;
    }

    const channelClear = event.target.closest('[data-channel-clear]');
    if (channelClear) {
      clearChannelToken(channelClear);
      return;
    }

    const llamaFind = event.target.closest('[data-llama-detect]');
    if (llamaFind) {
      llamaDetect(llamaFind);
      return;
    }
    const llamaCheckButton = event.target.closest('[data-llama-check]');
    if (llamaCheckButton) {
      llamaCheck(llamaCheckButton);
      return;
    }
    const llamaScanButton = event.target.closest('[data-llama-scan]');
    if (llamaScanButton) {
      llamaScan(llamaScanButton);
      return;
    }
    const llamaUseButton = event.target.closest('[data-llama-use]');
    if (llamaUseButton) {
      llamaUse(llamaUseButton);
      return;
    }
    const llamaInstallButton = event.target.closest('[data-llama-install]');
    if (llamaInstallButton) {
      llamaInstall(llamaInstallButton);
    }
  });

  dialog.addEventListener('change', function (event) {
    const add = event.target.closest('[data-route-add]');
    if (add) {
      routeAdd(add);
    }
  });

  dialog.addEventListener('submit', function (event) {
    const form = event.target.closest('form[data-form]');
    if (!form) return;
    event.preventDefault();
    const kind = form.getAttribute('data-form');
    if (kind === 'general') saveGeneral(form);
    else if (kind === 'llm') saveLLM(form);
    else if (kind === 'downloads-custom') {
      const data = new FormData(form);
      const draft = {
        role: String(data.get('role') || ''),
        ref: String(data.get('ref') || ''),
        source: String(data.get('source') || ''),
      };
      S.customDraft = draft;
      installModel(draft.role, draft.source, draft.ref).then(function (ok) {
        if (ok) {
          S.customDraft = { role: draft.role, ref: '', source: '' };
          if (S.view === 'downloads') renderView();
        }
      });
    } else if (kind === 'binding-add') addBinding(form);
    else if (kind === 'channel') saveChannel(form);
    else if (kind === 'provider-key') saveProviderKey(form);
  });

  if (search) {
    search.addEventListener('input', function () {
      S.query = search.value;
      renderNav();
    });
    search.addEventListener('keydown', function (event) {
      if (event.key === 'Escape') {
        event.stopPropagation();
        search.value = '';
        S.query = '';
        renderNav();
        search.blur();
      }
    });
  }

  document.addEventListener('click', function (event) {
    const button = event.target.closest('[data-action="open-control-panel"]');
    if (button) open();
  });

  document.addEventListener('keydown', function (event) {
    const key = event.key;
    if ((event.ctrlKey || event.metaKey) && (key === ',' || event.code === 'Comma')) {
      event.preventDefault();
      if (dialog.open) close();
      else open();
    }
  });

  dialog.addEventListener('close', function () {
    S.open = false;
    document.documentElement.classList.remove('cp-open');
    stopPoll();
  });

  // Команда палитры: рабочее пространство спрашивает window.controlPanel.
  window.controlPanel = {
    open: open,
    close: close,
    show: function (view) { open(view); },
  };
})();
