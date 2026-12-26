export interface GameAssets {
  clouds: HTMLImageElement;
  map: HTMLImageElement;
  logo: HTMLImageElement;
  coin: HTMLImageElement;
  hater: HTMLImageElement;
  pinkieDashSheet: HTMLImageElement;
  pinkieJump: HTMLImageElement;
  pinkieOops: HTMLImageElement;
}

function loadImage(src: string): HTMLImageElement {
  const img = new Image();
  img.src = src;
  return img;
}

export function isReady(img: HTMLImageElement): boolean {
  return img.complete && img.naturalWidth > 0;
}

export function loadAssets(): GameAssets {
  return {
    clouds: loadImage("/assets/clouds.png"),
    map: loadImage("/assets/map.png"),
    logo: loadImage("/assets/logo.png"),
    coin: loadImage("/assets/rooster.png"),
    hater: loadImage("/assets/goat.png"),
    pinkieDashSheet: loadImage("/assets/donkey-dash.png"),
    pinkieJump: loadImage("/assets/donkey-jump.png"),
    pinkieOops: loadImage("/assets/donkey-oops.png"),
  };
}
