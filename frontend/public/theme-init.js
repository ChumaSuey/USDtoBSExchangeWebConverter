;(function () {
  try {
    var stored = localStorage.getItem('cambio-theme')
    var theme =
      stored === 'dark' || stored === 'light'
        ? stored
        : window.matchMedia('(prefers-color-scheme: dark)').matches
          ? 'dark'
          : 'light'
    document.documentElement.dataset.theme = theme
    document.documentElement.style.colorScheme = theme
  } catch {
    /* ignore: the CSS defaults to the light theme */
  }
})()
