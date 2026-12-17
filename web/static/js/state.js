// Shared application state with a minimal pub/sub.

export const state = {
  view: 'world', // 'world' | 'country' | 'favorites'
  country: '',   // ISO code when view === 'country'
  countries: [],
  query: '',
  order: 'votes',
  favorites: [],
  current: null, // station being played
  playerState: 'idle', // idle | loading | playing | paused | error
};

const listeners = new Map();

export function on(key, fn) {
  if (!listeners.has(key)) listeners.set(key, new Set());
  listeners.get(key).add(fn);
}

function emit(key) {
  listeners.get(key)?.forEach((fn) => fn(state[key], state));
}

/** Update fields; one event per changed key. */
export function set(patch) {
  Object.assign(state, patch);
  Object.keys(patch).forEach(emit);
}

/** Change view and country together, firing a single 'route' event. */
export function go(view, country = '') {
  state.view = view;
  state.country = country;
  state.query = '';
  emit('route');
}

// localStorage can be unavailable (private mode, disabled); never let it crash the UI.
export const prefs = {
  get(key, fallback) {
    try {
      const raw = localStorage.getItem('radiogo:' + key);
      return raw === null ? fallback : JSON.parse(raw);
    } catch {
      return fallback;
    }
  },
  set(key, value) {
    try {
      localStorage.setItem('radiogo:' + key, JSON.stringify(value));
    } catch {
      /* ignore */
    }
  },
};
