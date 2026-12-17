// Audio playback, player bar rendering, Media Session and keyboard shortcuts.
import { api } from './api.js';
import { fillArt } from './art.js';
import { $ } from './dom.js';
import { icon } from './icons.js';
import { isFavorite, toggleFavorite } from './favorites.js';
import { countryName, onLangChange, t } from './i18n.js';
import { on, prefs, set, state } from './state.js';

const audio = new Audio();
audio.preload = 'none';

const els = {};

export function initPlayer() {
  Object.assign(els, {
    root: $('#player'),
    art: $('#np-art'),
    title: $('#np-title'),
    sub: $('#np-sub'),
    play: $('#btn-play'),
    fav: $('#btn-np-fav'),
    mute: $('#btn-mute'),
    volume: $('#volume'),
  });

  audio.volume = prefs.get('volume', 0.8);
  audio.muted = prefs.get('muted', false);
  els.volume.value = audio.muted ? 0 : audio.volume;

  els.play.addEventListener('click', toggle);
  els.fav.addEventListener('click', () => state.current && toggleFavorite(state.current));
  els.mute.addEventListener('click', toggleMute);
  els.volume.addEventListener('input', () => {
    audio.volume = Number(els.volume.value);
    audio.muted = audio.volume === 0;
    prefs.set('volume', audio.volume || prefs.get('volume', 0.8));
    prefs.set('muted', audio.muted);
    renderVolume();
  });

  audio.addEventListener('playing', () => set({ playerState: 'playing' }));
  audio.addEventListener('waiting', () => {
    if (!audio.paused) set({ playerState: 'loading' });
  });
  audio.addEventListener('pause', () => {
    // Switching stations triggers a pause while the new stream is already starting.
    if (audio.paused && state.playerState !== 'error') set({ playerState: 'paused' });
  });
  audio.addEventListener('error', () => {
    if (state.current) set({ playerState: 'error' });
  });

  document.addEventListener('keydown', onKey);

  on('current', render);
  on('playerState', render);
  on('favorites', render);
  onLangChange(render);

  renderVolume();
  render();
}

export function playStation(station) {
  set({ current: station, playerState: 'loading' });
  start();
  api.click(station.id);
  updateMediaSession(station);
}

function start() {
  audio.src = state.current.url; // reloading the URL also jumps back to "live"
  audio.play().catch((err) => {
    if (err.name === 'AbortError') return; // superseded by another station
    set({ playerState: 'error' });
  });
}

function toggle() {
  if (!state.current) return;
  if (state.playerState === 'playing' || state.playerState === 'loading') {
    audio.pause();
  } else {
    set({ playerState: 'loading' });
    start();
  }
}

function toggleMute() {
  audio.muted = !audio.muted;
  if (!audio.muted && audio.volume === 0) audio.volume = 0.5;
  prefs.set('muted', audio.muted);
  renderVolume();
}

function onKey(e) {
  if (e.target.closest?.('input, select, textarea, button')) return;
  if (e.code === 'Space') {
    e.preventDefault();
    toggle();
  } else if (e.key === 'm' || e.key === 'M') {
    toggleMute();
  }
}

function renderVolume() {
  els.mute.replaceChildren(icon(audio.muted || audio.volume === 0 ? 'mute' : 'volume'));
  const label = t(audio.muted ? 'unmute' : 'mute');
  els.mute.setAttribute('aria-label', label);
  els.mute.title = label;
  els.volume.value = audio.muted ? 0 : audio.volume;
}

function describe(station) {
  const parts = [countryName(station.countryCode, station.country)];
  if (station.codec) {
    parts.push(station.bitrate ? `${station.codec} ${station.bitrate}k` : station.codec);
  }
  return parts.filter(Boolean).join(' · ');
}

function render() {
  const { current, playerState } = state;
  els.root.dataset.state = current ? playerState : 'idle';

  if (current) {
    fillArt(els.art, current);
    els.title.textContent = current.name;
    els.sub.textContent =
      playerState === 'loading' ? t('connecting')
      : playerState === 'error' ? t('streamError')
      : describe(current);
  } else {
    els.art.replaceChildren(icon('radio'));
    els.title.textContent = t('appName');
    els.sub.textContent = t('nothingPlaying');
  }

  const running = playerState === 'playing' || playerState === 'loading';
  els.play.disabled = !current;
  els.play.replaceChildren(icon(running ? 'pause' : 'play'));
  const playLabel = t(running ? 'pause' : 'play');
  els.play.setAttribute('aria-label', playLabel);
  els.play.title = playLabel;

  const fav = current ? isFavorite(current.id) : false;
  els.fav.disabled = !current;
  els.fav.classList.toggle('is-fav', fav);
  els.fav.setAttribute('aria-label', t(fav ? 'removeFav' : 'addFav'));
  els.fav.title = t(fav ? 'removeFav' : 'addFav');

  renderVolume();
}

function updateMediaSession(station) {
  if (!('mediaSession' in navigator)) return;
  navigator.mediaSession.metadata = new MediaMetadata({
    title: station.name,
    artist: countryName(station.countryCode, station.country),
    artwork: /^https?:\/\//.test(station.favicon || '') ? [{ src: station.favicon }] : [],
  });
  navigator.mediaSession.setActionHandler('play', toggle);
  navigator.mediaSession.setActionHandler('pause', toggle);
}
