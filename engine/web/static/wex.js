// wex — микро-библиотека точечных обновлений разметки (T-32-01).
//
// Атрибуты:
//   data-wex-get="URL"     — GET по клику; ответ вставляется в data-wex-target
//                            (селектор) либо в свой data-wex-slot региона.
//   data-wex-post="URL"    — POST по клику (select/input — по change); тело
//                            собирается из data-wex-include: значение поля формы
//                            или текст элемента под именем data-wex-field
//                            (по умолчанию text); без include в тело идёт
//                            значение самого элемента (по умолчанию поле value);
//                            к телу примешивается JSON из data-wex-extra.
//   data-wex-slot="имя"    — именованный слот: цель по умолчанию внутри региона.
//   data-wex-region        — граница региона для поиска слота.
//
// Ответ разбирается по Content-Type: HTML вставляется как разметка, JSON
// отдаётся рендереру wex.json(URL-префикс, fn), без рендерера печатается текстом.
// После вставки вложенные data-wex-* связываются заново.

(function () {
  'use strict';

  const renderers = [];

  // json регистрирует рендерер JSON-ответа для URL с данным префиксом.
  function json(prefix, fn) {
    renderers.push({ prefix: prefix, fn: fn });
  }

  // rendererFor ищет самый длинный подходящий префикс.
  function rendererFor(url) {
    let found = null;
    renderers.forEach(function (r) {
      if (url.indexOf(r.prefix) === 0 && (!found || r.prefix.length > found.prefix.length)) {
        found = r;
      }
    });
    return found;
  }

  // targetFor — куда вставлять ответ: data-wex-target, иначе слот региона.
  function targetFor(el) {
    const selector = el.dataset.wexTarget;
    if (selector) {
      const found = document.querySelector(selector);
      if (found) return found;
    }
    const region = el.closest('[data-wex-region]') || document;
    const near = el.closest('[data-wex-slot]');
    const name = el.dataset.wexSlot || (near ? near.dataset.wexSlot : '');
    if (!name) return null;
    return region.querySelector('[data-wex-slot="' + name + '"]');
  }

  // inserted — общая вставка ответа: HTML как разметку, JSON через рендерер.
  function inserted(target, url, response) {
    const type = (response.headers.get('content-type') || '').toLowerCase();
    return response.text().then(function (body) {
      if (type.indexOf('json') < 0) {
        target.innerHTML = body;
        bind(target);
        return body;
      }
      let data;
      try {
        data = JSON.parse(body);
      } catch (err) {
        target.textContent = body;
        return body;
      }
      const renderer = rendererFor(url);
      if (renderer) {
        renderer.fn(data, target, url);
      } else {
        target.textContent = body;
      }
      bind(target);
      return data;
    });
  }

  // failure — отказ запроса виден там, куда вставлялся бы ответ.
  function failure(target, err) {
    target.textContent = 'Не удалось обновить: ' + (err && err.message ? err.message : err);
  }

  // get — запрос данных по data-wex-get.
  function get(el) {
    const url = el.dataset.wexGet;
    const target = targetFor(el) || el;
    el.classList.add('is-loading');
    return fetch(url, { headers: { Accept: 'text/html, application/json' } })
      .then(function (response) {
        if (!response.ok) throw new Error(String(response.status));
        return inserted(target, url, response);
      })
      .catch(function (err) {
        failure(target, err);
      })
      .then(function () {
        el.classList.remove('is-loading');
      });
  }

  // includedValue — значение подключаемого элемента: поле формы или текст.
  function includedValue(source) {
    if (source.isContentEditable) return source.innerText;
    if (source.value !== undefined && source.tagName !== 'DIV') return source.value;
    return source.textContent;
  }

  // post — запрос записи по data-wex-post.
  function post(el) {
    const url = el.dataset.wexPost;
    const target = targetFor(el) || el;
    const body = {};
    const include = el.dataset.wexInclude;
    if (include) {
      const source = document.querySelector(include);
      if (source) body[el.dataset.wexField || 'text'] = includedValue(source);
    } else if (el.value !== undefined) {
      body[el.dataset.wexField || 'value'] = el.value;
    }
    if (el.dataset.wexExtra) {
      try {
        Object.assign(body, JSON.parse(el.dataset.wexExtra));
      } catch (err) {
        body.wex_extra_error = String(err);
      }
    }
    el.classList.add('is-loading');
    return fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
      body: JSON.stringify(body),
    })
      .then(function (response) {
        if (!response.ok) throw new Error(String(response.status));
        return inserted(target, url, response);
      })
      .catch(function (err) {
        failure(target, err);
      })
      .then(function () {
        el.classList.remove('is-loading');
      });
  }

  // bind связывает data-wex-* в поддереве; повторный вызов ничего не дублирует.
  function bind(root) {
    const scope = root || document;
    scope.querySelectorAll('[data-wex-get]').forEach(function (el) {
      if (el.dataset.wexBound === 'get') return;
      el.dataset.wexBound = 'get';
      el.addEventListener('click', function (event) {
        event.preventDefault();
        get(el);
      });
    });
    scope.querySelectorAll('[data-wex-post]').forEach(function (el) {
      if (el.dataset.wexBound === 'post') return;
      el.dataset.wexBound = 'post';
      const eventName = el.tagName === 'SELECT' || el.tagName === 'INPUT' ? 'change' : 'click';
      el.addEventListener(eventName, function (event) {
        event.preventDefault();
        post(el);
      });
    });
    if (scope.matches && scope.matches('[data-wex-get]') && scope.dataset.wexBound !== 'get') {
      scope.dataset.wexBound = 'get';
      scope.addEventListener('click', function (event) {
        event.preventDefault();
        get(scope);
      });
    }
    if (scope.matches && scope.matches('[data-wex-post]') && scope.dataset.wexBound !== 'post') {
      scope.dataset.wexBound = 'post';
      scope.addEventListener('click', function (event) {
        event.preventDefault();
        post(scope);
      });
    }
  }

  window.wex = { json: json, bind: bind, get: get, post: post };

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', function () {
      bind(document);
    });
  } else {
    bind(document);
  }
})();
