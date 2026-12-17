import { api } from './api.js';
import { set, state } from './state.js';

export const isFavorite = (id) => state.favorites.some((f) => f.id === id);

export async function loadFavorites() {
  try {
    set({ favorites: (await api.favorites()) ?? [] });
  } catch (err) {
    console.error('favorites:', err);
  }
}

export async function toggleFavorite(station) {
  try {
    const list = isFavorite(station.id)
      ? await api.removeFavorite(station.id)
      : await api.addFavorite(station);
    set({ favorites: list ?? [] });
  } catch (err) {
    console.error('favorites:', err);
  }
}
