const copy = document.querySelector('[data-copy]');
if (navigator.clipboard && copy) {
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

function showRelease() {
  const row = document.getElementById(location.hash.slice(1));
  if (row instanceof HTMLDetailsElement) {
    row.open = true;
    row.scrollIntoView();
  }
}
window.addEventListener('hashchange', showRelease);
showRelease();
