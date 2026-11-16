export function trackEdge(pixels, width, height, [left, right]) {
  const span = right.x - left.x;
  if (span < 40) return null;

  const samples = [];
  for (let i = 1; i <= 15; i++) {
    const t = i / 16;
    const x = Math.round(left.x + t * span);
    const expected = Math.round(left.y + t * (right.y - left.y));
    const luminance = (y) => {
      const offset = 4 * (y * width + x);
      return (pixels[offset] + 2 * pixels[offset + 1] + pixels[offset + 2]) / 4;
    };
    let best = null;
    for (let y = Math.max(2, expected - 24); y <= Math.min(height - 3, expected + 24); y++) {
      const contrast = Math.abs(luminance(y + 1) - luminance(y - 1));
      const score = contrast - Math.abs(y - expected) * 0.8;
      if (contrast >= 26 && (!best || score > best.score)) best = { x, y, score };
    }
    if (best) samples.push(best);
  }

  let best = null;
  for (const a of samples) {
    for (const b of samples) {
      if (b.x - a.x < span / 2) continue;
      const slope = (b.y - a.y) / (b.x - a.x);
      const at = (x) => a.y + slope * (x - a.x);
      const inliers = samples.filter(({ x, y }) => Math.abs(y - at(x)) <= 2);
      if (!best || inliers.length > best.count) {
        best = { count: inliers.length, slope, points: [{ x: left.x, y: at(left.x) }, { x: right.x, y: at(right.x) }] };
      }
    }
  }
  return best?.count >= 11 ? best : null;
}

export function createVisualLevel(video, announce) {
  const canvas = document.createElement('canvas');
  canvas.style.cssText = 'display:block;width:100%;height:auto;cursor:crosshair';
  canvas.setAttribute('aria-label', 'Marcá los extremos de la referencia y del borde superior del espejo');
  const context = canvas.getContext('2d', { willReadFrequently: true });
  let points = [];
  let stable = 0;
  let lastNotice = '';
  let timer;

  const drawLine = (pair, color) => {
    context.strokeStyle = color;
    context.lineWidth = 2;
    context.beginPath();
    context.moveTo(pair[0].x, pair[0].y);
    context.lineTo(pair[1].x, pair[1].y);
    context.stroke();
  };

  const tick = () => {
    if (!canvas.isConnected || video.readyState < 2 || !video.videoWidth) return;
    canvas.width = 640;
    canvas.height = Math.round(640 * video.videoHeight / video.videoWidth);
    context.setTransform(-1, 0, 0, 1, canvas.width, 0);
    context.drawImage(video, 0, 0, canvas.width, canvas.height);
    context.resetTransform();

    const status = document.getElementById('visual-level-status');
    if (points.length < 4) {
      status.textContent = points.length < 2
        ? 'Con la cámara fija, marcá dos puntos de una línea nivelada en la pared.'
        : 'Marcá dos puntos del borde superior del espejo.';
      for (const point of points) {
        context.fillStyle = '#58a6ff';
        context.fillRect(point.x - 3, point.y - 3, 6, 6);
      }
      return;
    }

    const pixels = context.getImageData(0, 0, canvas.width, canvas.height).data;
    const reference = trackEdge(pixels, canvas.width, canvas.height, points.slice(0, 2));
    const mirror = trackEdge(pixels, canvas.width, canvas.height, points.slice(2));
    if (reference) drawLine(reference.points, '#58a6ff');
    if (mirror) drawLine(mirror.points, '#f2cc60');
    if (!reference || !mirror || reference.points.some((point, i) => Math.abs(point.y - points[i].y) > 5)) {
      stable = 0;
      status.textContent = 'Mostrá ambos bordes. Si moviste la cámara, volvé a calibrar.';
      return;
    }

    const angle = (Math.atan(mirror.slope) - Math.atan(reference.slope)) * 180 / Math.PI;
    const notice = Math.abs(angle) <= 1 ? 'Ahí quedó nivelado.'
      : angle > 0 ? 'Levantá un poco la esquina derecha en la imagen.'
      : 'Levantá un poco la esquina izquierda en la imagen.';
    stable = Math.abs(angle) <= 1 ? stable + 1 : 0;
    status.textContent = `Desvío: ${Math.abs(angle).toFixed(1)}°. ${stable < 4 && Math.abs(angle) <= 1 ? 'Verificando…' : notice}`;
    if ((Math.abs(angle) > 1.5 || stable >= 4) && notice !== lastNotice) {
      lastNotice = notice;
      announce(notice);
    }
  };

  canvas.addEventListener('click', (event) => {
    if (points.length >= 4) return;
    const rect = canvas.getBoundingClientRect();
    const point = {
      x: (event.clientX - rect.left) * canvas.width / rect.width,
      y: (event.clientY - rect.top) * canvas.height / rect.height,
    };
    if (points.length % 2 === 1) {
      if (Math.abs(point.x - points.at(-1).x) < 40) return;
      const first = points.pop();
      points.push(...[first, point].sort((a, b) => a.x - b.x));
    } else {
      points.push(point);
    }
    tick();
  });
  return {
    canvas,
    start() {
      if (!timer) timer = setInterval(tick, 250);
    },
    reset() {
      points = [];
      stable = 0;
      lastNotice = '';
      tick();
    },
    stop() {
      clearInterval(timer);
      timer = null;
      this.reset();
    },
  };
}
