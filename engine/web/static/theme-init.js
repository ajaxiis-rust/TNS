// Тема до первой отрисовки (W1): без зависимостей, ставит data-theme на <html>.
(function () {
  var root = document.documentElement;
  var THEMES = ["midnight", "parchment", "graphite"];
  var ALIASES = { dark: "midnight", light: "parchment", custom: "graphite" };
  function canonical(value) {
    if (ALIASES[value]) {
      return ALIASES[value];
    }
    return THEMES.indexOf(value) >= 0 ? value : "";
  }
  var theme = canonical(new URLSearchParams(window.location.search).get("theme"));
  if (!theme) {
    try {
      theme = canonical(window.localStorage.getItem("tns65.theme")) || "midnight";
    } catch (err) {
      theme = "midnight";
    }
  }
  root.dataset.theme = theme;
})();
