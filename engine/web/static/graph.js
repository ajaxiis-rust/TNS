"use strict";

// «Граф отношений» (T-08-06, UI-05.6): связи между персонажами из social_graph.
// Canvas растягивается на весь остаток вкладки. Данные — только чтение из
// /api/atlas/worlds/graph.
(function () {
  var IDS = {
    viewport: "atlas-graph-viewport",
    canvas: "atlas-graph-canvas",
    status: "atlas-graph-status"
  };

  var lastData = null;
  var resizeTimer = 0;
  var viewportObserved = false;

  function byId(id) {
    return document.getElementById(id);
  }

  function setStatus(message) {
    var el = byId(IDS.status);
    if (el) {
      el.textContent = message;
    }
  }

  // Цвета берём из темы, чтобы граф не выпадал из тёмной панели Атласа.
  function themeColors() {
    var cs = getComputedStyle(document.documentElement);
    function pick(name, fallback) {
      var value = (cs.getPropertyValue(name) || "").trim();
      return value || fallback;
    }
    return {
      bg: pick("--card", "#143238"),
      hair: pick("--hair", "rgba(243, 236, 223, 0.06)"),
      edge: pick("--line-strong", "rgba(166, 132, 74, 0.45)"),
      text: pick("--text", "#f3ecdf"),
      muted: pick("--muted", "#a5b6b8"),
      accent: pick("--brass-2", "#c9a86a")
    };
  }

  function apiJSON(path) {
    return fetch(path, { headers: { Accept: "application/json" } }).then(function (res) {
      return res.json().catch(function () {
        return {};
      }).then(function (body) {
        if (!res.ok) {
          throw new Error((body && body.error && body.error.message) || res.statusText);
        }
        return body;
      });
    });
  }

  function activeSlug(worlds) {
    var slug = worlds.active || "";
    if (!slug && worlds.worlds && worlds.worlds.length) {
      slug = worlds.worlds[0].slug;
    }
    return slug;
  }

  function drawGrid(ctx, width, height, colors) {
    var step = 72;
    ctx.strokeStyle = colors.hair;
    ctx.lineWidth = 1;
    ctx.beginPath();
    for (var x = (width % step) / 2; x < width; x += step) {
      ctx.moveTo(x, 0);
      ctx.lineTo(x, height);
    }
    for (var y = (height % step) / 2; y < height; y += step) {
      ctx.moveTo(0, y);
      ctx.lineTo(width, y);
    }
    ctx.stroke();
  }

  // Подпись узла уходит наружу от центра и не пересекает соседние подписи;
  // у края панели она прижимается внутрь.
  function drawLabel(ctx, text, x, y, width, height) {
    var dx = x - width / 2;
    var dy = y - height / 2;
    var dist = Math.sqrt(dx * dx + dy * dy);
    var dirX = dist < 1 ? 1 : dx / dist;
    var dirY = dist < 1 ? 0 : dy / dist;
    var tx = x + dirX * 14;
    var ty = y + dirY * 14 + 4;
    var textWidth = ctx.measureText(text).width;
    if (dirX < -0.3) {
      ctx.textAlign = "right";
      tx = Math.max(6 + textWidth, x - 14);
    } else if (dirX > 0.3) {
      ctx.textAlign = "left";
      tx = Math.min(width - 6 - textWidth, x + 14);
    } else {
      ctx.textAlign = "center";
      tx = Math.max(6 + textWidth / 2, Math.min(width - 6 - textWidth / 2, x));
    }
    ctx.fillText(text, tx, ty);
  }

  function drawGraph(data) {
    lastData = data;
    var canvas = byId(IDS.canvas);
    var viewport = byId(IDS.viewport);
    if (!canvas || !viewport) {
      return;
    }
    var width = Math.max(280, viewport.clientWidth);
    var height = Math.max(240, viewport.clientHeight);
    var dpr = window.devicePixelRatio || 1;
    var pixelWidth = Math.round(width * dpr);
    var pixelHeight = Math.round(height * dpr);
    if (canvas.width !== pixelWidth || canvas.height !== pixelHeight) {
      canvas.width = pixelWidth;
      canvas.height = pixelHeight;
    }
    var ctx = canvas.getContext("2d");
    if (!ctx) {
      return;
    }

    var colors = themeColors();
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.fillStyle = colors.bg;
    ctx.fillRect(0, 0, width, height);
    drawGrid(ctx, width, height, colors);

    var dict = window.I18N || {};
    var nodes = data.nodes || [];
    var edges = data.edges || [];
    // Безымянные заглушки не рисуем: остаются персонажи с именем и все, кто
    // участвует в связи. Связей может не быть — узлы всё равно показываем.
    var linked = {};
    edges.forEach(function (e) {
      linked[e.a_character_id] = true;
      linked[e.b_character_id] = true;
    });
    var shown = nodes.filter(function (n) {
      return linked[n.id] || String(n.name == null ? "" : n.name).trim() !== "";
    });
    if (!shown.length) {
      setStatus(dict["atlas.graph.empty"] || "Связей пока нет — они появятся по ходу истории.");
      return;
    }

    var positions = {};
    if (shown.length === 1) {
      positions[shown[0].id] = { x: width / 2, y: height / 2 };
    } else if (shown.length === 2) {
      var offset = Math.min(120, width / 4);
      positions[shown[0].id] = { x: width / 2 - offset, y: height / 2 };
      positions[shown[1].id] = { x: width / 2 + offset, y: height / 2 };
    } else {
      var radius = Math.max(80, Math.min(width, height) / 2 - 70);
      shown.forEach(function (n, i) {
        var angle = (2 * Math.PI * i) / shown.length - Math.PI / 2;
        positions[n.id] = {
          x: width / 2 + radius * Math.cos(angle),
          y: height / 2 + radius * Math.sin(angle)
        };
      });
    }

    ctx.save();
    ctx.strokeStyle = colors.edge;
    ctx.lineWidth = 1.2;
    (data.edges || []).forEach(function (e) {
      var a = positions[e.a_character_id];
      var b = positions[e.b_character_id];
      if (!a || !b) {
        return;
      }
      ctx.beginPath();
      ctx.moveTo(a.x, a.y);
      ctx.lineTo(b.x, b.y);
      ctx.stroke();
      ctx.fillStyle = colors.muted;
      ctx.font = "11px system-ui, sans-serif";
      var relation = String(e.relation == null ? "" : e.relation);
      if (relation) {
        var relationWidth = ctx.measureText(relation).width;
        var relationX = Math.min((a.x + b.x) / 2 + 4, width - relationWidth - 6);
        ctx.fillText(relation, Math.max(6, relationX), (a.y + b.y) / 2 - 4);
      }
    });
    ctx.restore();

    ctx.font = "13px system-ui, sans-serif";
    shown.forEach(function (n) {
      var p = positions[n.id];
      if (!p) {
        return;
      }
      ctx.beginPath();
      ctx.arc(p.x, p.y, 8, 0, Math.PI * 2);
      ctx.fillStyle = colors.accent;
      ctx.fill();
      var name = String(n.name == null ? "" : n.name).trim();
      if (name) {
        ctx.fillStyle = colors.text;
        drawLabel(ctx, name, p.x, p.y, width, height);
      }
    });
    ctx.textAlign = "start";

    setStatus("Персонажей: " + shown.length + (edges.length ? " · связей: " + edges.length : " · связей нет"));
  }

  function redraw() {
    if (lastData) {
      drawGraph(lastData);
    }
  }

  function scheduleRedraw() {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(redraw, 100);
  }

  function observeViewport() {
    if (viewportObserved) {
      return;
    }
    var viewport = byId(IDS.viewport);
    if (!viewport) {
      return;
    }
    viewportObserved = true;
    if (typeof ResizeObserver !== "undefined") {
      new ResizeObserver(scheduleRedraw).observe(viewport);
    }
    window.addEventListener("resize", scheduleRedraw);
  }

  function loadFor(slug) {
    if (!slug) {
      drawGraph({ nodes: [] });
      return Promise.resolve();
    }
    return apiJSON("/api/atlas/worlds/graph?world=" + encodeURIComponent(slug)).then(drawGraph);
  }

  // loadGraph рисует граф выбранного мира; без аргумента — мир рабочего
  // пространства, иначе активный мир Атласа.
  function loadGraph(world) {
    if (!byId(IDS.canvas)) {
      return;
    }
    observeViewport();
    var slug = world || window.__activeSlug || "";
    if (slug) {
      loadFor(slug).catch(function (err) {
        setStatus(err.message);
      });
      return;
    }
    apiJSON("/api/atlas/worlds").then(function (worlds) {
      return loadFor(activeSlug(worlds));
    }).catch(function (err) {
      setStatus(err.message);
    });
  }

  function watchTheme() {
    if (typeof MutationObserver === "undefined") {
      return;
    }
    new MutationObserver(scheduleRedraw).observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["data-theme"]
    });
  }

  function start() {
    if (byId(IDS.canvas)) {
      loadGraph();
    }
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", start);
  } else {
    start();
  }
  watchTheme();

  window.TNSGraph = { render: loadGraph, start: start, redraw: redraw };
})();
