// Thin wrapper over the Go backend's JSON API.

async function request(path, options) {
  const res = await fetch(path, options);
  if (!res.ok) {
    let message = res.statusText;
    try {
      message = (await res.json()).error || message;
    } catch {
      /* body was not JSON */
    }
    throw new Error(message);
  }
  return res.status === 204 ? null : res.json();
}

const json = (method, body) => ({
  method,
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(body),
});

export const api = {
  countries: () => request('/api/countries'),
  stations: (params, signal) =>
    request('/api/stations?' + new URLSearchParams(params), { signal }),
  click: (id) => fetch(`/api/click/${encodeURIComponent(id)}`, { method: 'POST' }).catch(() => {}),
  favorites: () => request('/api/favorites'),
  addFavorite: (station) => request('/api/favorites', json('POST', station)),
  removeFavorite: (id) => request(`/api/favorites/${encodeURIComponent(id)}`, { method: 'DELETE' }),
};
