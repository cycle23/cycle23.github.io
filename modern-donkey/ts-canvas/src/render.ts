import { isReady, type GameAssets } from "./assets.js";
import { GROUND_Y, WORLD_H, WORLD_W } from "./constants.js";
import { pinkiePos } from "./state.js";
import type { GameState, Vec2 } from "./types.js";

export interface RenderSnapshot {
  pinkie: Vec2;
  hater: Vec2;
  coin: Vec2;
  groundOffset: number;
}

export function captureSnapshot(state: GameState): RenderSnapshot {
  return {
    pinkie: pinkiePos(state.pinkie),
    hater: { x: state.hater.x, y: state.hater.y },
    coin: { x: state.coin.x, y: state.coin.y },
    groundOffset: state.groundOffset,
  };
}

function lerpSnap(prev: number, curr: number, alpha: number): number {
  return Math.abs(curr - prev) > 400 ? curr : prev + (curr - prev) * alpha;
}

export function draw(
  ctx: CanvasRenderingContext2D,
  state: GameState,
  assets: GameAssets,
  prev: RenderSnapshot,
  alpha: number,
  timeSec: number
): void {
  const groundOffset = lerpSnap(prev.groundOffset, state.groundOffset, alpha);
  const coinX = lerpSnap(prev.coin.x, state.coin.x, alpha);
  const coinY = lerpSnap(prev.coin.y, state.coin.y, alpha);
  const haterX = lerpSnap(prev.hater.x, state.hater.x, alpha);
  const haterY = lerpSnap(prev.hater.y, state.hater.y, alpha);
  const currPinkie = pinkiePos(state.pinkie);
  const px = lerpSnap(prev.pinkie.x, currPinkie.x, alpha);
  const py = lerpSnap(prev.pinkie.y, currPinkie.y, alpha);

  drawBackground(ctx, groundOffset, assets);
  drawCoin(ctx, coinX, coinY, state.coin.points, assets);
  drawHater(ctx, haterX, haterY, state.hater.factor, assets);
  drawPinkie(ctx, px, py, state, assets, timeSec);
  drawHud(ctx, state);
  drawOverlay(ctx, state, assets);
}

function drawCover(ctx: CanvasRenderingContext2D, img: HTMLImageElement): void {
  const scale = Math.max(WORLD_W / img.naturalWidth, WORLD_H / img.naturalHeight);
  const w = img.naturalWidth * scale;
  const h = img.naturalHeight * scale;
  ctx.drawImage(img, (WORLD_W - w) / 2, (WORLD_H - h) / 2, w, h);
}

function drawTiled(ctx: CanvasRenderingContext2D, img: HTMLImageElement, offset: number, y: number, h: number): void {
  const tileW = (img.naturalWidth / img.naturalHeight) * h;
  const shift = ((offset % tileW) + tileW) % tileW;
  for (let x = -shift; x < WORLD_W + tileW; x += tileW) {
    ctx.drawImage(img, x, y, tileW, h);
  }
}

function drawBackground(ctx: CanvasRenderingContext2D, groundOffset: number, assets: GameAssets): void {
  const sky = ctx.createLinearGradient(0, 0, 0, WORLD_H);
  sky.addColorStop(0, "#1d2547");
  sky.addColorStop(1, "#323d6b");
  ctx.fillStyle = sky;
  ctx.fillRect(0, 0, WORLD_W, WORLD_H);

  if (isReady(assets.clouds)) {
    drawCover(ctx, assets.clouds);
  }
  if (isReady(assets.map)) {
    const mapH = 256;
    drawTiled(ctx, assets.map, groundOffset, WORLD_H - mapH, mapH);
    return;
  }

  ctx.fillStyle = "#2c8c58";
  ctx.fillRect(0, GROUND_Y, WORLD_W, WORLD_H - GROUND_Y);
  ctx.fillStyle = "#216e45";
  const stripeShift = groundOffset % 80;
  for (let x = -stripeShift; x < WORLD_W + 80; x += 80) {
    ctx.fillRect(x, GROUND_Y, 40, 14);
  }
}

function drawLabel(
  ctx: CanvasRenderingContext2D,
  text: string,
  x: number,
  y: number,
  color: string,
  size = 20
): void {
  ctx.fillStyle = color;
  ctx.font = `bold ${size}px system-ui`;
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillText(text, x, y);
}

function drawCoin(ctx: CanvasRenderingContext2D, x: number, y: number, points: number, assets: GameAssets): void {
  if (isReady(assets.coin)) {
    ctx.drawImage(assets.coin, x - 36, y - 36, 72, 72);
    drawLabel(ctx, String(points), x, y + 46, "#ffd166", 18);
    return;
  }
  ctx.fillStyle = "#ffd166";
  ctx.beginPath();
  ctx.arc(x, y, 28, 0, Math.PI * 2);
  ctx.fill();
  drawLabel(ctx, String(points), x, y, "#5c4300", 20);
}

function drawHater(ctx: CanvasRenderingContext2D, x: number, y: number, factor: number, assets: GameAssets): void {
  if (isReady(assets.hater)) {
    ctx.drawImage(assets.hater, x - 48, y - 44, 96, 88);
    drawLabel(ctx, String(factor), x, y + 52, "#ffffff", 20);
    return;
  }
  ctx.fillStyle = "#ef476f";
  ctx.fillRect(x - 42, y - 36, 84, 72);
  drawLabel(ctx, String(factor), x, y, "#ffffff", 22);
}

const DASH_FRAMES = 3;
const DASH_FRAME_SEC = 0.13;

function drawPinkie(
  ctx: CanvasRenderingContext2D,
  px: number,
  py: number,
  state: GameState,
  assets: GameAssets,
  timeSec: number
): void {
  if (state.phase.kind === "hit" && isReady(assets.pinkieOops)) {
    ctx.drawImage(assets.pinkieOops, px - 48, py - 48, 96, 96);
    drawLabel(ctx, String(state.seconds), px, py - 56, "#f4f6fb", 18);
    return;
  }
  if (state.pinkie.y < 0 && isReady(assets.pinkieJump)) {
    ctx.drawImage(assets.pinkieJump, px - 48, py - 48, 96, 96);
    drawLabel(ctx, String(state.seconds), px, py - 56, "#f4f6fb", 18);
    return;
  }
  if (isReady(assets.pinkieDashSheet)) {
    const frameW = assets.pinkieDashSheet.naturalWidth / DASH_FRAMES;
    const frameH = assets.pinkieDashSheet.naturalHeight;
    const frame = Math.floor(timeSec / DASH_FRAME_SEC) % DASH_FRAMES;
    ctx.drawImage(assets.pinkieDashSheet, frame * frameW, 0, frameW, frameH, px - 48, py - 48, 96, 96);
    drawLabel(ctx, String(state.seconds), px, py - 56, "#f4f6fb", 18);
    return;
  }
  ctx.fillStyle = state.phase.kind === "hit" ? "#ff99aa" : "#ff66b3";
  ctx.fillRect(px - 36, py - 36, 72, 72);
  drawLabel(ctx, String(state.seconds), px, py, "#1b1426", 20);
}

function drawHud(ctx: CanvasRenderingContext2D, state: GameState): void {
  ctx.fillStyle = "#f4f6fb";
  ctx.font = "600 22px system-ui";
  ctx.textAlign = "left";
  ctx.textBaseline = "alphabetic";
  ctx.fillText(
    `Score: ${state.score}   High: ${state.highScore}   Level: ${state.level}   Lives: ${state.lives}   Factor: ${state.hater.factor}`,
    28,
    40
  );
}

function overlayMessage(state: GameState): { title: string; subtitle?: string } | null {
  switch (state.phase.kind) {
    case "playing":
      return null;
    case "title":
      return {
        title: "Refactor Donkey (TS + Canvas)",
        subtitle: "Press Space / ArrowUp or Click to Play",
      };
    case "level_clear":
      return { title: `Level ${state.level} Clear!` };
    case "hit":
      return { title: "Ouch!" };
    case "game_over":
      return {
        title: `Game Over — Score ${state.score}`,
        subtitle: "Press Space / ArrowUp or Click to Play",
      };
  }
}

function drawOverlay(ctx: CanvasRenderingContext2D, state: GameState, assets: GameAssets): void {
  const message = overlayMessage(state);
  if (!message) return;

  ctx.fillStyle = "rgba(15, 18, 32, 0.55)";
  ctx.fillRect(0, 0, WORLD_W, WORLD_H);

  let titleY = WORLD_H / 2 - 20;
  if (state.phase.kind === "title" && isReady(assets.logo)) {
    const logoW = 360;
    const logoH = (assets.logo.naturalHeight / assets.logo.naturalWidth) * logoW;
    ctx.drawImage(assets.logo, WORLD_W / 2 - logoW / 2, 110, logoW, logoH);
    titleY = 110 + logoH + 56;
  }

  drawLabel(ctx, message.title, WORLD_W / 2, titleY, "#ffffff", 48);

  if (message.subtitle) {
    ctx.fillStyle = "#d0d7f5";
    ctx.font = "24px system-ui";
    ctx.textAlign = "center";
    ctx.fillText(message.subtitle, WORLD_W / 2, titleY + 52);
  }
}
