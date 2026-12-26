import type { GameEvent } from "./types.js";

function makeSound(src: string, volume = 1, loop = false): HTMLAudioElement {
  const audio = new Audio(src);
  audio.preload = "auto";
  audio.volume = volume;
  audio.loop = loop;
  return audio;
}

export class GameAudio {
  private readonly music = makeSound("/assets/audio/coldwet.ogg", 0.25, true);
  private readonly coin = makeSound("/assets/audio/coin.ogg", 0.7);
  private readonly jump = makeSound("/assets/audio/jump.ogg", 0.7);
  private readonly gameover = makeSound("/assets/audio/gameover.ogg", 0.8);
  private muted = false;

  isMuted(): boolean {
    return this.muted;
  }

  toggleMute(): void {
    this.muted = !this.muted;
    this.music.volume = this.muted ? 0 : 0.25;
  }

  playMusic(): void {
    this.music.volume = this.muted ? 0 : 0.25;
    if (this.music.paused) {
      void this.music.play().catch(() => {});
    }
  }

  stopMusic(): void {
    this.music.pause();
    this.music.currentTime = 0;
  }

  playEvents(events: GameEvent[]): void {
    if (this.muted) return;
    for (const event of events) {
      switch (event) {
        case "jump":
        case "level_clear":
          this.restart(this.jump);
          break;
        case "coin":
          this.restart(this.coin);
          break;
        case "hit":
          this.restart(this.gameover);
          break;
      }
    }
  }

  private restart(sound: HTMLAudioElement): void {
    sound.currentTime = 0;
    void sound.play().catch(() => {});
  }
}
