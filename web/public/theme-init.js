// Apply the theme before first paint to avoid a flash. A file of its own, because the Content-Security-Policy of the console
// (web/embed.go) runs no script that is written into the page.
(function () {
  try {
    var t = localStorage.getItem("openlog.theme") || "system";
    var dark = t === "dark" || (t === "system" && window.matchMedia("(prefers-color-scheme: dark)").matches);
    if (dark) document.documentElement.classList.add("dark");
  } catch (e) {}
})();
