package main

// vrJS is the WebXR player for the preview modal's video: on a headset
// (Meta Quest Browser etc.) the "VR" button enters an immersive-vr session
// and renders #modal-video with three.js, per eye, as a flat virtual screen
// (2D, side-by-side or top-bottom 3D) or a 180°/360° dome. The <video>
// element keeps playing underneath, so resume/position saving, auto-advance
// and the 15s buttons all keep working unchanged.
//
// Layout is guessed from the filename (_SBS, _LR, _TB, _180, _360, ...) and
// can be overridden with the dropdown; an override is remembered per file in
// localStorage (only the headset ever uses it).
//
// In-headset controls: trigger = play/pause, right stick left/right = seek
// back/forward 10s, A/X = recentre in front of you, grip = swap eyes, B/Y (or the Meta
// button) = exit. Flat-screen calibration (remembered in localStorage
// fb_vr_flat): right stick up/down = distance (= perceived scale, angular
// size kept), left stick up/down = screen size (angle), left stick
// left/right = depth shift, click either stick = reset calibration.
//
// Why distance is the scale knob: the zero-parallax plane is the virtual
// screen, so at a fixed angular size everything in the film is perceived at
// distances (and hence sizes) proportional to the screen distance. Closer
// screen = smaller, more life-sized people; the depth shift then moves the
// whole scene in front of / behind the screen.
const vrJS = `
<script>
var VR_LAYOUTS = [
  ['flat',     '2D'],
  ['sbs',      '3D side-by-side'],
  ['tb',       '3D top-bottom'],
  ['180-sbs',  '180° 3D SBS'],
  ['180-tb',   '180° 3D TB'],
  ['180-mono', '180° 2D'],
  ['360-mono', '360° 2D'],
  ['360-tb',   '360° 3D TB'],
  ['360-sbs',  '360° 3D SBS']
];
// Filename tokens, delimited by anything that isn't a letter or digit.
function vrGuessLayout(path) {
  var n = (path || '').split('/').pop().toLowerCase().replace(/\.[^.]*$/, '');
  var tok = function(re) { return new RegExp('(^|[^a-z0-9])(' + re + ')($|[^a-z0-9])').test(n); };
  var sbs = tok('sbs|hsbs|fsbs|half-sbs|full-sbs|lr|3dh|sidebyside|side-by-side');
  var tb  = tok('tb|ou|tab|htab|hou|3dv|overunder|over-under|top-bottom|topbottom');
  if (tok('360|360x180|360vr')) return tb ? '360-tb' : (sbs ? '360-sbs' : '360-mono');
  if (tok('180|180x180|vr180|180vr|180sbs|180tb|180lr')) {
    if (tok('180tb')) return '180-tb';
    return tb ? '180-tb' : (tok('mono') ? '180-mono' : '180-sbs');
  }
  if (tb) return 'tb';
  if (sbs || tok('3d')) return 'sbs';
  return 'flat';
}
function vrLayoutFor(path) {
  var o = null; try { o = localStorage.getItem('fb_vr_layout:' + path); } catch(e) {}
  return o || vrGuessLayout(path);
}
var _vrSupported = false, _vrThree = null, _vrSession = null;
function vrInitUI() {
  var sel = document.getElementById('modal-vr-layout');
  if (!sel || sel.options.length) return;
  VR_LAYOUTS.forEach(function(l) {
    var o = document.createElement('option'); o.value = l[0]; o.textContent = l[1]; sel.appendChild(o);
  });
  sel.addEventListener('change', function() {
    var v = document.getElementById('modal-video');
    var p = v && v.dataset.resumePath;
    if (!p) return;
    try {
      if (sel.value === vrGuessLayout(p)) localStorage.removeItem('fb_vr_layout:' + p);
      else localStorage.setItem('fb_vr_layout:' + p, sel.value);
    } catch(e) {}
    if (_vrSession && _vrSession._fbApply) _vrSession._fbApply();
  });
}
// Called by openPreview for every video: shows the VR controls (headsets
// only) with this file's layout selected.
function vrShowFor(path) {
  var wrap = document.getElementById('modal-vr-wrap');
  if (!wrap) return;
  if (!_vrSupported) { wrap.style.display = 'none'; return; }
  vrInitUI();
  document.getElementById('modal-vr-layout').value = vrLayoutFor(path);
  wrap.style.display = 'inline-flex';
}
function vrHide() {
  var wrap = document.getElementById('modal-vr-wrap');
  if (wrap) wrap.style.display = 'none';
}
if (navigator.xr && navigator.xr.isSessionSupported) {
  navigator.xr.isSessionSupported('immersive-vr').then(function(ok) {
    if (!ok) return;
    _vrSupported = true;
    // Load three.js ahead of time so the button press goes straight to
    // requestSession (which needs the click's user activation).
    _vrThree = import('https://cdn.jsdelivr.net/npm/three@0.170.0/build/three.module.js');
    _vrThree.catch(function(e) { plLog('vr three.js load failed: ' + e); });
    var v = document.getElementById('modal-video');
    if (v && v.dataset.resumePath && v.style.display !== 'none') vrShowFor(v.dataset.resumePath);
  }).catch(function() {});
}

function vrEnter() {
  if (_vrSession) return;
  var video = document.getElementById('modal-video');
  if (!video || !video.dataset.resumePath) return;
  navigator.xr.requestSession('immersive-vr', {optionalFeatures: ['local-floor']}).then(function(session) {
    _vrSession = session;
    plLog('vr session start layout=' + document.getElementById('modal-vr-layout').value);
    return _vrThree.then(function(THREE) { vrRun(THREE, session, video); });
  }).catch(function(e) {
    plLog('vr start failed: ' + e);
    alert('Could not start VR: ' + e.message);
    if (_vrSession) { try { _vrSession.end(); } catch(_) {} }
    _vrSession = null;
  });
}

function vrRun(THREE, session, video) {
  var canvas = document.createElement('canvas');
  canvas.style.display = 'none';
  document.body.appendChild(canvas);
  var gl = canvas.getContext('webgl2', {xrCompatible: true, antialias: true, alpha: false});
  var renderer = new THREE.WebGLRenderer({canvas: canvas, context: gl});
  renderer.xr.enabled = true;
  renderer.xr.setReferenceSpaceType('local');
  // Supersample a little: the video is the only thing on screen, and
  // eye-buffer resolution is what limits sharpness on a virtual screen.
  renderer.xr.setFramebufferScaleFactor(1.25);
  var scene = new THREE.Scene();
  scene.background = new THREE.Color(0x05070a);
  var camera = new THREE.PerspectiveCamera(70, 1, 0.05, 2000);
  scene.add(camera);

  var tex = new THREE.Texture(video);
  tex.colorSpace = THREE.SRGBColorSpace;
  tex.minFilter = THREE.LinearFilter;
  tex.magFilter = THREE.LinearFilter;
  tex.generateMipmaps = false;

  // Everything sits in a group that recentring re-orients toward the head.
  var root = new THREE.Group();
  scene.add(root);
  var eyes = [];      // [left mesh, right mesh] (or one mono mesh on layer 0)
  var flat = false, swap = false, layout = 'flat', eyeAsp = 16 / 9;
  // Flat-screen calibration: dist (m), fov (horizontal degrees), shift (% of
  // screen width the eye images are pulled apart; + = scene recedes).
  var CAL0 = {dist: 3, fov: 56, shift: 0};
  var cal = Object.assign({}, CAL0);
  try { Object.assign(cal, JSON.parse(localStorage.getItem('fb_vr_flat') || '{}')); } catch(e) {}
  var calSaveT = null;
  function calSave() {
    clearTimeout(calSaveT);
    calSaveT = setTimeout(function() { try { localStorage.setItem('fb_vr_flat', JSON.stringify(cal)); } catch(e) {} }, 500);
  }
  function screenW() { return 2 * cal.dist * Math.tan(cal.fov * Math.PI / 360); }
  function calText() {
    return 'Distance ' + cal.dist.toFixed(2) + ' m · width ' + screenW().toFixed(2) + ' m (' + Math.round(cal.fov) + '°) · depth ' + (cal.shift > 0 ? '+' : '') + cal.shift.toFixed(1) + '%';
  }
  // Place the flat screen(s) from cal. Geometry is unit-width; scale does the rest.
  function layoutFlat() {
    if (!flat) return;
    var w = screenW();
    eyes.forEach(function(m, i) {
      m.scale.setScalar(w);
      var dx = eyes.length === 2 ? (i === 0 ? -1 : 1) * w * cal.shift / 200 : 0;
      m.position.set(dx, 0, -cal.dist);
    });
    placeHud();
  }

  function remapUV(geo, ox, oy, sx, sy) {
    var uv = geo.attributes.uv;
    for (var i = 0; i < uv.count; i++) uv.setXY(i, ox + uv.getX(i) * sx, oy + uv.getY(i) * sy);
    uv.needsUpdate = true;
    return geo;
  }
  // Per-eye rect of the frame: [ox, oy, sx, sy] in texture UV (v=1 is the
  // top of the picture). By convention the left eye is the left / top half.
  function eyeRects(stereo) {
    var L, R;
    if (stereo === 'sbs') { L = [0, 0, 0.5, 1]; R = [0.5, 0, 0.5, 1]; }
    else if (stereo === 'tb') { L = [0, 0.5, 1, 0.5]; R = [0, 0, 1, 0.5]; }
    else return null;
    return swap ? [R, L] : [L, R];
  }
  function makeGeo(kind, aspect) {
    if (kind === 'flat') return new THREE.PlaneGeometry(1, 1 / aspect);
    // Dome centred straight ahead (-z), u increasing to the right. The
    // x-mirror puts the viewer on the inside; DoubleSide avoids culling it.
    var g = kind === '180'
      ? new THREE.SphereGeometry(50, 96, 64, Math.PI, Math.PI)
      : new THREE.SphereGeometry(50, 128, 64, Math.PI / 2, Math.PI * 2);
    g.scale(-1, 1, 1);
    return g;
  }
  // Display aspect of one eye's picture. Half-SBS / half-TB squeeze each eye
  // into half the frame and are meant to be stretched back to the full
  // frame's aspect; full-SBS/TB are told apart by their extreme frame shape.
  function eyeAspect(stereo) {
    var w = video.videoWidth || 16, h = video.videoHeight || 9, a = w / h;
    if (stereo === 'sbs' && a > 2.6) return a / 2;
    if (stereo === 'tb' && a < 1.2) return a * 2;
    return a;
  }
  function build() {
    eyes.forEach(function(m) { root.remove(m); m.geometry.dispose(); m.material.dispose(); });
    eyes = [];
    layout = document.getElementById('modal-vr-layout').value || 'flat';
    var parts = layout.split('-');           // 'sbs' | ['180','tb'] ...
    var kind = (parts[0] === '180' || parts[0] === '360') ? parts[0] : 'flat';
    var stereo = kind === 'flat' ? (parts[0] === 'flat' ? 'mono' : parts[0]) : parts[1];
    flat = kind === 'flat';
    var aspect = eyeAsp = eyeAspect(stereo);
    var rects = eyeRects(stereo);
    var mk = function(rect, layer) {
      var g = makeGeo(kind, aspect);
      if (rect) remapUV(g, rect[0], rect[1], rect[2], rect[3]);
      var m = new THREE.Mesh(g, new THREE.MeshBasicMaterial({map: tex, side: THREE.DoubleSide, toneMapped: false}));
      // three.js's XR cameras: left eye sees layer 1, right eye layer 2,
      // both see layer 0.
      m.layers.set(layer);
      root.add(m);
      eyes.push(m);
    };
    if (rects) { mk(rects[0], 1); mk(rects[1], 2); } else mk(null, 0);
    if (flat) layoutFlat(); else placeHud();
  }
  session._fbApply = build;

  // ---- HUD: a small status strip under the screen, shown briefly after
  // each interaction and whenever paused.
  var hudCanvas = document.createElement('canvas');
  hudCanvas.width = 1024; hudCanvas.height = 192;
  var hudCtx = hudCanvas.getContext('2d');
  var hudTex = new THREE.CanvasTexture(hudCanvas);
  hudTex.colorSpace = THREE.SRGBColorSpace;
  var hud = new THREE.Mesh(new THREE.PlaneGeometry(1.6, 0.3),
    new THREE.MeshBasicMaterial({map: hudTex, transparent: true, toneMapped: false, depthTest: false}));
  hud.renderOrder = 10;
  root.add(hud);
  var hudUntil = 0, hudMsg = '', hudLast = '';
  function placeHud() {
    if (flat) {
      var k = cal.dist / 3;
      hud.position.set(0, -screenW() / eyeAsp / 2 - 0.25 * k, -cal.dist + 0.05);
      hud.scale.setScalar(k);
    } else {
      hud.position.set(0, -0.9, -2.2);
      hud.scale.setScalar(0.75);
    }
  }
  function fmt(t) {
    if (!isFinite(t)) return '--:--';
    t = Math.max(0, Math.floor(t));
    var h = Math.floor(t / 3600), m = Math.floor(t % 3600 / 60), s = t % 60;
    return (h ? h + ':' + (m < 10 ? '0' : '') : '') + m + ':' + (s < 10 ? '0' : '') + s;
  }
  function flash(msg) { hudMsg = msg || ''; hudUntil = performance.now() + 2500; }
  function drawHud() {
    var show = video.paused || performance.now() < hudUntil;
    hud.visible = show;
    if (!show) return;
    var d = video.duration, c = video.currentTime;
    var label = VR_LAYOUTS.filter(function(l) { return l[0] === layout; })[0];
    var txt = (video.paused ? '❚❚  ' : '▶  ') + fmt(c) // fillText-status: canvas text in the headset, no sprite icons there
     + ' / ' + fmt(d) + '    ' + (label ? label[1] : '') + (swap ? ' (eyes swapped)' : '');
    var msg = performance.now() < hudUntil ? hudMsg : '';
    var pct = isFinite(d) && d > 0 ? c / d : 0;
    var key = txt + '|' + msg + '|' + Math.round(pct * 500);
    if (key === hudLast) return;
    hudLast = key;
    var W = hudCanvas.width, H = hudCanvas.height;
    hudCtx.clearRect(0, 0, W, H);
    hudCtx.fillStyle = 'rgba(13,17,23,0.82)';
    hudCtx.beginPath(); hudCtx.roundRect(0, 0, W, H, 24); hudCtx.fill();
    hudCtx.fillStyle = '#e6edf3';
    hudCtx.font = '44px system-ui, sans-serif';
    hudCtx.textBaseline = 'middle';
    hudCtx.fillText(txt, 32, 50, W - 64);
    hudCtx.fillStyle = '#8b949e';
    hudCtx.font = '32px system-ui, sans-serif';
    if (msg) hudCtx.fillText(msg, 32, 108, W - 64);
    hudCtx.fillStyle = '#30363d'; hudCtx.fillRect(32, 152, W - 64, 10);
    hudCtx.fillStyle = 'var(--accent)'; hudCtx.fillRect(32, 152, (W - 64) * pct, 10);
    hudTex.needsUpdate = true;
  }

  function togglePlay() {
    if (video.paused) { var p = video.play(); if (p && p.catch) p.catch(function() {}); flash('Play'); }
    else { video.pause(); flash('Paused'); }
  }
  function seek(s) {
    video.currentTime = Math.max(0, Math.min((video.duration || 1e9) - 1, video.currentTime + s));
    flash((s > 0 ? '+' : '') + s + 's');
  }
  // Turn the content to face wherever the head is pointing (yaw only), and
  // move it to the head position so the dome is centred on the eyes.
  function recentre() {
    var xrCam = renderer.xr.getCamera();
    var e = new THREE.Euler().setFromQuaternion(xrCam.quaternion, 'YXZ');
    root.rotation.set(0, e.y, 0);
    root.position.copy(xrCam.position);
    flash('Recentred');
  }
  session.addEventListener('select', togglePlay);
  // Headset sleep / system menu: the session goes hidden and stops
  // rendering. Show the status bar again when it comes back.
  session.addEventListener('visibilitychange', function() {
    plLog('vr visibility ' + session.visibilityState + ' t=' + (video.currentTime || 0).toFixed(1) + ' paused=' + video.paused);
    if (session.visibilityState === 'visible') { hudLast = ''; flash('Welcome back'); }
  });
  // The stall watchdog (guardVideoStall) reports reconnects here.
  video._fbOnReconnect = function(on) {
    if (on) { hudMsg = 'Reconnecting…'; hudUntil = performance.now() + 60000; }
    else flash('Reconnected');
  };
  session.addEventListener('squeeze', function() { swap = !swap; build(); flash(swap ? 'Eyes swapped' : 'Eyes normal'); });

  // Thumbstick / face buttons: edge-detected per frame.
  var padPrev = {};
  function pollPads() {
    session.inputSources.forEach(function(src, i) {
      var gp = src.gamepad;
      if (!gp) return;
      var key = src.handedness + i;
      var prev = padPrev[key] || {x: 0, a: false, b: false, s: false};
      var ax = gp.axes.length >= 4 ? gp.axes[2] : (gp.axes[0] || 0);
      var ay = gp.axes.length >= 4 ? gp.axes[3] : (gp.axes[1] || 0);
      var left = src.handedness === 'left';
      // Left stick X is the depth shift on flat screens; seek otherwise.
      // Only the stick's dominant axis counts, so diagonals don't do two things.
      var horiz = Math.abs(ax) >= Math.abs(ay);
      var bx = horiz && Math.abs(ax) > 0.7 ? Math.sign(ax) : 0;
      if (!(flat && left) && bx && bx !== prev.x) seek(bx * 10);
      if (flat) {
        // Continuous while held; stick forward (ay < 0) = farther / bigger.
        var changed = false;
        if (!horiz && Math.abs(ay) > 0.3) {
          if (left) cal.fov = Math.max(20, Math.min(110, cal.fov - ay * 0.6));
          else cal.dist = Math.max(0.5, Math.min(20, cal.dist * (1 - ay * 0.012)));
          changed = true;
        }
        if (left && horiz && Math.abs(ax) > 0.3) {
          cal.shift = Math.max(-6, Math.min(6, cal.shift + ax * 0.04));
          changed = true;
        }
        var sBtn = !!(gp.buttons[3] && gp.buttons[3].pressed);
        if (sBtn && !prev.s) { cal = Object.assign({}, CAL0); changed = true; }
        if (changed) { layoutFlat(); calSave(); flash(calText()); }
        prev.s = sBtn;
      }
      var aBtn = !!(gp.buttons[4] && gp.buttons[4].pressed);
      var bBtn = !!(gp.buttons[5] && gp.buttons[5].pressed);
      if (aBtn && !prev.a) recentre();
      if (bBtn && !prev.b) { userExit = true; session.end(); return; }
      padPrev[key] = {x: bx, a: aBtn, b: bBtn, s: !!prev.s};
    });
  }

  var onMeta = function() { build(); };
  video.addEventListener('loadedmetadata', onMeta);
  build();
  var HELP = 'Trigger play/pause · R-stick ←→ seek, ↑↓ distance · L-stick ↑↓ size, ←→ depth · click stick reset · A recentre · B exit';
  flash(HELP);
  hudUntil = performance.now() + 6000;

  var recentred = false, userExit = false;
  renderer.setAnimationLoop(function() {
    if (video.readyState >= 2) tex.needsUpdate = true;
    pollPads();
    drawHud();
    renderer.render(scene, camera);
    if (!recentred && renderer.xr.isPresenting) {
      // The XR camera has a real head pose once a frame has rendered: put
      // the screen where the user is looking.
      recentred = true;
      recentre();
      hudMsg = HELP;
    }
  });
  session.addEventListener('end', function() {
    plLog('vr session end user=' + userExit + ' t=' + (video.currentTime || 0).toFixed(1));
    video._fbOnReconnect = null;
    // Ended by the system (headset slept, tracking lost, ...) rather than
    // the B button: don't keep playing to a headset nobody is looking at.
    if (!userExit && !video.paused) video.pause();
    renderer.setAnimationLoop(null);
    video.removeEventListener('loadedmetadata', onMeta);
    eyes.forEach(function(m) { m.geometry.dispose(); m.material.dispose(); });
    hud.geometry.dispose(); hud.material.dispose(); hudTex.dispose();
    tex.dispose();
    renderer.dispose();
    canvas.remove();
    _vrSession = null;
  });
  renderer.xr.setSession(session);
}
</script>
`
