#version 300 es
// The second pass: draws what scene.glsl found with three colours. Light becomes a dither, and edges become lines,
// dark where it is light and light where it is dark.
precision highp float;

uniform sampler2D surface, normals;
uniform vec2 size;
uniform vec3 foreground, card, success;  // Theme colours.
uniform bool dark;
uniform bool beside;  // The text stands beside the scene, so the floor fades out towards it.

out vec4 color;

const float FLOOR_ID = 1.5 / 64.;

// 0 to 1, from an 8 × 8 Bayer matrix.
float threshold(ivec2 p) {
  int r = 0;
  for (int i = 0; i < 3; i++) {
    int x = (p.x >> i) & 1, y = (p.y >> i) & 1;
    r |= ((x ^ y) << (5 - 2 * i)) | (y << (4 - 2 * i));
  }
  return (float(r) + .5) / 64.;
}

float hash(ivec2 p) {
  uvec2 q = uvec2(p + 4096) * uvec2(1597334677u, 3812015801u);
  uint n = (q.x ^ q.y) * 1597334677u;
  n = (n ^ (n >> 15)) * 2246822519u;
  return float(n ^ (n >> 13)) / 4294967295.;
}

// 0 to 1 as well, but scattered: noise that keeps some distance between its dots. For the floor, because sparse dots
// of an even pattern stand in rows and end at a straight line.
float grain(ivec2 p) {
  float around = 0.;
  for (int y = -1; y <= 1; y++)
    for (int x = -1; x <= 1; x++) around += hash(p + ivec2(x, y));
  float here = hash(p);
  return 1. / (1. + exp(-5.5 * (here - (around - here) / 8.)));
}

vec4 surfaceAt(ivec2 p) { return texelFetch(surface, clamp(p, ivec2(0), ivec2(size) - 1), 0); }
vec3 normalAt(ivec2 p) { return texelFetch(normals, clamp(p, ivec2(0), ivec2(size) - 1), 0).xyz * 2. - 1.; }

vec3 object(ivec2 p, vec4 here, float limit) {
  vec3 light = dark ? foreground : card, shade = dark ? card : foreground, normal = normalAt(p);
  bool outline = false, edge = false;
  const ivec2 NEXT[4] = ivec2[4](ivec2(1, 0), ivec2(0, -1), ivec2(-1, 0), ivec2(0, 1));
  float crease = here.y > 29.5 / 64. ? .2 : .55;
  for (int i = 0; i < 4; i++) {
    vec4 next = surfaceAt(p + NEXT[i]);
    if (next.y < FLOOR_ID) outline = true;
    // Two of the four sides, so that a line is one cell wide.
    else if (i < 2 && (abs(next.y - here.y) > .4 / 64. || abs(next.z - here.z) > .013 ||
                       dot(normalAt(p + NEXT[i]), normal) < crease))
      edge = true;
  }
  if (outline) return foreground;
  if (edge) return here.x > .42 ? shade : light;
  // Few steps of light make even patterns. Every cell with its own would be noise.
  float k = floor(smoothstep(.06, .85, here.x) * 4. + .5) / 4.;
  bool green = here.y > 45.5 / 64.;
  return k > limit ? (green ? success : light) : shade;
}

vec3 ground(ivec2 p, vec4 here) {
  // A gap around everything keeps it apart from the dots.
  for (int y = -2; y <= 2; y++)
    for (int x = -2; x <= 2; x++)
      if (surfaceAt(p + ivec2(x, y)).y > FLOOR_ID) return card;
  float x = float(p.x) / size.x;
  float shown = here.w * (beside ? smoothstep(.2, .55, x) : .7 * smoothstep(-.4, .8, x));
  return shown * (.03 + .2 * here.x * shown) > grain(p) ? mix(card, success, .5) : card;
}

void main() {
  ivec2 p = ivec2(gl_FragCoord.xy);
  vec4 here = surfaceAt(p);
  bool onFloor = here.y < FLOOR_ID;
  color = vec4(onFloor ? ground(p, here) : object(p, here, threshold(ivec2(p.x, int(size.y) - p.y))), 1);
}
