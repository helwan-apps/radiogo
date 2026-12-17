// Station artwork: the station's own logo, or a radio glyph when it has none or fails to load.
import { h } from './dom.js';
import { icon } from './icons.js';

export function fillArt(container, station) {
  const fallback = () => container.replaceChildren(icon('radio'));

  if (!station?.favicon || !/^https?:\/\//.test(station.favicon)) {
    fallback();
    return;
  }
  const img = h('img', { src: station.favicon, alt: '', loading: 'lazy', referrerpolicy: 'no-referrer' });
  img.addEventListener('error', fallback, { once: true });
  container.replaceChildren(img);
}
