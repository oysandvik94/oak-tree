const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const {chromium} = require('playwright');

// Use a private preview server; this fixture never loads the application or calls its APIs.
const stateDir = process.argv[2];
assert(stateDir, 'Pass the isolated office state directory.');
const {port} = JSON.parse(fs.readFileSync(path.join(stateDir, 'office.json'), 'utf8'));
const base = `http://127.0.0.1:${port}`;
const output = path.join(stateDir, 'characters');
fs.mkdirSync(output, {recursive: true});

(async () => {
  const browser = await chromium.launch({headless: true,
    executablePath: process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE || undefined,
    args: ['--no-sandbox', '--enable-unsafe-swiftshader']});
  try {
    const page = await browser.newPage({viewport: {width: 1600, height: 900}, deviceScaleFactor: 1});
    const errors = [], apiRequests = [];
    page.on('pageerror', error => errors.push(error.message));
    await page.route('**/api/**', route => {apiRequests.push(route.request().method()); return route.abort();});
    await page.route(base + '/', route => route.fulfill({contentType: 'text/html', body: `<!doctype html>
      <html lang="en"><meta charset="utf-8"><title>Oak Athletic · Modular characters</title>
      <style>*{box-sizing:border-box}body{margin:0;background:#e8e7df;color:#263c38;font-family:system-ui,sans-serif}
      header{height:125px;padding:25px 55px}small{color:#64776e;font-size:11px;letter-spacing:2px}h1{font:38px Georgia,serif;margin:8px 0}
      header p{margin:0;font-size:13px;color:#64776e}canvas{display:block;width:1600px;height:650px}
      footer{display:grid;grid-template-columns:repeat(4,1fr);padding:14px 35px;text-align:center}footer b{display:block;font:20px Georgia,serif}
      footer span{display:block;font-size:11px;line-height:1.6;color:#64776e;margin-top:5px}</style>
      <header><small>OAK ATHLETIC / MODULAR CHARACTER COLLECTION</small><h1>Every look, assembled from parts</h1>
      <p>Stable seeded identities · coordinated wardrobes · compatible accessories · rare playful details</p></header>
      <canvas></canvas><footer></footer></html>`}));
    await page.goto(base + '/');
    const initialize = () => page.evaluate(async () => {
      const T = await import('/assets/gym/vendor/three.module.js');
      const {RoomEnvironment} = await import('/assets/gym/vendor/RoomEnvironment.js');
      const {createGymArt} = await import('/assets/gym/art.js');
      const {characterAssets, characterProfile} = await import('/assets/gym/character-catalog.js');
      const {gymPose, applyGymPose} = await import('/assets/gym/motion.js');
      const {exercises} = await import('/assets/gym/exercises.js');
      const check = (condition, message) => {if (!condition) throw Error(message);};
      const renderer = new T.WebGLRenderer({canvas: document.querySelector('canvas'), antialias: true, preserveDrawingBuffer: true});
      renderer.setSize(1600, 650); renderer.setPixelRatio(1);
      renderer.shadowMap.enabled = true; renderer.shadowMap.type = T.PCFSoftShadowMap;
      renderer.toneMapping = T.NeutralToneMapping;
      const scene = new T.Scene(); scene.background = new T.Color('#eeede7');
      const generator = new T.PMREMGenerator(renderer), environment = new RoomEnvironment();
      const env = generator.fromScene(environment, .04); environment.dispose(); generator.dispose();
      scene.environment = env.texture; scene.environmentIntensity = .3;
      scene.add(new T.HemisphereLight('#cfdeee', '#453d37', 1.05));
      const sun = new T.DirectionalLight('#fff5e7', 3); sun.position.set(-6, 12, 10); sun.castShadow = true;
      sun.shadow.mapSize.set(1024, 1024); sun.shadow.normalBias = .025;
      Object.assign(sun.shadow.camera, {left: -9, right: 9, top: 6, bottom: -6}); scene.add(sun);
      const fill = new T.DirectionalLight('#9fc5e4', .7); fill.position.set(7, 5, -5); scene.add(fill);
      const camera = new T.OrthographicCamera(-5.8, 5.8, 2.356, -2.356, .1, 100);
      camera.position.set(4.8, 4.6, 13); camera.lookAt(0, 1.25, 0);
      const art = createGymArt();
      const floor = new T.Mesh(new T.PlaneGeometry(200, 200), new T.MeshStandardMaterial({color: '#eeede7', roughness: 1}));
      floor.rotation.x = -Math.PI / 2; floor.position.y = -.11; floor.receiveShadow = true; scene.add(floor);
      for (let i = 0; i < 4; i++) {
        const plinth = new T.Mesh(new T.BoxGeometry(1.65, .10, 1.45), new T.MeshStandardMaterial({color: '#d8ddd1', roughness: .95}));
        plinth.position.set((i - 1.5) * 2.5, -.055, 0); plinth.receiveShadow = true; scene.add(plinth);
      }
      const slots = Object.keys(characterAssets), required = new Set(slots.flatMap(slot => characterAssets[slot].map(a => slot + ':' + a.id)));
      const ids = [];
      for (let id = 0; id < 8192 && required.size; id++) {
        const p = characterProfile(id);
        if (slots.some(slot => required.has(slot + ':' + p[slot]))) {
          ids.push(id); slots.forEach(slot => required.delete(slot + ':' + p[slot]));
        }
      }
      check(!required.size, 'Some catalog entries have no representative.');
      const signatures = new Map(); let models = [];
      function signature(model) {
        const parts = [];
        model.root.traverse(o => parts.push([o.type, o.position.toArray(), o.rotation.toArray(), o.scale.toArray(),
          o.isInstancedMesh ? Array.from(o.instanceMatrix.array) : null, o.material?.color.getHex(), o.material?.map?.image.toDataURL()]));
        return JSON.stringify([model.profile, parts]);
      }
      function make(id) {
        const model = art.actor(id), value = signature(model);
        if (signatures.has(id)) check(signatures.get(id) === value, 'Rebuild changed geometry or fabric: ' + id);
        signatures.set(id, value); return model;
      }
      function clear() {for (const model of models) {scene.remove(model.root); model.dispose();} models = [];}
      function draw(ids, angle = .1, routine = 'standing') {
        clear();
        const footer = document.querySelector('footer'); footer.replaceChildren();
        ids.forEach((id, index) => {
          const model = make(id), p = model.profile; model.root.position.set((index - 1.5) * 2.5, .025, 0); model.root.rotation.y = angle;
          const options = routine === 'standing' ? {still: true} : routine === 'seated' ? {seated: true} : routine === 'carry' ? {walking: true, loading: {stage: 'carry'}} : {equipment: routine, equipmentTime: 2.5};
          applyGymPose(model, gymPose(routine === 'seated' ? 'ready' : routine === 'standing' ? 'unknown' : 'working', id, 2.5, options));
          scene.add(model.root); models.push(model);
          const card = document.createElement('div'), title = document.createElement('b'), details = document.createElement('span');
          title.textContent = p.hair + ' / ' + p.top;
          details.textContent = `${p.build} · ${p.bottom} · ${p.footwear} | ${p.headwear} · ${p.emblem} | seed ${id}${p.playful ? ' · playful' : ''}`;
          card.append(title, details); footer.append(card);
        });
        renderer.render(scene, camera);
        return {calls: renderer.info.render.calls, textures: renderer.info.memory.textures};
      }
      function verifyResources() {
        draw([ids[0], ids[1]]);
        const [removed, survivor] = models, shared = new Set(), instances = [];
        removed.root.traverse(o => {if (o.isInstancedMesh) instances.push(o); if (o.material && o.material !== removed.shirt) shared.add(o.material);});
        let sharedDisposed = 0, instancesDisposed = 0, materialDisposed = 0, textureDisposed = 0;
        const onShared = () => sharedDisposed++;
        shared.forEach(material => material.addEventListener('dispose', onShared)); art.unit.addEventListener('dispose', onShared);
        instances.forEach(mesh => mesh.addEventListener('dispose', () => instancesDisposed++));
        removed.shirt.addEventListener('dispose', () => materialDisposed++); removed.shirt.map.addEventListener('dispose', () => textureDisposed++);
        check(removed.shirt !== survivor.shirt && removed.shirt.map !== survivor.shirt.map, 'Owned shirt resources are shared.');
        scene.remove(removed.root); removed.dispose(); models.shift(); renderer.render(scene, camera);
        check(instancesDisposed === instances.length && materialDisposed === 1 && textureDisposed === 1, 'Owned resources were not released.');
        check(sharedDisposed === 0, 'Actor removal disposed shared geometry or materials.');
        shared.forEach(material => material.removeEventListener('dispose', onShared)); art.unit.removeEventListener('dispose', onShared);
        clear(); renderer.render(scene, camera); const baseline = renderer.info.memory.textures;
        for (let i = 0; i < 3; i++) {draw(ids.slice(0, 4)); clear(); renderer.render(scene, camera); check(renderer.info.memory.textures === baseline, 'Texture memory grows on re-add.');}
        return {instances: instances.length, textureBaseline: baseline};
      }
      function verifyPoses() {
        const modes = [...Object.keys(exercises), 'seated', 'carry', 'running', 'partner']; let count = 0;
        for (const id of ids) {
          const model = make(id);
          for (const mode of modes) {
            const options = mode === 'seated' ? {seated: true} : mode === 'carry' ? {walking: true, loading: {stage: 'carry'}}
              : mode === 'running' ? {walking: true} : mode === 'partner' ? {partnerMoment: {type: 'fist-bump', hand: 0, startedAt: 0, duration: 4, target: [-.5, .4, .4]}}
              : exercises[mode].equipment ? {equipment: mode, equipmentTime: 2.5} : {floorExercise: mode};
            applyGymPose(model, gymPose(mode === 'seated' ? 'ready' : mode === 'running' ? 'question' : 'working', id, 2.5, options));
            model.root.updateMatrixWorld(true);
            model.root.traverse(part => check(part.matrixWorld.elements.every(Number.isFinite), 'Invalid pose transform: ' + mode + '/' + id)); count++;
          }
          model.dispose();
        }
        return count;
      }
      function fingerprints(ids) {
        return ids.map(id => {
          const model = make(id); model.dispose();
          let hash = 2166136261;
          for (const char of signatures.get(id)) hash = Math.imul(hash ^ char.charCodeAt(0), 16777619);
          return hash >>> 0;
        });
      }
      window.characterStudy = {draw, verifyResources, verifyPoses, fingerprints};
      return {ids, profiles: ids.map(id => ({id, ...characterProfile(id)})), catalogEntries: slots.reduce((n, slot) => n + characterAssets[slot].length, 0)};
    });
    const fixtures = await initialize();
    const fingerprints = await page.evaluate(ids => window.characterStudy.fingerprints(ids), fixtures.ids);
    const resources = await page.evaluate(() => window.characterStudy.verifyResources());
    const poses = await page.evaluate(() => window.characterStudy.verifyPoses());
    let maxCalls = 0;
    for (let offset = 0; offset < fixtures.ids.length; offset += 4) {
      const ids = fixtures.ids.slice(offset, offset + 4), batch = Math.floor(offset / 4) + 1;
      for (const [view, angle] of [['front', .1], ['side', Math.PI / 2 + .1], ['rear', Math.PI + .1]]) {
        const info = await page.evaluate(({ids, angle}) => window.characterStudy.draw(ids, angle), {ids, angle});
        maxCalls = Math.max(maxCalls, info.calls);
        await page.screenshot({path: path.join(output, `${view}-${batch}.png`)});
      }
    }
    const special = fixtures.profiles.filter(p => p.playful).slice(0, 4).map(p => p.id);
    for (const routine of ['standing', 'seated', 'bench-press', 'squat-rack', 'carry']) {
      await page.evaluate(({ids, routine}) => window.characterStudy.draw(ids, Math.PI / 2 + .1, routine), {ids: special, routine});
      await page.screenshot({path: path.join(output, `poses-${routine}.png`)});
    }
    await page.reload();
    const reloaded = await initialize();
    assert.deepEqual(reloaded, fixtures, 'Reload changed the generated profiles.');
    assert.deepEqual(await page.evaluate(ids => window.characterStudy.fingerprints(ids), fixtures.ids), fingerprints, 'Reload changed geometry or fabric.');
    assert.deepEqual(errors, [], 'Browser errors occurred.');
    assert.deepEqual(apiRequests, [], 'The standalone character fixture called an application API.');
    fs.writeFileSync(path.join(output, 'fixtures.json'), JSON.stringify(fixtures, null, 2));
    console.log(JSON.stringify({models: fixtures.ids.length, catalogEntries: fixtures.catalogEntries, poses, resources, maxCalls, output}));
  } finally {await browser.close();}
})().catch(error => {console.error(error); process.exitCode = 1;});
