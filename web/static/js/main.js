// Entry point: wires the modules together and picks the starting view.
import { api } from './api.js';
import { $, $$ } from './dom.js';
import { loadFavorites } from './favorites.js';
import { icon } from './icons.js';
import { applyStatic, onLangChange, toggleLang } from './i18n.js';
import { initCountries } from './countries.js';
import { initPlayer } from './player.js';
import { initStations } from './stations.js';
import { go, on, prefs, set, state } from './state.js';

function setupDrawer() {
  const sidebar = $('#sidebar');
  const scrim = $('#scrim');
  const close = () => {
    sidebar.classList.remove('open');
    scrim.classList.remove('show');
  };
  $('#btn-menu').addEventListener('click', () => {
    sidebar.classList.add('open');
    scrim.classList.add('show');
  });
  scrim.addEventListener('click', close);
  document.addEventListener('keydown', (e) => e.key === 'Escape' && close());
  return close;
}

function hydrateIcons() {
  $$('[data-icon]').forEach((el) => el.replaceChildren(icon(el.dataset.icon)));
}

/** Last visited view, else the visitor's own country (from the browser locale), else the world. */
function startingRoute() {
  const saved = prefs.get('route', null);
  const known = (code) => state.countries.some((c) => c.code === code);

  if (saved?.view === 'favorites' && state.favorites.length) return ['favorites', ''];
  if (saved?.view === 'country' && known(saved.country)) return ['country', saved.country];
  if (saved?.view === 'world') return ['world', ''];

  const region = (navigator.language || '').split('-')[1]?.toUpperCase();
  if (region && known(region)) return ['country', region];
  return ['world', ''];
}

async function boot() {
  applyStatic();
  hydrateIcons();

  const closeDrawer = setupDrawer();
  $('#btn-lang').addEventListener('click', toggleLang);
  $('#sort').value = state.order;

  initPlayer();
  initCountries(closeDrawer);
  initStations();

  on('route', () => prefs.set('route', { view: state.view, country: state.country }));
  onLangChange(() => {
    $('#sort').value = state.order; // options were re-labelled, keep the selection
  });

  // The directory and favorites load in parallel; the first view needs both.
  const [countries] = await Promise.allSettled([api.countries(), loadFavorites()]);
  if (countries.status === 'fulfilled') set({ countries: countries.value });
  else console.error('countries:', countries.reason);

  go(...startingRoute());
}

boot();
