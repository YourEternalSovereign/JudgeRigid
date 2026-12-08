import { useEffect, useRef } from 'react'

const vertexSource = `
attribute vec2 point;
varying vec2 uv;
void main() {
  uv = point * 0.5 + 0.5;
  gl_Position = vec4(point, 0.0, 1.0);
}
`

const noise = `
float seed(vec2 p) {
  p = fract(p * vec2(0.1031, 0.0973));
  p += dot(p, p.yx + 33.33);
  return fract((p.x + p.y) * p.x);
}
float grain(vec2 p) {
  vec2 i = floor(p), f = fract(p);
  f *= f * (3.0 - 2.0 * f);
  return mix(mix(seed(i), seed(i + vec2(1.0, 0.0)), f.x),
             mix(seed(i + vec2(0.0, 1.0)), seed(i + 1.0), f.x), f.y);
}
float field(vec2 p) {
  return 0.56 * grain(p) + 0.28 * grain(p * 2.07 + 11.0) + 0.16 * grain(p * 4.13 + 5.0);
}
`

const arc = `
void main() {
  vec2 p = vec2(uv.x, 1.0 - uv.y);
  vec2 loop = vec2(cos(phase), sin(phase));
  float x = p.x * 2.0 - 1.0;
  float silhouette = 0.16 + 0.56 * sqrt(max(0.0, 1.0 - x * x));
  float rough = field(vec2(p.x * 17.0, 4.7) + loop * 0.88) - 0.5;
  float fine = field(vec2(p.x * 49.0, p.y * 7.0) - loop * 0.44) - 0.5;
  float d = p.y - silhouette + 0.38 * rough + 0.16 * fine;
  float paper = max(smoothstep(-0.032, 0.084, d), smoothstep(0.90, 1.0, p.y));
  float mist = exp(-abs(d + 0.048) * 18.0);
  float rip = grain(p * vec2(124.0, 35.0) + loop * 1.4);
  float sparks = smoothstep(0.65, 0.87, rip) * (1.0 - paper) * mist;
  vec3 tint = mix(vec3(0.42, 0.66, 0.85), vec3(0.94, 0.66, 0.50),
    0.5 + 0.5 * sin(9.3 * p.x + phase + rough));
  vec3 cream = vec3(0.9843, 0.9804, 0.9725);
  vec3 color = mix(tint, cream, smoothstep(-0.05, 0.09, d));
  gl_FragColor = vec4(color, clamp(paper + mist * 0.16 + sparks * 0.6, 0.0, 1.0));
}
`

const current = `
void main() {
  vec2 loop = vec2(cos(phase), sin(phase));
  vec2 p = vec2((uv.x - 0.70) * min(aspect, 5.3), (uv.y - 0.56) * 1.46);
  p += 0.12 * loop;
  float r = length(p);
  float theta = atan(p.y, p.x + 0.0002);
  float twist = theta + 2.9 * exp(-r * 0.8);
  vec2 q = vec2(cos(twist), sin(twist)) * r;
  vec2 drift = vec2(field(q * 2.3 + loop * 0.48), field(q.yx * 2.8 - loop * 0.59 + 6.0));
  vec2 ink = q + 0.86 * (drift - 0.5);
  float current = field(ink * 3.0 + loop * 0.32);
  float rhythm = ink.y * 25.0 + ink.x * 3.8 + current * 18.0;
  float filament = 0.5 + 0.5 * cos(rhythm);
  float ridge = pow(filament, 8.0);
  float sheen = pow(0.5 + 0.5 * cos(rhythm * 1.88 + 1.8), 4.0);
  float bloom = exp(-pow((r - 0.71) * 1.38, 2.0)) * smoothstep(0.19, 0.70, current);
  float tail = smoothstep(0.04, 0.58, uv.x);
  vec3 indigo = vec3(0.085, 0.142, 0.29);
  vec3 sapphire = vec3(0.30, 0.54, 0.97);
  vec3 plum = vec3(0.64, 0.36, 0.80);
  vec3 copper = vec3(1.0, 0.67, 0.46);
  vec3 light = mix(sapphire, plum, smoothstep(0.32, 0.71, drift.x));
  light = mix(light, copper, smoothstep(0.47, 0.70, drift.y) * (0.55 + 0.45 * sheen));
  vec3 color = mix(vec3(0.063, 0.10, 0.19), indigo, tail);
  color += light * tail * bloom * (0.28 + 0.48 * ridge + 0.19 * sheen);
  color += vec3(0.60, 0.84, 1.0) * pow(ridge, 4.0) * bloom * 0.27 * tail;
  gl_FragColor = vec4(color, 1.0);
}
`

const veins = `
void main() {
  vec2 loop = vec2(cos(phase), sin(phase));
  vec2 p = vec2((uv.x - 0.54) * clamp(aspect, 0.75, 2.4), uv.y - 0.47);
  vec2 drift = vec2(field(p * 1.7 + loop * 0.26), field(p.yx * 2.1 - loop * 0.24 + 4.0));
  vec2 q = p + (drift - 0.5) * 1.02;
  vec2 warp = vec2(field(q * 4.1 - loop * 0.35), field(q.yx * 3.7 + loop * 0.31 + 5.0));
  vec2 ink = q + (warp - 0.5) * 0.36;
  float flow = field(ink * 4.2 + 0.24 * loop);
  float pattern = flow * 18.0 + 2.8 * sin(ink.x * 4.2 - ink.y * 3.1);
  float contour = pow(0.5 + 0.5 * cos(pattern), 10.0);
  float glimmer = pow(0.5 + 0.5 * cos(pattern * 1.92 + flow * 2.4), 16.0);
  float cloud = smoothstep(0.24, 0.68, field(ink * 6.0 - loop * 0.25));
  float fade = smoothstep(0.06, 0.43, uv.y) * (0.63 + 0.37 * smoothstep(0.04, 0.75, uv.x));
  vec3 color = mix(vec3(0.35, 0.59, 0.82), vec3(0.53, 0.44, 0.72), smoothstep(0.19, 0.64, drift.y));
  color = mix(color, vec3(0.24, 0.65, 0.63), smoothstep(0.44, 0.71, warp.x));
  color = mix(color, vec3(0.84, 0.59, 0.43), smoothstep(0.62, 0.79, warp.y) * 0.62);
  float opacity = (0.12 + cloud * 0.16 + contour * 0.20 + glimmer * cloud * 0.14) * fade;
  gl_FragColor = vec4(color, opacity);
}
`

const journal = `
void main() {
  vec2 loop = vec2(cos(phase), sin(phase));
  vec2 p = vec2((uv.x - 0.74) * min(aspect, 6.0), (uv.y - 0.51) * 1.7);
  float r = length(p);
  float theta = atan(p.y, p.x + 0.0001);
  float shade = smoothstep(0.27, 0.72, uv.x);
  vec3 color = mix(vec3(0.044, 0.117, 0.172), vec3(0.061, 0.249, 0.308), exp(-r * 0.82) * shade);
  float sweep = 0.2 + 0.8 * pow(0.5 + 0.5 * cos(theta - phase), 4.0);
  float rings = 1.0 - smoothstep(0.027, 0.075, abs(fract(r * 5.2 + 0.14 * loop.x) - 0.5));
  color += vec3(0.16, 0.53, 0.64) * rings * sweep * exp(-r * 0.65) * shade * 0.58;
  for (int i = 0; i < 5; i++) {
    float k = float(i);
    float t = p.x * 3.9 + 1.1 * loop.y;
    float wave = sin(t + k * 0.39) * 0.16 + sin(t * 1.9 - phase + k * 0.68) * 0.095;
    float line = abs(p.y - wave - (k - 1.9) * 0.127);
    float beam = exp(-line * 22.0) * exp(-abs(p.x) * 0.42) * shade;
    vec3 tone = mix(vec3(0.24, 0.77, 0.82), vec3(0.96, 0.76, 0.39), k * 0.23);
    color += tone * beam * (0.22 + 0.20 * sweep);
  }
  vec2 cells = p * vec2(43.0, 33.0);
  float dotGlow = exp(-length(fract(cells) - 0.5) * 13.0);
  color += vec3(0.69, 0.93, 0.93) * dotGlow * smoothstep(0.85, 0.97, seed(floor(cells))) * shade;
  gl_FragColor = vec4(color, 1.0);
}
`

const library = `
float sheet(vec2 p, vec2 halfSize, float corner) {
  vec2 q = abs(p) - halfSize + corner;
  return length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - corner;
}
void main() {
  vec2 loop = vec2(cos(phase), sin(phase));
  vec2 p = vec2((uv.x - 0.74) * min(aspect, 6.0), (uv.y - 0.43) * 1.63);
  float shade = smoothstep(0.23, 0.62, uv.x);
  vec3 color = mix(vec3(0.09, 0.107, 0.205), vec3(0.24, 0.164, 0.33), shade * exp(-length(p) * 0.6));
  for (int i = 0; i < 5; i++) {
    float k = float(i);
    float turn = 0.58 + 0.13 * k + 0.075 * sin(phase + k * 0.9);
    vec2 layer = p - vec2((k - 1.65) * 0.245, (k - 2.1) * 0.093 + 0.09 * sin(phase + k));
    vec2 q = mat2(cos(turn), -sin(turn), sin(turn), cos(turn)) * layer;
    q.y += q.x * 0.38;
    float edge = sheet(q, vec2(0.64, 0.46), 0.055);
    float fill = 1.0 - smoothstep(-0.024, 0.027, edge);
    float rim = exp(-abs(edge) * 44.0);
    float lines = pow(0.5 + 0.5 * cos(q.y * 63.0 + 2.4 * field(q * 9.0 + loop)), 11.0);
    float ribbon = lines * (1.0 - smoothstep(0.43, 0.57, abs(q.x))) * (1.0 - smoothstep(-0.017, 0.035, edge));
    vec3 tone = mix(vec3(0.39, 0.49, 0.94), vec3(0.91, 0.66, 0.49), k * 0.25);
    color = mix(color, tone * 0.63, fill * shade * (0.16 + 0.04 * k));
    color += tone * shade * (rim * 0.34 + ribbon * 0.12);
  }
  gl_FragColor = vec4(color, 1.0);
}
`

const constellation = `
void main() {
  vec2 p = vec2((uv.x - 0.74) * min(aspect, 6.0), (uv.y - 0.51) * 1.71);
  float shade = smoothstep(0.25, 0.67, uv.x);
  float r = length(p);
  float theta = atan(p.y, p.x + 0.0001);
  vec3 color = mix(vec3(0.059, 0.138, 0.184), vec3(0.124, 0.292, 0.280), exp(-r) * shade);
  for (int i = 0; i < 4; i++) {
    float k = float(i);
    float a = 0.47 + k * 0.08;
    vec2 q = mat2(cos(a), -sin(a), sin(a), cos(a)) * p;
    q.y *= 1.75 + k * 0.23;
    float orbit = 0.48 + k * 0.38;
    float line = exp(-abs(length(q) - orbit) * 39.0);
    float turn = phase + 1.75 * k;
    vec2 point = vec2(cos(turn), sin(turn)) * orbit;
    float distanceToNode = length(q - point);
    float spark = exp(-distanceToNode * 9.0) * 0.35 + exp(-distanceToNode * 48.0) * 0.75;
    vec3 tone = mix(vec3(0.42, 0.91, 0.77), vec3(0.94, 0.64, 0.57), k * 0.33);
    color += tone * shade * (line * (0.10 + 0.13 * pow(0.5 + 0.5 * cos(theta - turn), 3.0)) + spark);
  }
  vec2 stars = p * vec2(29.0, 19.0);
  color += vec3(0.86, 0.95, 0.81) * exp(-length(fract(stars) - 0.5) * 14.0)
    * smoothstep(0.78, 0.97, seed(floor(stars))) * shade * 0.8;
  color += vec3(0.21, 0.62, 0.55) * exp(-r * 4.0) * 0.25 * shade;
  gl_FragColor = vec4(color, 1.0);
}
`

const variants = { arc, current, veins, journal, library, constellation }

function compile(gl: WebGLRenderingContext, kind: number, source: string) {
  const shader = gl.createShader(kind)
  if (!shader) return null
  gl.shaderSource(shader, source)
  gl.compileShader(shader)
  if (gl.getShaderParameter(shader, gl.COMPILE_STATUS)) return shader
  gl.deleteShader(shader)
  return null
}

function start(canvas: HTMLCanvasElement, variant: keyof typeof variants) {
  const gl = canvas.getContext('webgl', { alpha: true, premultipliedAlpha: false, antialias: false })
  if (!gl) return
  const vertex = compile(gl, gl.VERTEX_SHADER, vertexSource)
  const fragment = compile(gl, gl.FRAGMENT_SHADER, `
    precision mediump float;
    varying vec2 uv;
    uniform float aspect;
    uniform float phase;
    ${noise}
    ${variants[variant]}
  `)
  const program = gl.createProgram()
  const buffer = gl.createBuffer()
  const dispose = () => {
    gl.deleteShader(vertex)
    gl.deleteShader(fragment)
    gl.deleteProgram(program)
    gl.deleteBuffer(buffer)
  }
  if (!vertex || !fragment || !program || !buffer) { dispose(); return }

  gl.attachShader(program, vertex)
  gl.attachShader(program, fragment)
  gl.linkProgram(program)
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) { dispose(); return }

  gl.useProgram(program)
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer)
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW)
  const point = gl.getAttribLocation(program, 'point')
  gl.enableVertexAttribArray(point)
  gl.vertexAttribPointer(point, 2, gl.FLOAT, false, 0, 0)
  const phase = gl.getUniformLocation(program, 'phase')
  const aspect = gl.getUniformLocation(program, 'aspect')

  const motion = matchMedia('(prefers-reduced-motion: reduce)')
  let frame = 0
  let visible = true
  let previous = 0
  let elapsed = 0
  const draw = (time: number) => {
    if (previous) elapsed += time - previous
    previous = time
    gl.uniform1f(phase, (elapsed % 16000) / 16000 * 2 * Math.PI)
    gl.drawArrays(gl.TRIANGLES, 0, 3)
    canvas.dataset.ready = 'true'
    if (!motion.matches && visible && !document.hidden) frame = requestAnimationFrame(draw)
  }
  const refresh = () => {
    cancelAnimationFrame(frame)
    previous = 0
    if (!visible || document.hidden || gl.isContextLost()) return
    const width = canvas.clientWidth
    const height = canvas.clientHeight
    if (!width || !height) return
    const scale = Math.min(devicePixelRatio || 1, 1.25, 920 / width)
    canvas.width = Math.round(width * scale)
    canvas.height = Math.round(height * scale)
    gl.viewport(0, 0, canvas.width, canvas.height)
    gl.uniform1f(aspect, width / height)
    draw(performance.now())
  }
  const lost = () => {
    cancelAnimationFrame(frame)
    delete canvas.dataset.ready
  }
  const bounds = new ResizeObserver(refresh)
  bounds.observe(canvas)
  const observer = new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting
    refresh()
  })
  observer.observe(canvas)
  document.addEventListener('visibilitychange', refresh)
  motion.addEventListener('change', refresh)
  canvas.addEventListener('webglcontextlost', lost)
  refresh()

  return () => {
    lost()
    observer.disconnect()
    bounds.disconnect()
    document.removeEventListener('visibilitychange', refresh)
    motion.removeEventListener('change', refresh)
    canvas.removeEventListener('webglcontextlost', lost)
    dispose()
  }
}

export function ShaderSurface({ variant }: { variant: keyof typeof variants }) {
  const canvas = useRef<HTMLCanvasElement>(null)
  useEffect(() => {
    if (canvas.current && !matchMedia('(forced-colors: active)').matches) return start(canvas.current, variant)
  }, [variant])
  return <canvas ref={canvas} className={`shader-surface shader-${variant}`} aria-hidden="true" />
}
