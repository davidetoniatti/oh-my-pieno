const CACHE_TTL_MS = 5 * 60 * 1000;
const SEARCH_CACHE_SIZE = 20;
const DETAILS_CACHE_SIZE = 100;

class TTLCache {
  constructor(maxSize) {
    this.cache = new Map();
    this.maxSize = maxSize;
  }

  get(key) {
    const entry = this.cache.get(key);
    if (!entry) return undefined;

    this.cache.delete(key);
    if (Date.now() > entry.expiresAt) return undefined;

    this.cache.set(key, entry);
    return entry.value;
  }

  set(key, value) {
    if (this.cache.has(key)) {
      this.cache.delete(key);
    } else if (this.cache.size >= this.maxSize) {
      const oldestKey = this.cache.keys().next().value;
      this.cache.delete(oldestKey);
    }

    this.cache.set(key, {
      value,
      expiresAt: Date.now() + CACHE_TTL_MS,
    });
  }
}

async function getJSON(url, options) {
  const res = await fetch(url, options);
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  return res.json();
}

// Cached requests where only the latest one matters: a new one aborts the one
// in flight, even when it is itself served from cache. Otherwise a stale
// response could land later and overwrite what the user asked for.
class LatestRequest {
  constructor(cacheSize) {
    this.cache = new TTLCache(cacheSize);
    this.active = null;
  }

  cancel() {
    this.active?.controller.abort();
    this.active = null;
  }

  load(key, url) {
    if (this.active?.key === key) return this.active.promise;
    this.cancel();

    const cached = this.cache.get(key);
    if (cached) return Promise.resolve(cached);

    const request = { key, controller: new AbortController() };
    request.promise = getJSON(url, { signal: request.controller.signal })
      .then((data) => {
        this.cache.set(key, data);
        return data;
      })
      .finally(() => {
        if (this.active === request) this.active = null;
      });
    this.active = request;
    return request.promise;
  }
}

const searches = new LatestRequest(SEARCH_CACHE_SIZE);
const details = new LatestRequest(DETAILS_CACHE_SIZE);

export function searchStations(lat, lng, radius, fuelId) {
  // Quantize coordinates to improve cache hits.
  const qLat = Math.round(lat * 10000) / 10000;
  const qLng = Math.round(lng * 10000) / 10000;
  return searches.load(
    `${qLat}:${qLng}:${radius}:${fuelId}`,
    `/api/search?lat=${lat}&lng=${lng}&radius=${radius}&fuel=${fuelId}`,
  );
}

export function fetchStationDetails(id) {
  return details.load(id, `/api/station?id=${id}`);
}

export function cancelStationDetails() {
  details.cancel();
}

export function geocodeAddress(query, lang, signal) {
  return getJSON(`/api/geocode?q=${encodeURIComponent(query)}`, {
    headers: { "Accept-Language": lang },
    signal,
  });
}
