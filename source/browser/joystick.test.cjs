const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

// Run the actual page script with a minimal DOM and an observable emulator key bus.
function page() {
  const html = fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8');
  const script = html.match(/<script>([\s\S]*?)<\/script>/)[1];
  const elements = new Map(), events = [], pressed = new Set();
  function element() {
    const result = {
      hidden: false, value: '', dataset: {}, children: [], listeners: new Map(),
      classList: { add() {}, remove() {}, toggle() {} },
      style: { setProperty() {} },
      setAttribute() {}, append(...children) {this.children.push(...children)}, blur() {}, setPointerCapture() {},
      getBoundingClientRect: () => ({ left: 0, top: 0, width: 160, height: 160 }),
      getContext: () => ({ createImageData: () => ({ data: new Uint8Array(320 * 320 * 4) }) }),
      addEventListener(type, handler) { this.listeners.set(type, handler); },
    };
    return result;
  }
  const document = {
    getElementById(id) { if (!elements.has(id)) elements.set(id, element()); return elements.get(id); },
    createElement: element, querySelectorAll: () => [],
  };
  const context = vm.createContext({ document, window: {}, WebAssembly: {}, Uint8Array, Map, Set,
    Math, requestAnimationFrame() {}, addEventListener() {}, Go: class {},
    fetch: async () => ({ ok: false }),
    galKey(key, down) { events.push([key, down]); if (down) pressed.add(key); else pressed.delete(key); },
  });
  vm.runInContext(script, context);
  context.window.galReady();
  const get = id => document.getElementById(id);
  const send = (id, type, pointerId, x = 80, y = 80) => get(id).listeners.get(type)({pointerId, button: 0, clientX: x, clientY: y, preventDefault() {}});
  return { get, send, pressed, events };
}

test('joystick is selectable; all eight directions and center map to the cursor keys', () => {
  const { get, send, pressed } = page();
  get('joystick-toggle').onclick();
  assert.equal(get('keyboard').hidden, true);
  assert.equal(get('stick-zone').hidden, false);
  send('stick','pointerdown',1,80,20); assert.deepEqual([...pressed],['UP']);
  const sectors = [[140,20,['UP','RIGHT']],[140,80,['RIGHT']],[140,140,['DOWN','RIGHT']],[80,140,['DOWN']],[20,140,['DOWN','LEFT']],[20,80,['LEFT']],[20,20,['UP','LEFT']],[80,80,[]]];
  for(const [x,y,keys] of sectors){send('stick','pointermove',1,x,y);assert.deepEqual([...pressed].sort(),keys.sort());}
  send('stick','pointermove',1,140,80);
  send('stick','pointerup',1); assert.equal(pressed.size,0);
  get('joystick-toggle').onclick(); assert.equal(get('keyboard').hidden,false);assert.equal(get('stick-zone').hidden,true);
});

test('fire and directional input work together and release independently',()=>{
  const {get,send,pressed}=page();get('joystick-toggle').onclick();
  send('fire-zone','pointerdown',2);send('stick','pointerdown',3,20,80);
  assert.deepEqual([...pressed].sort(),['LEFT','SPACE']);
  send('fire-zone','pointerup',2);assert.deepEqual([...pressed],['LEFT']);
  send('stick','pointercancel',3);assert.equal(pressed.size,0);
  send('fire-zone','pointerdown',4);send('stick','pointerdown',5,140,80);
  get('joystick-toggle').onclick();assert.equal(pressed.size,0);
});

test('left display half fires in joystick mode; right half does not',()=>{
  const {get,send,pressed}=page();
  send('screen','pointerdown',1,20,80);assert.equal(pressed.size,0);
  get('joystick-toggle').onclick();
  send('screen','pointerdown',2,140,80);assert.equal(pressed.size,0);
  send('screen','pointerdown',3,20,80);assert.deepEqual([...pressed],['SPACE']);
  send('screen','pointerup',3);assert.equal(pressed.size,0);
});

test('keyboard has a wide spacebar and inverted-T cursor cluster; holding keys does not open a menu',()=>{
  const {get,pressed}=page();
  const keyboard=get('keyboard'), gameRow=keyboard.children.at(-1);
  assert.equal(gameRow.className,'game-key-row');
  const [space,cluster]=gameRow.children;
  assert.equal(space.dataset.key,'SPACE');assert.match(space.className,/spacebar/);
  assert.equal(cluster.className,'cursor-cluster');
  assert.deepEqual(cluster.children.map(b=>b.dataset.key),['UP','LEFT','DOWN','RIGHT']);
  const [up]=cluster.children;
  up.onpointerdown({button:0,pointerId:1,preventDefault(){}});
  space.onpointerdown({button:0,pointerId:2,preventDefault(){}});
  assert.deepEqual([...pressed].sort(),['SPACE','UP']);
  for(const area of [keyboard,get('display')])for(const event of ['contextmenu','selectstart','dragstart']){
    let prevented=false;area.listeners.get(event)({preventDefault(){prevented=true}});assert.equal(prevented,true);
  }
  assert.deepEqual([...pressed].sort(),['SPACE','UP']);
  up.onpointerup({pointerId:1});space.onpointerup({pointerId:2});assert.equal(pressed.size,0);
});
