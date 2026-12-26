#version 300 es
// The first of two passes: finds what is at each pixel, by walking a ray through distance functions ("SDFs").
// ink.glsl turns that into dots and lines. The timeline is in setTimeline().
precision highp float;

uniform vec2 origin;  // Where the middle of the key is, in pixels from the bottom left.
uniform float column;  // From the key to the lock, and from the lock to the coins, in units of the scene.
uniform float scale;  // Pixels for one unit.
uniform float time;   // Seconds. Everything stands still after END in scene.ts.

layout(location = 0) out vec4 surface;  // Light, id / 64, depth, how visible the floor is.
layout(location = 1) out vec4 normals;

const float FLOOR = -1.38;

// Where the timeline is.
float keyTurn, open, coinTurn;  // From 0 to 1.
float coinDrop;                 // How high the falling coin is.
bool glow;

// What the last distance function was nearest to. ink.glsl draws a line between two ids.
float id;
bool print;  // On the dollar sign.

mat3 lockTurn;

mat2 turn(float a) { return mat2(cos(a), -sin(a), sin(a), cos(a)); }

float box(vec3 p, vec3 b, float r) {
  vec3 q = abs(p) - b + r;
  return length(max(q, 0.)) + min(max(q.x, max(q.y, q.z)), 0.) - r;
}

float cylinder(vec3 p, float r, float h, float edge) {
  vec2 d = vec2(length(p.xz) - r + edge, abs(p.y) - h + edge);
  return min(max(d.x, d.y), 0.) + length(max(d, 0.)) - edge;
}

float ring(vec3 p, float r, float thick) { return length(vec2(length(p.xy) - r, p.z)) - thick; }

void add(inout float d, float e, float i) {
  if (e < d) {
    d = e;
    id = i;
  }
}

float collar(vec3 p, float x, float r, float h, float edge) { return cylinder((p - vec3(x, 0, 0)).yxz, r, h, edge); }

float key(vec3 p) {
  float d = 9.;
  p /= .93;
  p.x += .02;
  // The bow: three rings, each with a bead, around a boss.
  for (int i = 0; i < 3; i++) {
    float a = 3.1416 + float(i - 1) * 1.75;
    vec3 out_ = vec3(cos(a), sin(a), 0), q = p - vec3(-1.12, 0, 0) - out_ * .36;
    add(d, ring(q, .27, .085), 2. + float(i));
    add(d, length(q - out_ * .3) - .115, 5.);
  }
  add(d, length((p - vec3(-1.12, 0, 0)) * vec3(1, 1, 1.3)) - .2, 6.);
  add(d, collar(p, -.72, .17, .07, .02), 7.);
  add(d, collar(p, -.57, .235, .05, .02), 8.);
  add(d, collar(p, -.44, .165, .06, .02), 9.);
  add(d, collar(p, .45, .1, .95, .02), 10.);
  add(d, collar(p, .42, .145, .03, .01), 11.);
  add(d, collar(p, .52, .145, .03, .01), 11.);
  add(d, collar(p, 1.42, .14, .05, .03), 12.);
  // The bit, with four cuts.
  vec3 q = p - vec3(1., -.3, 0.);
  float bit = box(q, vec3(.3, .27, .06), .02);
  bit = max(bit, -box(q - vec3(-.12, -.3, 0), vec3(.045, .2, 1), 0.));
  bit = max(bit, -box(q - vec3(.1, -.36, 0), vec3(.045, .17, 1), 0.));
  bit = max(bit, -box(q - vec3(.3, -.02, 0), vec3(.1, .05, 1), 0.));
  bit = max(bit, -box(q - vec3(-.02, .1, 0), vec3(.13, .04, 1), 0.));
  add(d, bit, 13.);
  return d * .93;
}

float lock(vec3 p) {
  float d = 9.;
  p.y += .2;
  add(d, box(p - vec3(0, -.38, 0), vec3(.82, .62, .34), .07), 20.);
  add(d, cylinder((p - vec3(0, -.42, -.35)).xzy, .36, .05, .02), 21.);
  add(d, ring(p - vec3(0, -.42, -.41), .31, .035), 22.);
  // The keyhole. It turns green when the lock has shut.
  float hole = min(length((p - vec3(0, -.34, 0)).xy) - .12, box(p - vec3(0, -.55, 0), vec3(.07, .2, 2), 0.));
  if (p.z < -.2 && d < .2) {
    float cut = max(d, -max(hole, p.z + .35));
    if (cut > d) {
      d = cut;
      id = glow ? 46. : 23.;
    }
  }
  vec3 q = vec3(abs(p.x), p.y, p.z);
  add(d, cylinder(q - vec3(.5, .27, 0), .18, .05, .02), 25.);
  float up = .24 * open;
  float shackle = p.y > .62 + up ? ring(p - vec3(0, .62 + up, 0), .5, .12)
                                 : max(length(q.xz - vec2(.5, 0)) - .12, -p.y + .1);
  add(d, shackle, 26.);
  add(d, cylinder(q - vec3(.5, .5 + up, 0), .135, .02, .01), 27.);
  return d;
}

float coin(vec3 p) { return cylinder(p, .55, .0715, .0165); }

float arc(vec2 p, float from, float to, float r) {
  float a = atan(p.y, p.x);
  a = clamp(a < from ? a + 6.2832 : a, from, to);
  return length(p - r * vec2(cos(a), sin(a)));
}

// The coin that stands up, with a rim and a dollar sign.
float standing(vec3 p) {
  p.xz *= turn(.35 + coinTurn * 6.2832);
  float d = cylinder(p.xzy, .63, .079, .02);
  d = max(d, -cylinder(vec3(p.xy, abs(p.z) - .079).xzy, .515, .03, 0.));
  vec2 q = vec2(p.z < 0. ? p.x : -p.x, p.y) / 1.05;
  float letter = min(arc(q - vec2(0, .115), .35, 4.71, .115), arc(q + vec2(0, .115), -2.79, 1.571, .115));
  print = min(letter, max(abs(q.x), abs(q.y) - .31)) < .042;
  return d;
}

float coins(vec3 p) {
  float d = 9.;
  // The last one of the tall stack falls.
  for (int i = 0; i < 6; i++) {
    if (i == 5 && coinDrop > 2.4) continue;
    float n = float(i), y = FLOOR + .07 + n * .14 + (i == 5 ? coinDrop : 0.);
    add(d, coin(p - vec3(-.55 + .04 * sin(n * 2.4), y, .1 + .04 * cos(n * 3.1))), 30. + n);
  }
  for (int i = 0; i < 3; i++) {
    float n = float(i);
    add(d, coin(p - vec3(.69 + .04 * cos(n * 2.), FLOOR + .07 + n * .14, -.25)), 38. + n);
  }
  add(d, standing(p - vec3(.75, .12, .6)), 29.);
  return d;
}

float scene(vec3 p) {
  float d = 9., e, nearest = 1.;
  // Each thing is only worked out near it. Further away, the distance to a shape around it is enough.
  vec3 k = p - vec3(.05, -.22, 0);
  k.xy *= turn(-.36);
  k.xz *= turn(-.25);
  k.yz *= turn(keyTurn * 6.2832 - .3);
  k /= 1.04;
  e = length(vec3(max(abs(k.x) - 1.75, 0.), k.yz)) - .75;
  if (e < .25) e = key(k);
  if (e * 1.04 < d) d = e * 1.04, nearest = id;

  vec3 l = lockTurn * (p - vec3(column, -.18, 0));
  e = box(l - vec3(0, -.05, 0), vec3(.95, 1.4, .62), 0.);
  if (e < .25) e = lock(l);
  if (e < d) d = e, nearest = id;

  vec3 c = p - vec3(2. * column, 0, 0);
  print = false;
  e = length(vec3(max(abs(c.x) - 1.3, 0.), max(abs(c.y + .3) - 2.6, 0.), c.z)) - 1.;
  if (e < .3) e = coins(c);
  if (e < d) d = e, nearest = id;

  id = nearest;
  return d;
}

float shadow(vec3 p, vec3 light, float soft, float reach) {
  float lit = 1., t = .04;
  for (int i = 0; i < 40; i++) {
    float d = scene(p + light * t);
    lit = min(lit, soft * d / t);
    t += clamp(d, .03, .14);
    if (d < .001 || t > reach) break;
  }
  return clamp(lit, 0., 1.);
}

// The key turns, the lock shuts, a coin falls and the other one turns. The labels follow in scene.ts.
void setTimeline() {
  keyTurn = smoothstep(.3, 2., time);
  open = 1. - smoothstep(1.9, 2.2, time);
  glow = time > 2.25;
  float fall = (time - 2.7) / .5;
  coinDrop = fall < 0. ? 9. : max(0., 2.4 * (1. - fall * fall));
  coinTurn = smoothstep(3.1, 4.6, time);
}

void main() {
  setTimeline();
  const float LOCK_TURN = .5, DOWN = .36;
  lockTurn = mat3(cos(LOCK_TURN), 0, sin(LOCK_TURN), 0, 1, 0, -sin(LOCK_TURN), 0, cos(LOCK_TURN));

  // Looks down a little, without perspective.
  vec2 v = (gl_FragCoord.xy - origin) / scale;
  vec3 ray = vec3(0, -sin(DOWN), cos(DOWN));
  vec3 eye = vec3(v.x, 0, 0) + vec3(0, cos(DOWN), sin(DOWN)) * v.y - ray * 7.;
  vec3 light = normalize(vec3(-.55, .85, -.5));

  float t = 2., toFloor = (FLOOR - eye.y) / ray.y;
  bool hit = false;
  for (int i = 0; i < 130 && t < toFloor; i++) {
    float d = scene(eye + ray * t);
    if (d < .002) {
      hit = true;
      break;
    }
    t += d * .85;
  }

  if (!hit) {
    float lit = shadow(eye + ray * toFloor, light, 40., 3.);
    surface = vec4(lit, 1. / 64., 0, 1. - clamp((v.y + .35) / 1.5, 0., 1.));
    normals = vec4(0);
    return;
  }

  vec3 p = eye + ray * t;
  scene(p);
  float at = id;
  bool ink = print && at == 29.;
  vec2 e = vec2(.004, 0);
  vec3 n = normalize(vec3(scene(p + e.xyy) - scene(p - e.xyy), scene(p + e.yxy) - scene(p - e.yxy),
                          scene(p + e.yyx) - scene(p - e.yyx)));
  // The coins get no shadows, which would be specks on them.
  bool isCoin = at >= 29. && at < 42.;
  float lit = isCoin ? 1. : shadow(p + n * .01, light, 9., 2.);
  float corner = clamp(scene(p + n * .12) / .12, 0., 1.);
  float shine = pow(max(dot(reflect(ray, n), light), 0.), 18.) * lit;
  float k = -.02 + .13 * corner + .74 * max(dot(n, light), 0.) * lit + .6 * shine +
            .1 * max(dot(n, vec3(.8, .1, -.5)), 0.);
  if (at < 14.) k = k * .75 + .32;  // The key, light all around.
  if (at == 23.) k = 0.;
  if (at == 46.) k = 1.;
  if (at == 29.) k = ink ? 0. : k * .8 + .25;
  else if (isCoin) k = n.y > .7 ? 1. : .3;
  surface = vec4(clamp(k, 0., 1.), at / 64., (t - 2.) / 12., 1);
  normals = vec4(n * .5 + .5, 1);
}
