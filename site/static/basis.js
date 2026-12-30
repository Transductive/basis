if (navigator.clipboard) {
  for (const copy of document.querySelectorAll('[data-copy]')) {
    copy.hidden = false;
    copy.addEventListener('click', async () => {
      const status = copy.nextElementSibling;
      try {
        await navigator.clipboard.writeText(copy.dataset.copy);
        status.textContent = 'Copied';
      } catch {
        status.textContent = 'Select the line to copy it manually.';
      }
      setTimeout(() => { status.textContent = ''; }, 3000);
    });
  }
}

function showRelease() {
  const key = location.hash.slice(1);
  for (const family of document.querySelectorAll('[data-engine]')) {
    if (key.startsWith(family.dataset.engine + '-')) {
      location.replace(family.href + location.hash);
      return;
    }
  }
  const row = document.getElementById(key);
  if (row instanceof HTMLDetailsElement) {
    row.open = true;
    row.scrollIntoView();
  }
}
window.addEventListener('hashchange', showRelease);
showRelease();

for (const section of document.querySelectorAll('.lookup')) {
  const search = section.querySelector('input');
  search.hidden = false;
  search.addEventListener('input', () => {
    const query = search.value.trim().toUpperCase();
    for (const group of section.querySelectorAll('details')) {
      const ids = group.dataset.ids.split(' ').filter(id => id && id.toUpperCase().includes(query));
      group.open = Boolean(query && ids.length);
      group.querySelector('sup').textContent = ids.length;
      const note = group.querySelector('.note');
      if (note) note.hidden = ids.length <= 30;
      const links = ids.slice(0, 30).map(id => {
        const link = document.createElement('a');
        link.href = group.dataset.prefix + encodeURIComponent(id);
        link.textContent = id;
        return link;
      });
      group.querySelector('.ids').replaceChildren(...(links.length ? links : ['No matches']));
    }
  });
}
