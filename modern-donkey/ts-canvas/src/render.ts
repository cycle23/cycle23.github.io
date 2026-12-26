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
  muted: boolean
): void {
  const groundOffset = lerpSnap(prev.groundOffset, state.groundOffset, alpha);
  const coinX = lerpSnap(prev.coin.x, state.coin.x, alpha);
  const coinY = lerpSnap(prev.coin.y, state.coin.y, alpha);
  const haterX = lerpSnap(prev.hater.x, state.hater.x, alpha);
  const haterY = lerpSnap(prev.hater.y, state.hater.y, alpha);
  const currPinkie = pinkiePos(state.pinkie);
  const px = lerpSnap(prev.pinkie.x, currPinkie.x, alpha);
  const py = lerpSnap(prev.pinkie.y, currPinkie.y, alpha);
  const shake = shakeOffset(state.shakeTicks);

  ctx.save();
  ctx.translate(shake.x, shake.y);
  drawBackground(ctx, groundOffset, assets);
  drawCoin(ctx, coinX, coinY, state.coin.points, assets);
  drawHater(ctx, haterX, haterY, state.hater.factor, assets);
  drawPinkie(ctx, px, py, groundOffset, state, assets);
  ctx.restore();

  drawHud(ctx, state, muted);
  drawOverlay(ctx, state, assets);
}

function shakeOffset(shakeTicks: number): Vec2 {
  if (shakeTicks <= 0) return { x: 0, y: 0 };
  const mag = shakeTicks * 0.7;
  return shakeTicks % 2 === 0 ? { x: mag, y: -mag * 0.5 } : { x: -mag, y: mag * 0.5 };
}

function drawTiled(ctx: CanvasRenderingContext2D, img: HTMLImageElement, offset: number, y: number): void {
  const tileW = img.naturalWidth;
  const shift = ((offset % tileW) + tileW) % tileW;
  for (let x = -shift; x < WORLD_W + tileW; x += tileW) {
    ctx.drawImage(img, x, y);
  }
}

function drawBackground(ctx: CanvasRenderingContext2D, groundOffset: number, assets: GameAssets): void {
  const sky = ctx.createLinearGradient(0, 0, 0, WORLD_H);
  sky.addColorStop(0, "#1d2547");
  sky.addColorStop(1, "#323d6b");
  ctx.fillStyle = sky;
  ctx.fillRect(0, 0, WORLD_W, WORLD_H);

  if (isReady(assets.clouds)) {
    ctx.drawImage(assets.clouds, 0, 0);
  }
  if (isReady(assets.map)) {
    drawTiled(ctx, assets.map, groundOffset, WORLD_H - assets.map.naturalHeight);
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
    ctx.drawImage(assets.coin, x - 36, y - 36);
    drawLabel(ctx, String(points), x, y + 48, "#ffd166", 18);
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
    ctx.drawImage(assets.hater, x - 48, y - 36);
    drawLabel(ctx, String(factor), x, y + 48, "#ffffff", 20);
    return;
  }
  ctx.fillStyle = "#ef476f";
  ctx.fillRect(x - 42, y - 36, 84, 72);
  drawLabel(ctx, String(factor), x, y, "#ffffff", 22);
}

const DASH_FRAMES = 3;
const DASH_FRAME_W = 106;
const DASH_FRAME_H = 96;
const DASH_STRIDE_PX = 31; // 240 px/s base / 31 px ~= 7.7 fps; scales with run speed.

function drawPinkie(
  ctx: CanvasRenderingContext2D,
  px: number,
  py: number,
  groundOffset: number,
  state: GameState,
  assets: GameAssets
): void {
  ctx.save();
  ctx.translate(px, py + 48);
  ctx.scale(state.pinkie.scaleX, state.pinkie.scaleY);
  ctx.translate(-px, -(py + 48));

  if (state.phase.kind === "hit" && isReady(assets.pinkieOops)) {
    ctx.drawImage(assets.pinkieOops, px - 53, py - 48);
  } else if (state.pinkie.y < 0 && isReady(assets.pinkieJump)) {
    ctx.drawImage(assets.pinkieJump, px - 53, py - 48);
  } else if (isReady(assets.pinkieDashSheet)) {
    const frame = ((Math.floor(groundOffset / DASH_STRIDE_PX) % DASH_FRAMES) + DASH_FRAMES) % DASH_FRAMES;
    ctx.drawImage(
      assets.pinkieDashSheet,
      frame * DASH_FRAME_W,
      0,
      DASH_FRAME_W,
      DASH_FRAME_H,
      px - 53,
      py - 48,
      DASH_FRAME_W,
      DASH_FRAME_H
    );
  } else {
    ctx.fillStyle = state.phase.kind === "hit" ? "#ff99aa" : "#ff66b3";
    ctx.fillRect(px - 36, py - 36, 72, 72);
  }
  ctx.restore();
  drawLabel(ctx, String(state.seconds), px, py - 58, "#f4f6fb", 18);
}

function drawHud(ctx: CanvasRenderingContext2D, state: GameState, muted: boolean): void {
  ctx.fillStyle = "#f4f6fb";
  ctx.font = "600 22px system-ui";
  ctx.textAlign = "left";
  ctx.textBaseline = "alphabetic";
  const audioState = muted ? "Audio: Muted [M]" : "Audio: On [M]";
  ctx.fillText(
    `Score: ${state.score}   High: ${state.highScore}   Level: ${state.level}   Lives: ${state.lives}   Factor: ${state.hater.factor}   ${audioState}`,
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
    ctx.drawImage(assets.logo, (WORLD_W - assets.logo.naturalWidth) / 2, 90);
    titleY = 90 + assets.logo.naturalHeight + 56;
  }

  drawLabel(ctx, message.title, WORLD_W / 2, titleY, "#ffffff", 48);

  if (message.subtitle) {
    ctx.fillStyle = "#d0d7f5";
    ctx.font = "24px system-ui";
    ctx.textAlign = "center";
    ctx.fillText(message.subtitle, WORLD_W / 2, titleY + 52);
  }
}
