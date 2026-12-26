import { HIGH_SCORE_KEY } from "./constants.js";

export function loadHighScore(): number {
  const raw = Number(localStorage.getItem(HIGH_SCORE_KEY) ?? "0");
  return Number.isFinite(raw) && raw > 0 ? raw : 0;
}

export function saveHighScore(score: number): void {
  if (score > loadHighScore()) {
    localStorage.setItem(HIGH_SCORE_KEY, String(score));
  }
}
