// Безопасный markdown для листа истории: экранирование HTML, абзацы,
// переносы строк, заголовки, списки «--», цитаты, код, ссылки и выделение.
// Списки намеренно начинаются с двух дефисов: одиночный «-» остаётся
// репликой диалога и не превращается в список.

(function () {
  'use strict';

  function esc(value) {
    return String(value == null ? '' : value)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function safeHref(url) {
    const value = String(url || '').trim();
    if (!value) return '';
    if (/^(?:https?:)?\/\//i.test(value)) return value;
    if (/^(?:mailto:|#|\/)/i.test(value)) return value;
    return '';
  }

  // inline форматирует одну строку. Код и ссылки прячутся в токены, чтобы
  // звёздочки внутри них не превращались в курсив.
  function inline(text) {
    const stash = [];
    let seq = 0;

    function keep(html) {
      const token = '\uE000TNS' + seq + '\uE001';
      seq += 1;
      stash.push([token, html]);
      return token;
    }

    let out = esc(text);

    out = out.replace(/`([^`\n]+)`/g, function (_, code) {
      return keep('<code>' + code + '</code>');
    });

    out = out.replace(/\[([^\]]+)\]\(((?:[^()\s]|\([^()\s]*\))*)\)/g, function (_, label, url) {
      const href = safeHref(url);
      if (!href) return label;
      return keep('<a href="' + esc(href) + '" target="_blank" rel="noreferrer">' + label + '</a>');
    });

    out = out.replace(/\*\*([^*\n]+)\*\*/g, '<strong>$1</strong>');
    out = out.replace(/__([^_\n]+)__/g, '<strong>$1</strong>');
    out = out.replace(/(^|[^*])\*([^*\n]+)\*/g, '$1<em>$2</em>');
    out = out.replace(/(^|[^_])_([^_\n]+)_/g, '$1<em>$2</em>');

    stash.forEach(function (item) {
      out = out.split(item[0]).join(item[1]);
    });
    return out;
  }

  function render(source) {
    const lines = String(source == null ? '' : source).replace(/\r\n?/g, '\n').split('\n');
    let html = '';
    let paragraph = [];
    let list = [];
    let quote = [];
    let code = null;
    let codeLang = '';

    function flushParagraph() {
      if (!paragraph.length) return;
      const text = inline(paragraph.join('\n')).replace(/\n/g, '<br>');
      html += '<p>' + text + '</p>';
      paragraph = [];
    }

    function flushList() {
      if (!list.length) return;
      html += '<ul class="md-list">' + list.map(function (item) {
        return '<li>' + inline(item) + '</li>';
      }).join('') + '</ul>';
      list = [];
    }

    function flushQuote() {
      if (!quote.length) return;
      const text = inline(quote.join('\n')).replace(/\n/g, '<br>');
      html += '<blockquote>' + text + '</blockquote>';
      quote = [];
    }

    function flushAll() {
      flushParagraph();
      flushList();
      flushQuote();
    }

    for (let i = 0; i < lines.length; i += 1) {
      const line = lines[i];

      if (code) {
        if (/^```/.test(line)) {
          html += '<pre><code' + (codeLang ? ' class="language-' + esc(codeLang) + '"' : '') +
            '>' + code.map(esc).join('\n') + '</code></pre>';
          code = null;
          codeLang = '';
        } else {
          code.push(line);
        }
        continue;
      }

      if (/^```/.test(line)) {
        flushAll();
        const info = line.replace(/^```/, '').trim().split(/\s+/)[0];
        code = [];
        codeLang = info || '';
        continue;
      }

      if (!line.trim()) {
        flushAll();
        continue;
      }

      const heading = line.match(/^(#{1,4})\s+(.*)$/);
      if (heading) {
        flushAll();
        const level = heading[1].length;
        html += '<h' + level + '>' + inline(heading[2]) + '</h' + level + '>';
        continue;
      }

      const listItem = line.match(/^--\s+(.*)$/);
      if (listItem) {
        flushParagraph();
        flushQuote();
        list.push(listItem[1]);
        continue;
      }

      const quoted = line.match(/^>\s?(.*)$/);
      if (quoted) {
        flushParagraph();
        flushList();
        quote.push(quoted[1]);
        continue;
      }

      if (/^---+$/.test(line.trim())) {
        flushAll();
        html += '<hr>';
        continue;
      }

      flushList();
      flushQuote();
      paragraph.push(line);
    }

    if (code) {
      html += '<pre><code' + (codeLang ? ' class="language-' + esc(codeLang) + '"' : '') +
        '>' + code.map(esc).join('\n') + '</code></pre>';
    }
    flushAll();
    return html;
  }

  window.TNSMarkdown = { render: render };
})();
