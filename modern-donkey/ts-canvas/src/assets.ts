export interface GameAssets {
  clouds: HTMLImageElement;
  map: HTMLImageElement;
  logo: HTMLImageElement;
  coin: HTMLImageElement;
  hater: HTMLImageElement;
  pinkieDash: HTMLImageElement;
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
    clouds: loadImage("/images/clouds.png"),
    map: loadImage("/images/map.png"),
    logo: loadImage("/images/logo.png"),
    coin: loadImage("/animations/coin.gif"),
    hater: loadImage("/animations/trollface.gif"),
    pinkieDash: loadImage("/animations/pie-dash.gif"),
    pinkieJump: loadImage("/animations/pie-jump.gif"),
    pinkieOops: loadImage("/animations/pie-oops.gif"),
  };
}
