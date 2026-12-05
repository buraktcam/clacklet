// Shared by the overlay and the settings page: key geometry, effect margins
// and colors, so the OBS size shown in the settings always matches the page.
(function () {
  'use strict';

  function hexToRgb(h) {
    const n = parseInt(h.slice(1), 16);
    return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
  }

  function rgba(hex, a) {
    const [r, g, b] = hexToRgb(hex);
    return `rgba(${r},${g},${b},${a})`;
  }

  // Dark text on light colors, white text on dark ones.
  function textOn(hex) {
    const [r, g, b] = hexToRgb(hex).map(v => {
      v /= 255;
      return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.32 ? '#1b1b1b' : '#ffffff';
  }

  function glowRadius(c) {
    return c.glow ? Math.round(c.size * 0.45 * c.glowStrength / 100) + 2 : 0;
  }

  function waveRadius(c) {
    return c.wave ? Math.round(c.size * 0.35) : 0;
  }

  // Themes (see overlay.html) draw outlines, tilts and offset shadows
  // outside the key box. These are their sizes in px for a given key size.
  function themeMetrics(c) {
    const s = c.size;
    switch (c.theme) {
      case 'pixel': { const u = Math.max(2, Math.round(s / 16)); return { u, extra: u * 2 }; }
      case 'sticker': { const ring = Math.max(3, Math.round(s * 0.07)); return { ring, extra: ring * 2 + 6 }; }
      case 'doodle': { const ink = Math.max(2, Math.round(s / 26)); const off = Math.max(3, Math.round(s / 16)); return { ink, off, extra: off + 4 }; }
      default: return { extra: 0 };
    }
  }

  // Label size relative to the classic look: the pixel font is very wide,
  // the handwriting font small for its size.
  const THEME_FONT = { pixel: 0.62, sticker: 1.05, doodle: 1.2 };
  function themeFontScale(c) { return THEME_FONT[c.theme] || 1; }

  // Room around the keys so glow, wave and theme outlines are never cut off
  // by the OBS source.
  function padding(c) {
    return 6 + Math.max(glowRadius(c), waveRadius(c)) + themeMetrics(c).extra;
  }

  function keyUnits(c, k, cat) {
    if (c.layout === 'custom' && k.x != null && k.y != null) return [k.x, k.y];
    return [cat.x, cat.y];
  }

  // Returns pixel boxes for the selected keys, shifted so the top-left key
  // touches the padding, plus the total page size for OBS.
  function compute(c, byId) {
    const U = c.size + c.gap;
    const items = [];
    for (const k of c.keys) {
      const cat = byId[k.id];
      if (!cat) continue;
      const [ux, uy] = keyUnits(c, k, cat);
      items.push({
        id: k.id, cat, cfg: k,
        x: ux * U, y: uy * U,
        w: cat.w * c.size + (cat.w - 1) * c.gap,
        h: cat.h * c.size + (cat.h - 1) * c.gap,
      });
    }
    const pad = padding(c);
    const press = c.pressEffect ? 2 : 0;
    if (!items.length) return { items, pad, width: 0, height: 0 };
    const minX = Math.min(...items.map(i => i.x));
    const minY = Math.min(...items.map(i => i.y));
    for (const i of items) { i.x = i.x - minX + pad; i.y = i.y - minY + pad; }
    const width = Math.ceil(Math.max(...items.map(i => i.x + i.w)) + pad);
    const height = Math.ceil(Math.max(...items.map(i => i.y + i.h)) + pad + press);
    return { items, pad, width, height };
  }

  // Font size that keeps longer labels (Backspace, Shift) inside the key.
  function fontSize(label, wPx, size) {
    const base = size * 0.36;
    const len = [...label].length;
    if (len <= 2) return base;
    return Math.max(9, Math.min(base * 0.8, (wPx * 0.78) / (len * 0.58)));
  }

  window.Clacklet = { hexToRgb, rgba, textOn, glowRadius, waveRadius, padding, compute, fontSize, keyUnits, themeMetrics, themeFontScale };
})();
