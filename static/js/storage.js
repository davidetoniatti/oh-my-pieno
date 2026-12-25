// Browsers can block localStorage (privacy settings) or refuse writes (quota).
// Preferences are then kept only for the current visit.
export function readStorage(key) {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

export function writeStorage(key, value) {
  try {
    localStorage.setItem(key, value);
  } catch (e) {
    console.warn(`Could not store "${key}":`, e);
  }
}
