import * as T from './vendor/three.module.js';

const duration = 2.15;
const smooth = T.MathUtils.smoothstep;

function capture(actor) {
  // Characters use unit cubes; copy transforms without retaining actor-owned resources.
  const parts = [], bounds = new T.Box3(), unit = new T.Box3(new T.Vector3(-.5, -.5, -.5), new T.Vector3(.5, .5, .5));
  const matrix = new T.Matrix4(), colours = new Map();
  actor.marker.visible = false; actor.selection.visible = false;
  actor.root.updateWorldMatrix(true, true);
  actor.root.traverseVisible(mesh => {
    if (!mesh.isMesh) return;
    if (!colours.has(mesh.material)) {
      const colour = mesh.material.color.clone(), image = mesh.material.map?.image;
      if (image) {
        const pixel = image.getContext('2d').getImageData(0, 0, 1, 1).data;
        colour.multiply(new T.Color().setRGB(pixel[0] / 255, pixel[1] / 255, pixel[2] / 255, T.SRGBColorSpace));
      }
      colours.set(mesh.material, colour);
    }
    for (let i = 0; i < (mesh.isInstancedMesh ? mesh.count : 1); i++) {
      if (mesh.isInstancedMesh) {mesh.getMatrixAt(i, matrix); matrix.premultiply(mesh.matrixWorld);}
      else matrix.copy(mesh.matrixWorld);
      const position = new T.Vector3(), rotation = new T.Quaternion(), scale = new T.Vector3();
      matrix.decompose(position, rotation, scale);
      parts.push({position, rotation, scale, colour: colours.get(mesh.material)});
      bounds.union(unit.clone().applyMatrix4(matrix));
    }
  });
  const origin = bounds.getCenter(new T.Vector3());
  origin.y = actor.root.getWorldPosition(new T.Vector3()).y;
  parts.forEach(part => part.position.sub(origin));
  const size = bounds.getSize(new T.Vector3());
  return {parts, origin, height: bounds.max.y - origin.y, radius: Math.max(.7, size.x * .55, size.z * .55)};
}

export function createOrbitalDepartures(scene) {
  const active = new Map();
  const cube = new T.BoxGeometry(1, 1, 1), column = new T.CylinderGeometry(1, 1, 1, 32, 1, true), hoop = new T.TorusGeometry(1, .022, 6, 48);
  const mint = new T.Color('#a3ffdc'), matrix = new T.Matrix4(), position = new T.Vector3(), scale = new T.Vector3(), rotation = new T.Quaternion();

  function member(actor, materials) {
    const {parts, origin, height, radius} = capture(actor), root = new T.Group();
    root.position.copy(origin);
    const body = new T.InstancedMesh(cube, materials.body, parts.length);
    body.frustumCulled = false;
    parts.forEach((part, i) => {
      body.setColorAt(i, part.colour);
      body.setMatrixAt(i, matrix.compose(part.position, part.rotation, part.scale));
    });
    root.add(body);
    const beamHeight = Math.max(7, height + 4);
    const beam = new T.Mesh(column, materials.beam), core = new T.Mesh(column, materials.core);
    beam.scale.set(radius, beamHeight, radius); core.scale.set(radius * .72, beamHeight, radius * .72);
    beam.position.y = core.position.y = beamHeight / 2;
    root.add(beam, core);
    const rings = [0, 1, 2].map(() => {
      const ring = new T.Mesh(hoop, materials.ring);
      ring.rotation.x = Math.PI / 2; root.add(ring); return ring;
    });
    const particles = new T.InstancedMesh(cube, materials.particle, 64);
    particles.frustumCulled = false;
    for (let i = 0; i < particles.count; i++) particles.setColorAt(i, parts[i % parts.length].colour.clone().lerp(mint, .7));
    root.add(particles);
    return {id: actor.data.id, root, parts, body, beam, core, rings, particles, height, radius};
  }

  function start(sessionId, actors, time) {
    const glow = (opacity, colour = '#a3ffdc') => new T.MeshBasicMaterial({color: colour, transparent: true, opacity, depthWrite: false, blending: T.AdditiveBlending, side: T.DoubleSide});
    const materials = {
      body: new T.MeshStandardMaterial({roughness: .8, transparent: true, emissive: '#83e7c4', emissiveIntensity: 0}),
      beam: glow(0), core: glow(0, '#e4fff0'), ring: glow(0), particle: glow(0, '#ffffff'),
    };
    const members = actors.map(actor => member(actor, materials)), root = new T.Group();
    root.name = 'orbital-departure';
    members.forEach(item => root.add(item.root));
    scene.add(root); active.set(sessionId, {root, members, materials, startedAt: time});
  }

  function cancel(sessionId) {
    const effect = active.get(sessionId); if (!effect) return;
    scene.remove(effect.root);
    effect.root.traverse(mesh => {if (mesh.isInstancedMesh) mesh.dispose();});
    Object.values(effect.materials).forEach(material => material.dispose());
    active.delete(sessionId);
  }

  function update(time) {
    for (const [sessionId, effect] of active) {
      const age = time - effect.startedAt;
      if (age >= duration) {cancel(sessionId); continue;}
      const envelope = smooth(age, 0, .22) * (1 - smooth(age, 1.65, duration));
      effect.materials.beam.opacity = envelope * .13;
      effect.materials.core.opacity = envelope * .09;
      effect.materials.ring.opacity = envelope * .9;
      effect.materials.particle.opacity = smooth(age, .4, .7) * (1 - smooth(age, 1.65, 2));
      effect.materials.body.opacity = 1 - smooth(age, 1.1, 1.65);
      effect.materials.body.emissiveIntensity = envelope * .65;
      for (const item of effect.members) {
        const lift = smooth(age, .22, 1.7) * 2.6;
        item.parts.forEach((part, i) => {
          const level = T.MathUtils.clamp(part.position.y / item.height, 0, 1);
          const dissolve = smooth(age, .55 + level * .35, 1.25 + level * .35);
          position.copy(part.position);
          position.y += lift + dissolve * dissolve * 2;
          position.x += Math.sin(i * 2.4 + age * 4) * dissolve * .16;
          scale.copy(part.scale).multiplyScalar(1 - dissolve);
          item.body.setMatrixAt(i, matrix.compose(position, part.rotation, scale));
        });
        item.body.instanceMatrix.needsUpdate = true;
        const width = smooth(age, 0, .2) * (1 - smooth(age, 1.7, duration));
        item.beam.scale.x = item.beam.scale.z = item.radius * width;
        item.core.scale.x = item.core.scale.z = item.radius * .72 * width;
        item.rings.forEach((ring, i) => {
          const scan = i ? smooth(age, .12 + i * .12, 1.65 + i * .1) : 0;
          ring.position.y = .04 + scan * (item.height + 3);
          ring.scale.setScalar(item.radius * width * (i ? 1 - scan * .35 : 1.08));
        });
        for (let i = 0; i < item.particles.count; i++) {
          const phase = (i * .618034) % 1, progress = smooth(age, .4 + phase * .2, 1.4 + phase * .6);
          const angle = i * 2.39996 + progress * 3, radius = item.radius * (.25 + phase * .45) * (1 - progress * .7);
          position.set(Math.cos(angle) * radius, phase * item.height + progress * 5.5, Math.sin(angle) * radius);
          scale.setScalar((.035 + (i % 4) * .014) * Math.sin(progress * Math.PI));
          rotation.setFromAxisAngle(T.Object3D.DEFAULT_UP, angle);
          item.particles.setMatrixAt(i, matrix.compose(position, rotation, scale));
        }
        item.particles.instanceMatrix.needsUpdate = true;
      }
    }
  }

  function dispose() {
    for (const id of active.keys()) cancel(id);
    cube.dispose(); column.dispose(); hoop.dispose();
  }
  return {active, start, cancel, update, dispose};
}
