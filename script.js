const root = document.documentElement;
const button = document.getElementById('theme');

let theme = root.dataset.theme;
if (theme !== 'dark' && theme !== 'light') {
  theme = window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
}

function apply() {
  root.dataset.theme = theme;
  button.textContent = theme === 'dark' ? '☾ dark' : '☀ light';
}

button.addEventListener('click', () => {
  theme = theme === 'dark' ? 'light' : 'dark';
  try { localStorage.setItem('gw-theme', theme); } catch (e) { /* ignore */ }
  apply();
});

apply();
