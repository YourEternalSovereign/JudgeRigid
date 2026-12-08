const vertexSource = `#version 300 es
out vec2 uv;
void main() {
  vec2 corner = vec2((gl_VertexID << 1) & 2, gl_VertexID & 2);
  uv = corner;
  gl_Position = vec4(corner * 2.0 - 1.0, 0.0, 1.0);
}`

const fragmentSource = `#version 300 es
precision highp float;
in vec2 uv;
uniform float time;
uniform vec3 pointer;
uniform vec4 cover;
uniform float screenAspect;
uniform sampler2D paper;
out vec4 pixel;

const float TAU = 6.28318530718;
const float PAPER_ASPECT = 1672.0 / 941.0;

float ridge(float distance, float width) {
  return 1.0 - smoothstep(0.0, width + fwidth(distance), abs(distance));
}

float bell(float value) {
  return exp(-value * value);
}

float windowLight(vec2 p, vec2 center, vec2 radius, float beat, float offset) {
  vec2 q = (p - center) / radius;
  float arch = length(vec2(q.x, max(0.0, (q.y - 0.53) / 0.47)));
  float aperture = 1.0 - smoothstep(0.88, 1.04, max(arch, -q.y));
  float occupied = smoothstep(-0.36, 0.49, sin(beat + offset));
  return aperture * mix(0.86, 0.66, clamp(q.y, 0.0, 1.0)) * occupied;
}

vec4 over(vec4 scene, vec3 light, float strength) {
  return vec4(light * strength, strength) + scene * (1.0 - strength);
}

vec2 branchTurn(vec2 p, vec2 pivot, float angle) {
  vec2 aspect = vec2(PAPER_ASPECT, 1.0);
  vec2 q = (p - pivot) * aspect;
  float s = sin(angle), c = cos(angle);
  return (vec2(c * q.x - s * q.y, s * q.x + c * q.y) - q) / aspect;
}

float steam(vec2 p, vec2 chimney, float beat, float offset) {
  vec2 delta = p - chimney;
  float height = max(0.0, delta.y);
  float drift = height * (0.36 + 4.5 * height + 0.19 * sin(beat * 2.0 + height * 40.0 + offset));
  float spread = 0.0021 + height * 0.16;
  float plume = bell((delta.x - drift) / spread);
  float puff = 0.73 + 0.27 * sin(height * 228.0 - beat * 5.0 + offset);
  float outlet = bell((delta.x - height * 0.29) / (0.0018 + height * 0.09)) * (1.0 - smoothstep(0.006, 0.028, height));
  return max(plume * puff * (1.0 - smoothstep(0.025, 0.081, height)), outlet * 0.85) * smoothstep(-0.0008, 0.002, delta.y);
}

float walkX(float y) {
  return 0.524 + 0.104 * bell((y - 0.070) / 0.056) - 0.020 * bell((y - 0.143) / 0.032);
}

float luminance(vec3 ink) {
  return dot(ink, vec3(0.2126, 0.7152, 0.0722));
}

vec4 generator(vec4 detail, vec2 p, float beat) {
  vec2 rotor = (p - vec2(0.4355, 0.1905)) / vec2(0.0074, 0.022);
  float radius = length(rotor);
  float angle = atan(rotor.y, rotor.x + 0.00001);
  float disc = smoothstep(0.13, 0.26, radius) * (1.0 - smoothstep(0.85, 1.0, radius));
  float blades = bell(cos(angle * 2.5 - beat * 10.0) * 2.4);
  detail = over(detail, vec3(0.31, 0.43, 0.48), disc * (1.0 - blades) * 0.42);
  detail = over(detail, vec3(0.90, 0.87, 0.73), disc * blades * 0.65);

  vec2 shell = (p - vec2(0.455, 0.185)) / vec2(0.017, 0.014);
  float casing = 1.0 - smoothstep(0.66, 1.0, length(shell));
  float gleam = bell((shell.x - sin(beat * 3.0) * 0.93) * 4.6) * bell((shell.y - 0.24) * 2.6);
  detail = over(detail, vec3(0.90, 0.80, 0.59), casing * gleam * 0.48);

  float status = bell(length((p - vec2(0.4215, 0.182)) * vec2(840.0, 470.0)));
  return over(detail, vec3(1.0, 0.72, 0.43), status * (0.45 + 0.37 * sin(beat * 4.0)));
}

vec4 campusDetail(vec2 p, vec3 ink, float beat) {
  vec4 detail = vec4(0.0);
  if (p.x < 0.32 && p.y > 0.13 && p.y < 0.34) {
    vec2 windowSize = vec2(0.008, 0.033);
    float lamps = windowLight(p, vec2(0.069, 0.276), windowSize, beat, 0.9);
    lamps += windowLight(p, vec2(0.100, 0.270), windowSize, beat, 1.4);
    lamps += windowLight(p, vec2(0.181, 0.255), windowSize * 0.83, beat, 2.6);
    lamps += windowLight(p, vec2(0.209, 0.249), windowSize * 0.83, beat, 3.4);
    lamps += windowLight(p, vec2(0.266, 0.236), windowSize * 0.76, beat, 4.5);
    lamps += windowLight(p, vec2(0.304, 0.227), windowSize * 0.76, beat, 5.4);
    vec3 litGlass = min(vec3(1.0), ink * vec3(1.31, 1.11, 0.88) + vec3(0.23, 0.138, 0.042));
    detail = over(detail, litGlass, min(0.81, lamps) * smoothstep(0.28, 0.63, luminance(ink)));
  }
  if (p.x > 0.410 && p.x < 0.477 && p.y > 0.158 && p.y < 0.222) {
    detail = generator(detail, p, beat);
  }
  if (p.x > 0.365 && p.x < 0.49 && p.y > 0.374 && p.y < 0.50) {
    float vapor = steam(p, vec2(0.377, 0.380), beat, 0.4) * 0.33;
    vapor += steam(p, vec2(0.3877, 0.384), beat, 2.1) * 0.54;
    vapor += steam(p, vec2(0.3957, 0.3764), beat, 3.4) * 0.22;
    detail = over(detail, vec3(0.44, 0.50, 0.54), min(0.49, vapor));
  }
  return detail;
}

vec3 litPaper(vec2 p, float beat) {
  vec3 ink = texture(paper, p).rgb;
  vec4 detail = campusDetail(p, ink, beat);
  return detail.rgb + ink * (1.0 - detail.a);
}

void main() {
  vec2 p = uv * cover.xy + cover.zw;
  float cycle = fract(time / 16.0);
  float beat = cycle * TAU;

  float canopyDistance = length((p - vec2(0.12, 0.93)) / vec2(0.31, 0.20));
  float canopy = (1.0 - smoothstep(0.63, 1.0, canopyDistance)) * smoothstep(0.026, 0.13, p.x);
  float sideLeaves = (1.0 - smoothstep(0.54, 1.0, length((p - vec2(0.045, 0.765)) / vec2(0.10, 0.082)))) * smoothstep(0.009, 0.047, p.x);
  float treetops = 1.0 - smoothstep(0.60, 1.0, length((p - vec2(0.75, 0.251)) / vec2(0.093, 0.106)));
  treetops *= smoothstep(0.148, 0.213, p.y);
  float edgeTree = (1.0 - smoothstep(0.62, 1.0, length((p - vec2(0.994, 0.314)) / vec2(0.10, 0.12)))) * smoothstep(0.194, 0.266, p.y);
  float windAngle = 0.016 * sin(beat * 3.0) + 0.007 * sin(beat * 5.0 + 0.3);
  vec2 wind = canopy * branchTurn(p, vec2(0.024, 0.853), windAngle);
  wind += sideLeaves * branchTurn(p, vec2(0.008, 0.801), 0.031 * sin(beat * 4.0 + 0.8));
  wind += treetops * branchTurn(p, vec2(0.749, 0.121), 0.031 * sin(beat * 3.0 - 0.8));
  wind += edgeTree * branchTurn(p, vec2(0.997, 0.133), 0.024 * sin(beat * 3.0 - 1.36));

  vec2 fromPointer = uv - 0.5 - pointer.xy;
  float glassDistance = length(fromPointer * vec2(screenAspect, 1.0));
  float glassArea = pointer.z * (1.0 - smoothstep(0.026, 0.155, glassDistance));
  vec2 refraction = fromPointer * cover.xy * glassArea * 0.105;
  vec2 sampleAt = p + wind - refraction;
  vec3 ink = texture(paper, sampleAt).rgb;
  vec4 detail = campusDetail(sampleAt, ink, beat);
  float region = clamp(1.55 * max(max(canopy, sideLeaves), max(treetops, edgeTree)), 0.0, 1.0);
  vec4 scene = detail + vec4(ink * region, region) * (1.0 - detail.a);
  if (glassArea > 0.015) {
    vec3 clear = detail.rgb + ink * (1.0 - detail.a);
    vec2 spread = vec2(0.0030, 0.0046) * glassArea;
    vec3 soft = clear * 0.24;
    soft += litPaper(sampleAt + vec2(spread.x, spread.y), beat) * 0.19;
    soft += litPaper(sampleAt - vec2(spread.x, spread.y), beat) * 0.19;
    soft += litPaper(sampleAt + vec2(spread.x, -spread.y), beat) * 0.19;
    soft += litPaper(sampleAt + vec2(-spread.x, spread.y), beat) * 0.19;
    scene = over(scene, mix(clear, mix(soft, vec3(1.0, 0.990, 0.965), 0.13), glassArea), glassArea);
  }

  vec2 air = vec2(p.x * 14.0 + 0.13 * sin(beat * 2.0), p.y * 9.0 - cycle * 2.0);
  vec2 cell = floor(air);
  cell.y = mod(cell.y, 2.0);
  float seed = fract(sin(dot(cell, vec2(43.31, 87.23))) * 1347.2);
  vec2 mote = fract(air) - vec2(0.18 + 0.57 * seed, 0.55);
  float dust = bell(length(mote) * 24.0) * smoothstep(0.68, 0.95, seed) * smoothstep(0.08, 0.23, p.y) * (1.0 - smoothstep(0.36, 0.56, p.y));
  scene = over(scene, vec3(1.0, 0.87, 0.59), dust * 0.78);

  // The walk and the overhead cable follow their positions in the source drawing.
  float walkDistance = p.x - walkX(p.y);
  float walkFade = 1.0 - smoothstep(0.092, 0.142, p.y);
  float walkWidth = mix(0.015, 0.004, smoothstep(0.0, 0.142, p.y));
  float traveler = fract(cycle * 3.0 + 0.21) * 0.30 - 0.080;
  float walkPulse = bell((p.y - traveler) * 38.0);
  float walkTrace = ridge(walkDistance, 0.0015) + ridge(walkDistance - walkWidth, 0.0010) * 0.55;
  float walkLight = walkFade * (walkTrace * (0.075 + 0.53 * walkPulse) + bell(walkDistance * 65.0) * walkPulse * 0.15);

  float span = (p.x - 0.864) / 0.087;
  float cableY = 0.444 + 0.058 * span - 0.063 * span * (1.0 - span);
  float cableDistance = p.y - cableY;
  float cableFade = smoothstep(-0.015, 0.055, span) * (1.0 - smoothstep(0.945, 1.015, span));
  float aerial = fract(cycle * 2.0 + 0.34) * 1.5 - 0.25;
  float cablePulse = bell((span - aerial) * 9.0);
  float cableLight = cableFade * cablePulse * (ridge(cableDistance, 0.0015) * 0.62 + bell(cableDistance * 90.0) * 0.18);

  float warmLight = walkFade * ridge(walkDistance, 0.0040) * bell((p.y - traveler) * 62.0);
  vec3 color = mix(vec3(0.19, 0.55, 0.72), vec3(0.92, 0.70, 0.39), warmLight * 0.75);
  scene = over(scene, color, min(0.8, walkLight + cableLight));
  float glassRim = bell((glassDistance - 0.103) * 42.0) * max(0.0, fromPointer.y * 4.0 - fromPointer.x);
  scene = over(scene, vec3(1.0, 0.99, 0.96), glassRim * pointer.z * 0.21);
  pixel = scene;
}`

function compile(gl: WebGL2RenderingContext, type: number, source: string) {
  const shader = gl.createShader(type)
  if (!shader) return null
  gl.shaderSource(shader, source)
  gl.compileShader(shader)
  return shader
}

export function startAccountScene(canvas: HTMLCanvasElement, illustration: HTMLImageElement) {
  const context = canvas.getContext('webgl2', {
    alpha: true, antialias: false, depth: false, stencil: false,
    premultipliedAlpha: true, powerPreference: 'low-power',
  })
  if (!context) return
  const gl = context
  const vertex = compile(gl, gl.VERTEX_SHADER, vertexSource)
  const fragment = compile(gl, gl.FRAGMENT_SHADER, fragmentSource)
  const program = gl.createProgram()
  if (vertex && fragment && program) {
    gl.attachShader(program, vertex)
    gl.attachShader(program, fragment)
    gl.linkProgram(program)
  }
  gl.deleteShader(vertex)
  gl.deleteShader(fragment)
  if (!program || !gl.getProgramParameter(program, gl.LINK_STATUS)) {
    gl.deleteProgram(program)
    gl.getExtension('WEBGL_lose_context')?.loseContext()
    return
  }
  gl.useProgram(program)
  const texture = gl.createTexture()
  if (!texture) {
    gl.deleteProgram(program)
    gl.getExtension('WEBGL_lose_context')?.loseContext()
    return
  }
  gl.bindTexture(gl.TEXTURE_2D, texture)
  gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, true)
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, illustration)
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR)
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE)
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE)
  gl.uniform1i(gl.getUniformLocation(program, 'paper'), 0)
  const time = gl.getUniformLocation(program, 'time')
  const pointer = gl.getUniformLocation(program, 'pointer')
  const cover = gl.getUniformLocation(program, 'cover')
  const screenAspect = gl.getUniformLocation(program, 'screenAspect')
  const wideFrameBudget = !matchMedia('(pointer: coarse)').matches && navigator.hardwareConcurrency > 4
  const interval = 1000 / (wideFrameBudget ? 60 : 30)
  let width = 1
  let height = 1
  let offsetX = 0
  let offsetY = 0
  let lens = 0
  let targetX = 0
  let targetY = 0
  let targetLens = 0
  let elapsed = 0
  let last = 0
  let animation = 0

  function resize() {
    width = Math.max(1, canvas.clientWidth)
    height = Math.max(1, canvas.clientHeight)
    const scale = Math.min(0.65, Math.sqrt(360_000 / (width * height)))
    canvas.width = Math.max(1, Math.floor(width * scale))
    canvas.height = Math.max(1, Math.floor(height * scale))
    const imageWidth = illustration.naturalWidth
    const imageHeight = illustration.naturalHeight
    const fit = Math.max(width / imageWidth, height / imageHeight)
    const scaleX = width / (imageWidth * fit)
    const scaleY = height / (imageHeight * fit)
    const [positionX, positionY] = getComputedStyle(illustration).objectPosition.split(' ').map(parseFloat)
    gl.uniform4f(cover, scaleX, scaleY, (1 - scaleX) * positionX / 100, (1 - scaleY) * (1 - positionY / 100))
    gl.uniform1f(screenAspect, width / height)
  }
  function move(event: PointerEvent) {
    if (event.pointerType === 'touch') return
    const overForm = event.target instanceof Element && event.target.closest('.account-content, .account-header')
    targetLens = overForm ? 0 : 1
    targetX = event.clientX / width - 0.5
    targetY = 0.5 - event.clientY / height
  }
  function leave() { targetLens = 0 }
  function frame(now: number) {
    animation = requestAnimationFrame(frame)
    if (last && now - last < interval - 1) return
    const delta = last ? Math.min((now - last) / 1000, 0.1) : 1 / 60
    elapsed += delta
    last = now
    const follow = 1 - Math.exp(-delta * 11)
    offsetX += (targetX - offsetX) * follow
    offsetY += (targetY - offsetY) * follow
    lens += (targetLens - lens) * follow
    gl.viewport(0, 0, canvas.width, canvas.height)
    gl.uniform1f(time, elapsed)
    gl.uniform3f(pointer, offsetX, offsetY, lens)
    gl.drawArrays(gl.TRIANGLES, 0, 3)
    if (!canvas.dataset.ready) canvas.dataset.ready = 'true'
  }
  function stop() {
    cancelAnimationFrame(animation)
    animation = 0
    last = 0
  }
  function syncVisibility() {
    if (document.hidden) stop()
    else if (!animation && !gl.isContextLost()) animation = requestAnimationFrame(frame)
  }
  function lost() {
    stop()
    delete canvas.dataset.ready
  }

  resize()
  const observer = new ResizeObserver(resize)
  observer.observe(canvas)
  window.addEventListener('pointermove', move, { passive: true })
  window.addEventListener('blur', leave)
  document.documentElement.addEventListener('pointerleave', leave)
  document.addEventListener('visibilitychange', syncVisibility)
  canvas.addEventListener('webglcontextlost', lost)
  syncVisibility()

  return () => {
    lost()
    observer.disconnect()
    window.removeEventListener('pointermove', move)
    window.removeEventListener('blur', leave)
    document.documentElement.removeEventListener('pointerleave', leave)
    document.removeEventListener('visibilitychange', syncVisibility)
    canvas.removeEventListener('webglcontextlost', lost)
    if (!gl.isContextLost()) {
      gl.deleteTexture(texture)
      gl.deleteProgram(program)
      gl.getExtension('WEBGL_lose_context')?.loseContext()
    }
  }
}
