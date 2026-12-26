import { t } from "./i18n.js";

// Upstream sends ISO 8601 (e.g. 2026-08-20T11:32:06+02:00), but has also used
// Italian DD/MM/YYYY. new Date() misreads a slash date as US MM/DD/YYYY —
// silently swapping day and month for any day <= 12 — so parse those by hand
// and leave everything else (ISO, timestamps) to the native parser.
function parseUpstreamDate(dateStr) {
  const m = dateStr.match(
    /^(\d{1,2})\/(\d{1,2})\/(\d{4})(?:[ T](\d{1,2}):(\d{2})(?::(\d{2}))?)?/,
  );
  if (m) {
    return new Date(+m[3], +m[2] - 1, +m[1], +(m[4] || 0), +(m[5] || 0), +(m[6] || 0));
  }
  return new Date(dateStr);
}

export function timeAgo(dateStr) {
  const date = parseUpstreamDate(dateStr);
  if (isNaN(date.getTime())) return null;
  const now = new Date();
  const diffMs = now - date;
  const diffMins = Math.floor(diffMs / 60000);
  const diffHours = Math.floor(diffMins / 60);
  const diffDays = Math.floor(diffHours / 24);
  if (diffMins < 1) return t("just_now");
  if (diffMins < 60) return t("minutes_ago", { n: diffMins });
  if (diffHours < 24) return t("hours_ago", { n: diffHours });
  return t("days_ago", { n: diffDays });
}

export function escapeHtml(str) {
  if (!str) return "";
  return String(str)
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

export function priceColor(price, minPrice, maxPrice) {
  if (minPrice === maxPrice) return "#f5a623";
  const v = (price - minPrice) / (maxPrice - minPrice);
  if (v < 0.5) {
    const r = Math.round(62 + (245 - 62) * v * 2);
    const g = Math.round(207 + (166 - 207) * v * 2);
    const b = Math.round(142 + (35 - 142) * v * 2);
    return `rgb(${r},${g},${b})`;
  } else {
    const tt = (v - 0.5) * 2;
    const r = Math.round(245 + (232 - 245) * tt);
    const g = Math.round(166 + (67 - 166) * tt);
    const b = Math.round(35 + (26 - 35) * tt);
    return `rgb(${r},${g},${b})`;
  }
}

export function getDistanceKm(from, to) {
  return L.latLng(from).distanceTo(to) / 1000;
}

export function latestInsertDate(fuels, initial = null) {
  let latest = initial;
  for (const { insertDate } of fuels || []) {
    if (insertDate && (!latest || insertDate > latest)) latest = insertDate;
  }
  return latest;
}
