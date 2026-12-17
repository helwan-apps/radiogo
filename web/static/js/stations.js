// Main panel: heading, search/sort, station grid and pagination.
import { api } from './api.js';
import { fillArt } from './art.js';
import { $, $$, debounce, h } from './dom.js';
import { icon } from './icons.js';
import { isFavorite, toggleFavorite } from './favorites.js';
import { countryName, flag, fmt, onLangChange, t } from './i18n.js';
import { playStation } from './player.js';
import { on, set, state } from './state.js';

const PAGE_SIZE = 60;

let token = 0;        // identifies the latest request; older responses are dropped
let controller = null;
let offset = 0;

const els = {};

export function initStations() {
  Object.assign(els, {
    grid: $('#stations'),
    status: $('#status'),
    more: $('#btn-more'),
    title: $('#view-title'),
    sub: $('#view-sub'),
    search: $('#station-search'),
    sort: $('#sort'),
  });

  els.search.addEventListener(
    'input',
    debounce(() => {
      set({ query: els.search.value.trim() });
      load();
    }, 300),
  );
  els.sort.addEventListener('change', () => {
    set({ order: els.sort.value });
    load();
  });
  els.more.addEventListener('click', () => load({ append: true }));

  on('route', () => {
    els.search.value = '';
    renderHeading();
    load();
  });
  on('countries', renderHeading);
  on('favorites', () => {
    refreshCards();
    if (state.view === 'favorites') load();
  });
  on('current', refreshCards);
  on('playerState', refreshCards);
  onLangChange(() => {
    renderHeading();
    refreshCards();
  });
}

function renderHeading() {
  const { view, country, countries, query } = state;
  els.sort.hidden = view === 'favorites';

  if (view === 'country') {
    const info = countries.find((c) => c.code === country);
    const name = countryName(country, info?.name ?? country);
    els.title.textContent = `${flag(country)} ${name}`;
    els.sub.textContent = info ? t('stationCount', fmt(info.stationCount)) : '';
  } else if (view === 'favorites') {
    els.title.textContent = t('favorites');
    els.sub.textContent = t('stationCount', fmt(state.favorites.length));
  } else {
    els.title.textContent = t('world');
    els.sub.textContent = t('worldSub');
  }
  if (query) els.sub.textContent = t('resultsFor', query);
}

export async function load({ append = false } = {}) {
  const mine = ++token;
  controller?.abort();
  controller = new AbortController();

  if (state.view === 'favorites') {
    renderFavorites();
    return;
  }

  if (!append) {
    offset = 0;
    els.grid.replaceChildren(...Array.from({ length: 8 }, () => h('div', { class: 'skeleton' })));
    els.more.hidden = true;
  }
  setStatus(null);
  renderHeading();

  const params = { order: state.order, limit: PAGE_SIZE, offset };
  if (state.view === 'country') params.country = state.country;
  if (state.query) params.q = state.query;

  try {
    const list = await api.stations(params, controller.signal);
    if (mine !== token) return;

    if (!append) els.grid.replaceChildren();
    els.grid.append(...list.map(card));
    offset += list.length;
    els.more.hidden = list.length < PAGE_SIZE;

    if (els.grid.children.length === 0) setStatus({ message: t('empty') });
    refreshCards();
  } catch (err) {
    if (err.name === 'AbortError' || mine !== token) return;
    if (!append) els.grid.replaceChildren();
    els.more.hidden = true;
    setStatus({ message: t('errorLoad'), retry: () => load({ append }) });
  }
}

function renderFavorites() {
  const q = state.query.toLowerCase();
  const list = state.favorites.filter(
    (s) => !q || [s.name, s.tags, s.country].some((v) => (v || '').toLowerCase().includes(q)),
  );
  els.grid.replaceChildren(...list.map(card));
  els.more.hidden = true;
  renderHeading();
  setStatus(list.length === 0 ? { message: t('emptyFav') } : null);
  refreshCards();
}

function setStatus(info) {
  if (!info) {
    els.status.replaceChildren();
    return;
  }
  const nodes = [h('p', {}, info.message)];
  if (info.retry) nodes.push(h('button', { class: 'btn', type: 'button', onclick: info.retry }, t('retry')));
  els.status.replaceChildren(...nodes);
}

function meta(s) {
  const tags = (s.tags || '').split(',').map((x) => x.trim()).filter(Boolean).slice(0, 2);
  const quality = s.codec ? (s.bitrate ? `${s.codec} ${s.bitrate}k` : s.codec) : '';
  const place = state.view === 'country' ? '' : countryName(s.countryCode, s.country);
  return [place, ...tags, quality].filter(Boolean).join(' · ');
}

function card(s) {
  const art = h('div', { class: 'art' });
  fillArt(art, s);
  // The equalizer overlay lives next to the artwork so it survives a logo reload.
  const eq = h('span', { class: 'eq' }, h('i'), h('i'), h('i'));
  const artBox = h('div', { class: 'art-box' }, art, eq);

  const main = h('button', { class: 'card-main', type: 'button', onclick: () => playStation(s) },
    artBox,
    h('div', { class: 'card-text' },
      h('div', { class: 'card-name', title: s.name }, s.name),
      h('div', { class: 'card-meta' }, meta(s)),
    ),
  );

  const fav = h('button', {
    class: 'icon-btn fav',
    type: 'button',
    onclick: () => toggleFavorite(s),
  }, icon('heart'));

  return h('article', { class: 'card', 'data-id': s.id }, main, fav);
}

/** Sync playing / favorite markers on all visible cards. */
function refreshCards() {
  const { current, playerState } = state;
  $$('.card', els.grid).forEach((el) => {
    const id = el.dataset.id;
    const isCurrent = current?.id === id;
    el.classList.toggle('playing', isCurrent && playerState !== 'idle' && playerState !== 'error');
    el.classList.toggle('paused', isCurrent && playerState === 'paused');

    const fav = isFavorite(id);
    const btn = $('.fav', el);
    btn.classList.toggle('is-fav', fav);
    const label = t(fav ? 'removeFav' : 'addFav');
    btn.setAttribute('aria-label', label);
    btn.title = label;
  });
}
