document.addEventListener('DOMContentLoaded', () => {
  const root = document.documentElement;

  // Theme toggle, remembered between visits.
  let saved = null;
  try { saved = localStorage.getItem('gw-theme'); } catch (_) { /* storage blocked */ }
  if (saved === 'light' || saved === 'dark') root.dataset.theme = saved;

  document.getElementById('theme-toggle').addEventListener('click', () => {
    const next = root.dataset.theme === 'light' ? 'dark' : 'light';
    root.dataset.theme = next;
    try { localStorage.setItem('gw-theme', next); } catch (_) { /* ignore */ }
  });

  // Copy buttons on every code block.
  document.querySelectorAll('pre').forEach((pre) => {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'copy-btn';
    button.textContent = 'copy';
    button.addEventListener('click', async () => {
      const code = pre.querySelector('code');
      try {
        await navigator.clipboard.writeText(code ? code.textContent : pre.textContent);
        button.textContent = 'copied';
      } catch (_) {
        button.textContent = 'failed';
      }
      setTimeout(() => { button.textContent = 'copy'; }, 1500);
    });
    pre.appendChild(button);
  });

  // Highlight the nav item for the section currently in view.
  const links = Array.from(document.querySelectorAll('.site-header nav a[href^="#"]'));
  const sections = links
    .map((link) => document.querySelector(link.getAttribute('href')))
    .filter(Boolean);

  const observer = new IntersectionObserver((entries) => {
    entries.forEach((entry) => {
      if (!entry.isIntersecting) return;
      links.forEach((link) => {
        link.classList.toggle('active', link.getAttribute('href') === '#' + entry.target.id);
      });
    });
  }, { rootMargin: '-40% 0px -55% 0px' });

  sections.forEach((section) => observer.observe(section));
});
