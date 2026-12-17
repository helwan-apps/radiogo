// Sidebar: shortcuts (world, favorites) and the searchable country list.
import { $, $$, debounce, h } from './dom.js';
import { countryName, flag, fmt, getLang, onLangChange, t } from './i18n.js';
import { go, on, state } from './state.js';

let filter = '';

export function initCountries(onSelect) {
  const list = $('#country-list');

  $('#country-search').addEventListener(
    'input',
    debounce((e) => {
      filter = e.target.value.trim().toLowerCase();
      renderCountries();
    }, 120),
  );

  list.addEventListener('click', (e) => {
    const btn = e.target.closest('button[data-code]');
    if (btn) {
      go('country', btn.dataset.code);
      onSelect?.();
    }
  });

  $$('.shortcuts .nav-item').forEach((btn) =>
    btn.addEventListener('click', () => {
      go(btn.dataset.view);
      onSelect?.();
    }),
  );

  on('countries', renderCountries);
  on('route', highlight);
  on('favorites', renderFavCount);
  onLangChange(() => {
    renderCountries();
    renderFavCount();
  });
  renderFavCount();
}

export function renderCountries() {
  const list = $('#country-list');
  const lang = getLang();

  const rows = state.countries
    .map((c) => ({ ...c, label: countryName(c.code, c.name) }))
    .filter((c) => !filter || c.label.toLowerCase().includes(filter) || c.name.toLowerCase().includes(filter))
    .sort((a, b) => a.label.localeCompare(b.label, lang));

  if (rows.length === 0) {
    list.replaceChildren(
      h('li', { class: 'list-empty' }, state.countries.length ? t('noCountries') : ''),
    );
    return;
  }

  list.replaceChildren(
    ...rows.map((c) =>
      h('li', {},
        h('button', { type: 'button', 'data-code': c.code, title: c.label },
          h('span', { class: 'flag', 'aria-hidden': 'true' }, flag(c.code)),
          h('span', { class: 'country-name' }, c.label),
          h('span', { class: 'country-count' }, fmt(c.stationCount)),
        ),
      ),
    ),
  );
  highlight();
}

export function highlight() {
  $$('.shortcuts .nav-item').forEach((b) =>
    b.classList.toggle('active', b.dataset.view === state.view));
  $$('#country-list button').forEach((b) =>
    b.classList.toggle('active', state.view === 'country' && b.dataset.code === state.country));

  const active = $('#country-list button.active');
  active?.scrollIntoView({ block: 'nearest' });
}

function renderFavCount() {
  $('#fav-count').textContent = state.favorites.length ? fmt(state.favorites.length) : '';
}
