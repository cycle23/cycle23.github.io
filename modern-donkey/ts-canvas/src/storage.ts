import { HIGH_SCORE_KEY } from "./constants.js";

function getStorage(): Storage | null {
  return typeof globalThis.localStorage === "undefined" ? null : globalThis.localStorage;
}

export function loadHighScore(): number {
  const raw = Number(getStorage()?.getItem(HIGH_SCORE_KEY) ?? "0");
  return Number.isFinite(raw) && raw > 0 ? raw : 0;
}

export function saveHighScore(score: number): void {
  const storage = getStorage();
  if (!storage) return;
  if (score > loadHighScore()) {
    storage.setItem(HIGH_SCORE_KEY, String(score));
  }
}
