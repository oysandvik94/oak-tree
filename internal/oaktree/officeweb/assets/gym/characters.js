import {characterAssets, characterBuilds, characterProfile} from './character-catalog.js';

function fabricTone(colour, amount) {
  return '#' + colour.slice(1).match(/../g).map(channel => {
    const value = parseInt(channel, 16);
    return Math.round(amount > 0 ? value + (255 - value) * amount : value * (1 + amount)).toString(16).padStart(2, '0');
  }).join('');
}

export function createGymCharacter(art, identity) {
  const {box, group, mat, textured, dumbbell} = art;
  const profile = characterProfile(identity), build = characterBuilds[profile.build];
  const asset = slot => characterAssets[slot].find(part => part.id === profile[slot]);
  const top = asset('top'), bottom = asset('bottom'), footwearAsset = asset('footwear');
  const hairAsset = asset('hair'), headwearAsset = asset('headwear'), faceAsset = asset('face'), emblemAsset = asset('emblem');
  const faceWidth = build.face + faceAsset.width, jawWidth = build.jaw + faceAsset.jaw;
  const headTop = Math.max(hairAsset.height, headwearAsset.height || 0,
    profile.headwear === 'sprout-band' ? hairAsset.height + .15 : 0);
  const [base, shade, highlight, cheek, lip] = profile.complexion;
  const [jersey, accent, trousers, footwear] = profile.kit;
  const shirt = textured([jersey, jersey, fabricTone(jersey, .1), fabricTone(jersey, -.08)], 'cloth');
  const skin = mat(base), skinShade = mat(shade), skinLight = mat(highlight);
  const hair = mat(profile.hairColours[0]), hairLight = mat(profile.hairColours[1]);
  const trim = mat(accent), pants = mat(trousers), shoes = mat(footwear);
  const cream = mat('#e2dcc7'), sole = mat('#d3d4be'), ink = mat('#2d3936');
  const root = group(), body = group(0, 0, 0, root), torso = group(0, .92, 0, body);
  const cube = (parent, w, h, d, x, y, z, material) => box(w, h, d, x, y, z, material, parent);
  const stripe = (parent, w, x, y, z, material = trim) => cube(parent, w, .022, .015, x, y, z, material);
  const sleeved = top.sleeves !== 'bare', longSleeves = top.sleeves === 'long';
  const shadeCloth = mat(fabricTone(jersey, -.18));

  function garment() {
    const roomy = ['hoodie', 'windbreaker', 'varsity', 'overshirt'].includes(profile.top) ? .08 : 0;
    const chest = build.chest + roomy, waist = build.waist + roomy;
    cube(torso, waist, .25, .37, 0, .095, 0, shirt);
    cube(torso, (chest + waist) / 2, .25, .4, 0, .34, 0, shirt);
    cube(torso, chest, .3, .43, 0, .61, 0, shirt);
    cube(torso, chest * .82, .10, .36, 0, .79, -.015, shirt);
    cube(torso, waist + .018, .045, .39, 0, .025, 0, profile.top === 'tee' ? shadeCloth : trim);
    const neckRise = build.neck - .8;
    cube(torso, .25, .16 + neckRise, .27, 0, .82 + neckRise / 2, 0, skin);
    for (const side of [-1, 1]) {
      cube(torso, .018, .44, .018, side * ((waist + chest) / 4 - .025), .31, .207, trim);
    }
    if (!sleeved) {
      for (const side of [-1, 1]) cube(torso, .10, .17, .45, side * chest * .36, .75, -.005, trim);
      stripe(torso, .27, 0, .77, .223);
      if (profile.top === 'tank') {
        for (let i = 0; i < 7; i++) {
          if (emblemAsset.playful && i > 0 && i < 6) continue;
          cube(torso, .008, .42, .007, (i - 3) * waist / 8, .43, .222, trim);
        }
      }
      if (profile.top === 'racer') {
        cube(torso, .22, .36, .018, 0, .58, -.225, trim);
        for (const side of [-1, 1]) {
          const strap = cube(torso, .095, .32, .018, side * .12, .73, -.226, trim);
          strap.rotation.z = side * -.35;
        }
      }
    } else {
      cube(torso, .29, .055, .29, 0, .827, .005, profile.top === 'tee' ? shadeCloth : trim);
      cube(torso, .21, .06, .22, 0, .853, .008, skin);
    }
    if (profile.top === 'zip' || profile.top === 'windbreaker') {
      cube(torso, .018, .76, .014, 0, .41, .224, cream);
      cube(torso, .04, .07, .022, .01, .64, .24, ink);
      for (const side of [-1, 1]) {
        const collar = cube(torso, .16, .14, .065, side * .105, .805, .15, trim);
        collar.rotation.z = side * .22;
        const pocket = cube(torso, .16, .018, .015, side * waist * .28, .20, .211, trim);
        pocket.rotation.z = side * .2;
      }
    } else if (profile.top === 'hoodie') {
      cube(torso, .46, .20, .17, 0, .83, -.18, shirt);
      cube(torso, .30, .12, .08, 0, .88, -.11, ink);
      for (const side of [-1, 1]) cube(torso, .017, .23, .018, side * .11, .65, .228, cream);
      cube(torso, waist * .65, .16, .035, 0, .23, .213, shirt);
      stripe(torso, waist * .55, 0, .16, .235);
    }
    if (profile.top === 'windbreaker') {
      for (const side of [-1, 1]) {
        const panel = cube(torso, chest * .43, .14, .025, side * chest * .25, .56, .222, trim);
        panel.rotation.z = side * -.18;
      }
      cube(torso, chest * .84, .10, .018, 0, .74, -.226, trim);
    }
    if (['polo', 'varsity', 'overshirt'].includes(profile.top)) {
      const polo = profile.top === 'polo';
      cube(torso, .045, polo ? .22 : .73, .018, 0, polo ? .66 : .40, .23, shadeCloth);
      for (let i = 0; i < (polo ? 2 : 5); i++) cube(torso, .022, .022, .012, 0, .71 - i * (polo ? .075 : .14), .247, cream);
      for (const side of [-1, 1]) {
        const collar = cube(torso, .15, .12, .06, side * .10, .80, .16, profile.top === 'varsity' ? trim : shirt);
        collar.rotation.z = side * .24;
      }
      if (profile.top === 'overshirt') for (const side of [-1, 1]) {
        cube(torso, chest * .26, .17, .025, side * chest * .28, .53, .225, shadeCloth);
        cube(torso, chest * .28, .045, .025, side * chest * .28, .61, .244, trim);
        cube(torso, .02, .02, .015, side * chest * .28, .59, .262, cream);
      }
      if (profile.top === 'varsity') {
        for (const y of [.055, .09]) stripe(torso, waist, 0, y, .208, ink);
        cube(torso, .065, .13, .018, -chest * .26, .59, .229, trim);
        cube(torso, .12, .035, .018, -chest * .22, .54, .23, trim);
      }
    }
    if (profile.top === 'knit') for (let col = -2; col <= 2; col++) {
      if (emblemAsset.playful && Math.abs(col) < 2) continue;
      for (let row = 0; row < 5; row++) {
        const stitch = cube(torso, .012, .055, .012, col * waist / 6 + (row % 2 ? .012 : -.012), .24 + row * .085, .217, trim);
        stitch.rotation.z = row % 2 ? .35 : -.35;
      }
    }
    if (profile.top === 'baseball' && !emblemAsset.playful) {
      cube(torso, .09, .22, .018, -.10, .52, .228, trim);
      for (const y of [.41, .52, .63]) stripe(torso, .12, .065, y, .231, trim);
      cube(torso, .025, .24, .015, .12, .52, .232, trim);
    }
    if (profile.emblem !== 'none' && !emblemAsset.playful) {
      const badge = group(chest * .25, .61, .227, torso);
      if (profile.emblem === 'oak') {
        cube(badge, .075, .042, .012, 0, .012, 0, cream);
        cube(badge, .042, .075, .014, 0, .012, 0, cream);
        cube(badge, .015, .04, .015, 0, -.035, 0, trim);
      } else if (profile.emblem === 'bars') {
        for (let i = 0; i < 3; i++) cube(badge, .018, .035 + i * .018, .012, (i - 1) * .028, 0, 0, cream);
      } else if (profile.emblem === 'stripe') {
        stripe(badge, .09, 0, 0, 0, cream);
        stripe(badge, .06, 0, -.035, 0, cream);
      } else if (profile.emblem === 'mountain') {
        for (let i = -2; i <= 2; i++) cube(badge, .022, .025 * (3 - Math.abs(i)), .014, i * .022, -.015, 0, cream);
        cube(badge, .025, .02, .018, 0, .02, .008, trim);
      } else if (profile.emblem === 'bolt') {
        for (let i = 0; i < 4; i++) cube(badge, .045, .028, .014, (i < 2 ? -.018 : .018), .04 - i * .026, 0, cream);
      }
    }
    if (emblemAsset.playful) graphic();
    stripe(torso, .13, -waist * .25, .10, .20, cream);
    for (let i = 0; i < 9; i++) cube(torso, .009, .008, .008, (i - 4) * waist / 11, .058, .2, cream);
  }

  function graphic() {
    const patterns = {
      duck: ['   aa    ', '  aaaa   ', '  aaxa bb', '   aaa bb', ' aaaaaa  ', 'aaaaaaaa ', ' aaaaaa  ', '  c  c   '],
      planet: ['   aaa   ', ' aaaaaaa ', 'aaabbbaaa', ' cbbaaac ', 'ccaaaacc ', ' ccccc   ', '  aaa    '],
      mushroom: ['   bbb   ', '  bbabb  ', ' bbbbbbb ', 'bbbabbabb', ' bbbbbbb ', '   aaa   ', '   axa   ', '  aaaaa  '],
      'pixel-cat': [' aa   aa ', ' aaaaaaa ', ' aaaaaaa ', ' aaxaxaa ', ' aacacaa ', '  aaaaa  ', '   ccc   '],
    };
    const colours = {
      duck: {a: mat('#d4b262'), b: mat('#b97947'), c: mat('#b97947'), x: ink},
      planet: {a: trim, b: cream, c: mat('#ba927b')},
      mushroom: {a: cream, b: mat('#ae685b'), x: ink},
      'pixel-cat': {a: trim, c: mat('#bc9290'), x: ink},
    };
    const rows = patterns[profile.emblem], size = .035;
    rows.forEach((row, y) => [...row].forEach((pixel, x) => {
      if (pixel === ' ') return;
      const py = .48 + ((rows.length - 1) / 2 - y) * size;
      const z = py > .46 ? .223 : py > .22 ? .208 : .193;
      cube(torso, size, size, .012, (x - (row.length - 1) / 2) * size, py, z, colours[profile.emblem][pixel]);
    }));
  }

  function hairstyle(head) {
    const w = faceWidth;
    const cap = () => {
      cube(head, w + .045, .14, .49, 0, .61, -.025, hair);
      cube(head, w - .035, .06, .43, 0, .70, -.04, hair);
      const swept = profile.hair === 'ponytail' || profile.hair === 'bun';
      cube(head, w + .015, swept ? .43 : .34, .085, 0, swept ? .355 : .40, -.24, hair);
      for (let i = 0; i < 4; i++) cube(head, .012, .21, .012, -.18 + i * .12, .42, -.289, hairLight);
    };
    const locks = (side, length = .28) => cube(head, .09, length, .37, side * w * .48, .57 - length / 2, -.075, hair);
    switch (profile.hair) {
      case 'buzz':
        cube(head, w + .018, .07, .47, 0, .575, -.01, hair);
        cube(head, w, .23, .06, 0, .42, -.23, hair);
        for (const side of [-1, 1]) cube(head, .035, .21, .34, side * w / 2, .43, -.055, hair);
        for (let i = 0; i < 6; i++) cube(head, .025, .008, .025, -.2 + i * .08, .614, -.08, hairLight);
        break;
      case 'crew':
        cube(head, w + .025, .11, .46, 0, .645, -.02, hair);
        cube(head, w - .02, .03, .40, 0, .705, -.02, hairLight);
        cube(head, w, .30, .06, 0, .43, -.235, hair);
        locks(-1, .15); locks(1, .15);
        break;
      case 'afro':
        cap();
        for (let row = 0; row < 5; row++) for (let col = 0; col < 7; col++) {
          const outer = Math.abs(col - 3) === 3 || Math.abs(row - 2) === 2;
          cube(head, .13, outer ? .17 : .22, .14, (col - 3) * (w + .15) / 7,
            outer ? .70 : .79, (row - 2) * .12 - .02, (col + row) % 5 ? hair : hairLight);
        }
        for (const side of [-1, 1]) cube(head, .13, .28, .36, side * (w / 2 + .04), .48, -.04, hair);
        break;
      case 'flat-top':
        cap();
        cube(head, w + .025, .20, .45, 0, .74, -.02, hair);
        cube(head, w, .03, .43, 0, .85, -.02, hairLight);
        for (let i = 0; i < 6; i++) cube(head, .025, .06, .014, -.21 + i * .085, .78, .215, hairLight);
        locks(-1, .15); locks(1, .15);
        break;
      case 'quiff':
        cap(); locks(-1, .16); locks(1, .16);
        for (let i = 0; i < 3; i++) {
          const sweep = cube(head, w - .02 - i * .055, .10, .16, -.025 + i * .025, .76 + i * .04, .16 - i * .09, i === 2 ? hairLight : hair);
          sweep.rotation.z = -.08;
        }
        break;
      case 'shag':
        cap();
        for (const side of [-1, 1]) for (let i = 0; i < 3; i++) {
          cube(head, .11, .44 + i * .035, .14, side * (w / 2 + .005), .32, -.17 + i * .14, i % 2 ? hairLight : hair);
        }
        for (let i = 0; i < 5; i++) cube(head, .13, .42, .09, -.24 + i * .12, .24 + (i % 2) * .03, -.25, i % 3 ? hair : hairLight);
        for (let i = 0; i < 5; i++) {
          const fringe = cube(head, .13, .17 + i % 2 * .05, .10, -.23 + i * .115, .55, .22, i % 3 ? hair : hairLight);
          fringe.rotation.z = -.12;
        }
        break;
      case 'sidecut':
        cube(head, w, .12, .45, 0, .60, -.02, hair);
        cube(head, w - .08, .17, .46, -.055, .70, -.02, hair);
        for (let i = 0; i < 5; i++) cube(head, .09, .065, .40, -.23 + i * .09, .77 + i * .006, -.02, i % 3 ? hair : hairLight);
        locks(-1, .24);
        for (let i = 0; i < 3; i++) cube(head, .014, .025, .17, w / 2 + .004, .41 + i * .065, -.04, hairLight);
        break;
      case 'twists':
        cap();
        for (let row = 0; row < 3; row++) for (let col = 0; col < 5; col++) {
          const x = (col - 2) * w / 5, z = (row - 1) * .14;
          cube(head, .09, .19, .09, x, .74, z, hair);
          cube(head, .065, .05, .065, x + .017, .84, z, (row + col) % 3 ? hair : hairLight);
        }
        locks(-1, .15); locks(1, .15);
        break;
      case 'twin-buns':
      case 'pigtails':
        cap(); locks(-1, .16); locks(1, .16);
        for (const side of [-1, 1]) {
          const x = side * (w / 2 + .035);
          if (profile.hair === 'twin-buns') {
            cube(head, .20, .20, .23, x, .76, -.06, hair);
            cube(head, .14, .04, .17, x, .875, -.06, hairLight);
            cube(head, .21, .035, .24, x, .67, -.06, trim);
          } else {
            cube(head, .15, .06, .18, x, .46, -.12, trim);
            for (let i = 0; i < 3; i++) cube(head, .14 - i * .02, .17, .15, x + side * i * .025, .36 - i * .12, -.12 + i * .02, i === 1 ? hairLight : hair);
          }
        }
        break;
      case 'bald':
        for (const side of [-1, 1]) {
          cube(head, .05, .13, .3, side * w * .49, .43, -.07, hair);
          cube(head, .05, .04, .23, side * w * .49, .51, -.09, hairLight);
        }
        break;
      case 'coils':
      case 'curls':
        cap();
        for (let row = 0; row < 4; row++) for (let col = 0; col < 5; col++) {
          const curl = cube(head, .11, .09 + (col + row) % 3 * .025, .12, (col - 2) * w / 5, .73, (row - 1.5) * .11 - .025, (col + row) % 4 ? hair : hairLight);
          if (profile.hair === 'curls') curl.rotation.y = (row % 2 ? 1 : -1) * .18;
        }
        locks(-1, .15); locks(1, .13);
        if (profile.hair === 'curls') for (const side of [-1, 1]) cube(head, .13, .12, .15, side * .22, .57, .19, hairLight);
        break;
      case 'pixie':
        cap(); locks(-1, .24); locks(1, .10);
        for (let i = 0; i < 4; i++) {
          const sweep = cube(head, .16, .08, .38, -.18 + i * .12, .72 - i * .012, -.03, i % 3 ? hair : hairLight);
          sweep.rotation.z = -.2;
        }
        cube(head, .18, .16, .08, -.18, .53, .22, hairLight).rotation.z = -.22;
        break;
      case 'part':
      case 'waves':
        cap(); locks(-1, .22); locks(1, .14);
        for (let i = 0; i < 5; i++) {
          const lock = cube(head, .13, .08, .4, -.22 + i * .10, .72 + Math.sin(i * .7) * .055, -.015, i % 3 ? hair : hairLight);
          lock.rotation.z = -.12;
        }
        cube(head, .13, .14, .09, -.2, .57, .21, hair);
        if (profile.hair === 'waves') for (let i = 0; i < 3; i++) cube(head, .28, .035, .08, -.04 + i * .04, .62 - i * .055, .23, i % 2 ? hair : hairLight);
        break;
      case 'bob':
        cap();
        for (const side of [-1, 1]) {
          cube(head, .12, .49, .43, side * (w / 2 + .005), .35, -.05, hair);
          cube(head, .08, .36, .05, side * (w / 2 + .068), .32, .06, hairLight);
          cube(head, .14, .06, .43, side * (w / 2 + .005), .08, -.05, hair);
        }
        cube(head, w + .03, .45, .12, 0, .32, -.245, hair);
        for (let i = 0; i < 4; i++) cube(head, .14, .11, .10, -.21 + i * .14, .56 - i * .012, .22, i % 3 ? hair : hairLight);
        break;
      case 'ponytail':
      case 'bun':
        cap(); locks(-1, .2); locks(1, .16);
        for (let i = 0; i < 4; i++) cube(head, .09, .025, .34, -.18 + i * .12, .74, -.035, hairLight);
        if (profile.hair === 'bun') {
          cube(head, .26, .20, .27, .025, .78, -.15, hair);
          cube(head, .20, .07, .22, .025, .9, -.15, hairLight);
          cube(head, .28, .04, .28, .025, .70, -.15, trim);
        } else {
          cube(head, .22, .18, .24, .02, .61, -.32, hair);
          cube(head, .23, .06, .23, .02, .58, -.40, trim);
          for (let i = 0; i < 4; i++) cube(head, .21 - i * .025, .18, .18, .02 + i * .025, .49 - i * .12, -.43 - i * .025, i % 3 ? hair : hairLight);
        }
        break;
      case 'braids':
      case 'locs':
        cap();
        for (let i = 0; i < 5; i++) cube(head, .06, .045, .42, -.22 + i * .11, .725, -.03, hairLight);
        for (const side of [-1, 1]) {
          for (let i = 0; i < 5; i++) {
            const x = side * (w / 2 + .025 + Math.sin(i) * .015);
            cube(head, .10, .13, .12, x, .52 - i * .115, -.13 + i * .025, i % 2 ? hair : hairLight);
          }
          cube(head, .11, .045, .13, side * (w / 2 + .01), .01, -.025, trim);
        }
        if (profile.hair === 'locs') for (let i = 0; i < 4; i++) cube(head, .09, .19, .10, -.18 + i * .12, .56, .20, i % 2 ? hair : hairLight);
        break;
      case 'mohawk':
        for (const side of [-1, 1]) cube(head, .04, .18, .34, side * w * .49, .48, -.06, hairLight);
        for (let i = 0; i < 5; i++) cube(head, .16, .18 + Math.sin(i * .7) * .1, .10, 0, .68, -.22 + i * .10, i % 2 ? hair : hairLight);
        break;
    }
  }

  function headwear(head) {
    const w = faceWidth;
    if (profile.headwear === 'headband' || profile.headwear === 'sprout-band') {
      cube(head, w + .07, .055, .50, 0, .535, -.015, trim);
      cube(head, w, .025, .02, 0, .535, .25, cream);
      if (profile.headwear === 'sprout-band') {
        const green = mat('#6b8b58'), leaf = mat('#99ad70'), base = hairAsset.height;
        cube(head, .025, .11, .025, 0, base + .05, 0, green);
        for (const side of [-1, 1]) {
          const sprout = cube(head, .13, .04, .065, side * .055, base + .105, 0, leaf);
          sprout.rotation.z = side * .35;
        }
      }
      return;
    }
    if (profile.headwear === 'beanie' || profile.headwear === 'cat-beanie') {
      cube(head, w + .09, .19, .54, 0, .66, -.015, trim);
      cube(head, w + .035, .09, .48, 0, .80, -.015, trim);
      cube(head, w - .07, .07, .38, 0, .88, -.015, trim);
      cube(head, w + .115, .075, .56, 0, .565, -.015, shadeCloth);
      for (let i = 0; i < 7; i++) cube(head, .012, .06, .012, (i - 3) * w / 7, .565, .272, cream);
      cube(head, .10, .055, .018, -.15, .59, .285, cream);
      if (profile.headwear === 'cat-beanie') for (const side of [-1, 1]) {
        cube(head, .15, .16, .15, side * w * .36, .92, -.015, trim);
        cube(head, .08, .10, .018, side * w * .36, .92, .07, mat('#bd9990'));
      }
      return;
    }
    if (profile.headwear === 'none') return;
    const backwards = profile.headwear === 'cap-back', bucket = profile.headwear === 'bucket';
    const hat = group(0, 0, 0, head);hat.rotation.y = backwards ? Math.PI : 0;
    if (profile.headwear !== 'visor') {
      cube(hat, w + .10, .17, .54, 0, .66, -.015, shirt);
      cube(hat, w + .035, .09, .47, 0, .78, -.025, shirt);
      for (const side of [-1, 1]) cube(hat, .015, .15, .018, side * w * .24, .70, .265, trim);
      cube(hat, .055, .025, .055, 0, .84, -.025, trim);
    }
    if (bucket) {
      cube(hat, w + .22, .05, .70, 0, .56, -.015, trim);
      cube(hat, w + .17, .035, .65, 0, .53, -.015, shadeCloth);
      cube(hat, .13, .06, .018, 0, .67, .27, cream);
    } else {
      cube(hat, w + .12, .045, .32, 0, .57, .24, trim);
      cube(hat, w + .05, .035, .15, 0, .55, .44, shadeCloth);
      if (profile.headwear === 'visor') {
        cube(hat, w + .065, .075, .50, 0, .575, -.015, trim);
      } else {
        cube(hat, .13, .075, .018, 0, .68, .265, trim);
        stripe(hat, .07, 0, .68, .28, cream);
        cube(hat, .24, .055, .018, 0, .57, -.293, shadeCloth);
        cube(hat, .065, .035, .022, .09, .57, -.307, cream);
      }
    }
  }

  function face() {
    const head = group(0, build.neck, 0, torso), w = faceWidth;
    cube(head, w, .40, .46, 0, .35, 0, skinLight);
    cube(head, w - .035, .11, .43, 0, .095, .005, skin);
    cube(head, jawWidth, .07, .38, 0, .015, 0, skin);
    for (const side of [-1, 1]) {
      cube(head, .065, .16, .14, side * (w / 2 + .02), .3, -.015, skin);
      cube(head, .022, .07, .08, side * (w / 2 + .055), .3, .01, skinShade);
      const brow = cube(head, .12, .026, .025, side * w * .245, .418, .24, hair);
      brow.rotation.z = side * (profile.brows === 'raised' ? .1 : profile.brows === 'soft' ? -.07 : 0);
      cube(head, .115, faceAsset.eyes, .019, side * w * .245, .345, .241, cream);
      cube(head, .04, faceAsset.eyes - .006, .023, side * w * .225, .345, .255, ink);
      cube(head, .012, .015, .009, side * w * .225 - .008, .36, .271, cream);
      cube(head, .095, .035, .015, side * w * .32, .22, .235, mat(cheek));
    }
    const nose = faceAsset.nose;
    cube(head, nose, .11, .07, 0, .263, .255, skin);
    cube(head, nose + .02, .03, .08, 0, .22, .261, skinShade);
    cube(head, .14, .018, .017, 0, .117, .229, mat(lip));
    if (profile.smile) for (const side of [-1, 1]) cube(head, .018, .014, .018, side * .077, .129, .23, mat(lip));
    if (profile.beard !== 'none') {
      if (profile.beard === 'full' || profile.beard === 'stubble') {
        cube(head, jawWidth + .025, .065, .04, 0, .018, .203, hair);
        for (const side of [-1, 1]) {
          cube(head, .06, profile.beard === 'full' ? .19 : .09, .055, side * (w / 2 - .055), .12, .19, hair);
          cube(head, .08, .035, .025, side * .12, .062, .223, hairLight);
        }
      }
      if (profile.beard === 'goatee') {
        cube(head, .15, .075, .028, 0, .027, .213, hair);
        for (const side of [-1, 1]) cube(head, .025, .085, .025, side * .075, .09, .233, hair);
      }
      if (profile.beard === 'soul-patch') cube(head, .065, .045, .028, 0, .067, .218, hair);
      else for (const side of [-1, 1]) cube(head, .085, .026, .025, side * .048, .158, .248, hair);
    }
    hairstyle(head);
    headwear(head);
    if (profile.eyewear !== 'none') {
      const frames = mat('#354640', .5, .25), lens = mat('#647e80', .3, .2);
      for (const side of [-1, 1]) {
        const x = side * w * .25;
        if (profile.eyewear === 'round') {
          for (const y of [.285, .408]) cube(head, .11, .016, .025, x, y, .272, frames);
          for (const dx of [-.083, .083]) cube(head, .016, .07, .025, x + dx, .346, .272, frames);
          for (const dx of [-.067, .067]) for (const dy of [-.047, .047]) cube(head, .025, .025, .025, x + dx, .346 + dy, .272, frames);
        } else {
          for (const y of [.285, .408]) cube(head, .19, .016, .025, x, y, .272, frames);
          for (const dx of [-.088, .088]) cube(head, .016, .123, .025, x + dx, .346, .272, frames);
          if (profile.eyewear === 'sport') {
            cube(head, .16, .09, .012, x, .346, .266, lens);
            cube(head, .12, .012, .012, x, .37, .28, cream);
          }
        }
        cube(head, w / 4 - .075, .018, .025, side * (w * .375 + .045), .386, .272, frames);
        cube(head, .016, .022, .25, side * (w / 2 + .008), .386, .14, frames);
      }
      cube(head, w * .5 - .16, .018, .025, 0, .363, .274, frames);
    }
    if (profile.earwear !== 'none') for (const side of [-1, 1]) {
      const x = side * (w / 2 + .04), metal = mat('#c3a76d', .4, .5);
      if (profile.earwear === 'studs') cube(head, .035, .035, .045, x, .225, .04, metal);
      else if (profile.earwear === 'earbuds') {
        cube(head, .055, .045, .055, x, .29, .045, cream);
        cube(head, .025, .075, .025, x, .25, .06, cream);
      } else {
        for (const y of [.17, .235]) cube(head, .025, .018, .07, x, y, .05, metal);
        for (const z of [.02, .08]) cube(head, .025, .065, .018, x, .20, z, metal);
      }
    }
    return head;
  }

  // IK and equipment grips use .49 upper arms and the hand centre at elbow-local (0, -.41, .025).
  function arm(side) {
    const shoulder = group(side * (build.chest / 2 + .055), .73, 0, torso);
    const contrastSleeves = ['varsity', 'baseball'].includes(profile.top);
    const width = build.arm, sleeveWidth = width + (longSleeves ? .085 : .035);
    const sleeve = contrastSleeves ? trim : sleeved ? shirt : skin;
    const forearm = contrastSleeves ? trim : shirt;
    cube(shoulder, sleeveWidth, .23, .31, 0, -.07, 0, sleeve);
    cube(shoulder, longSleeves ? sleeveWidth : width, .27, .26, 0, -.30, .005, longSleeves ? forearm : skin);
    cube(shoulder, width * .85, .10, .24, 0, -.44, .005, longSleeves ? forearm : skin);
    if (profile.top === 'raglan') cube(shoulder, width + .045, .25, .32, 0, -.075, 0, trim);
    if (['tee', 'ringer', 'raglan'].includes(profile.top)) cube(shoulder, width + .04, .045, .32, 0, -.18, 0, profile.top === 'tee' ? shadeCloth : trim);
    if (!longSleeves) cube(shoulder, width * .6, .15, .02, side * .035, -.29, .145, skinLight);
    const elbow = group(0, -.49, 0, shoulder);
    cube(elbow, width * (longSleeves ? 1.05 : .83), .30, .23, 0, -.13, .01, longSleeves ? forearm : skinLight);
    cube(elbow, width * .72, .095, .21, 0, -.30, .01, longSleeves ? trim : skin);
    cube(elbow, width * .88, .12, .24, 0, -.41, .025, skin);
    cube(elbow, .065, .09, .08, side * -.085, -.40, .12, skin);
    for (let i = 0; i < 3; i++) cube(elbow, .015, .035, .01, -.055 + i * .05, -.395, .151, skinShade);
    if (profile.wrist === 'wraps') {
      cube(elbow, width * .86, .105, .245, 0, -.29, .01, trim);
      for (let i = 0; i < 3; i++) stripe(elbow, width * .88, 0, -.26 - i * .025, .14, cream);
    } else if (profile.wrist === 'sweatbands') {
      cube(elbow, width * .86, .09, .245, 0, -.29, .01, trim);
      stripe(elbow, width * .87, 0, -.29, .14, cream);
    } else if (profile.wrist === 'bracelet' && side === -1) {
      for (let i = 0; i < 5; i++) cube(elbow, .03, .035, .025, -.08 + i * .04, -.30, .14, i % 2 ? cream : trim);
    } else if (profile.wrist === 'watch' && side === -1) {
      cube(elbow, width * .84, .055, .235, 0, -.29, .012, ink);
      cube(elbow, .09, .07, .025, 0, -.29, .142, mat('#95aaa0', .4, .3));
      cube(elbow, .06, .045, .014, 0, -.29, .161, ink);
    }
    const weight = dumbbell(elbow, 0, -.41, .09, .9);
    return {shoulder, elbow, weight};
  }

  function leg(side) {
    const hip = group(side * .21, .92, 0, body), width = build.leg * (bottom.slim ? .92 : 1);
    const shorts = Boolean(bottom.short);
    cube(hip, width + .02, .31, .36, 0, -.12, 0, pants);
    cube(hip, width, .13, .32, 0, -.31, .005, shorts && !bottom.slim ? skin : pants);
    cube(hip, width * .85, .10, .28, 0, -.40, .005, shorts ? skin : pants);
    if (shorts) cube(hip, width + .025, .045, .365, 0, bottom.slim ? -.355 : -.25, 0, trim);
    if (profile.bottom === 'cargo') {
      cube(hip, .07, .17, .24, side * (width / 2 + .015), -.19, 0, shadeCloth);
      cube(hip, .085, .035, .26, side * (width / 2 + .02), -.10, 0, trim);
      cube(hip, .018, .045, .035, side * (width / 2 + .065), -.16, .03, cream);
    }
    for (const direction of [-1, 1]) cube(hip, .015, .20, .11, direction * (width / 2 + .015), -.105, -.015, trim);
    const knee = group(0, -.44, 0, hip);
    cube(knee, width * .83, .16, .27, 0, -.045, .01, shorts ? skin : pants);
    const sock = profile.socks === 'mismatched' && side < 0 ? trim : cream;
    cube(knee, width * .68, .27, .24, 0, -.21, 0, shorts ? sock : pants);
    if (shorts) {
      if (profile.socks !== 'plain') for (let i = 0; i < (profile.socks === 'retro' ? 3 : 2); i++) {
        cube(knee, width * .7, .022, .25, 0, -.12 - i * .035, 0, profile.socks === 'mismatched' && side < 0 ? cream : trim);
      }
      if (profile.socks === 'retro') for (let i = -1; i <= 1; i++) cube(knee, .008, .12, .008, i * width / 5, -.25, .124, trim);
      if (profile.socks === 'lightning') for (let i = 0; i < 3; i++) cube(knee, .045, .03, .012, i === 1 ? -.015 : .015, -.20 - i * .035, .13, mat('#bd9453'));
    } else if (bottom.slim) {
      for (const direction of [-1, 1]) {
        cube(hip, .018, .28, .20, direction * (width / 2 + .01), -.17, 0, trim);
        cube(knee, .018, .24, .18, direction * width * .35, -.19, 0, trim);
      }
    } else {
      cube(knee, width * .7, .06, .25, 0, -.31, 0, trim);
      if (profile.bottom === 'track') for (const direction of [-1, 1]) cube(knee, .018, .23, .06, direction * width * .36, -.18, .06, trim);
    }
    shoe(knee, width);
    return {hip, knee};
  }

  function shoe(knee, width) {
    const canvas = profile.footwear === 'canvas', trail = profile.footwear === 'trail';
    cube(knee, width + .015, canvas ? .12 : .14, .43, 0, canvas ? -.40 : -.39, .085, shoes);
    cube(knee, width + .035, canvas || trail ? .045 : .065, .47, 0, canvas ? -.475 : trail ? -.455 : -.465, .095, sole);
    cube(knee, width * .78, .10, .21, 0, -.335, .035, ink);
    cube(knee, width * .85, .045, .11, 0, -.38, .26, cream);
    cube(knee, width * .55, .05, .02, 0, -.37, -.139, trim);
    if (footwearAsset.high) {
      cube(knee, width * .82, .18, .25, 0, -.27, -.005, shoes);
      cube(knee, width * .85, .035, .26, 0, -.19, -.005, trim);
      for (let i = 0; i < 3; i++) cube(knee, width * .62, .015, .018, 0, -.23 - i * .035, .128, cream);
    }
    if (profile.footwear === 'velcro') {
      for (let i = 0; i < 2; i++) cube(knee, width * .9, .035, .07, 0, -.33 - i * .02, .12 + i * .10, trim);
    } else for (let i = 0; i < 3; i++) cube(knee, width * .6, .018, .025, 0, -.318 - i * .012, .12 + i * .044, cream);
    for (const direction of [-1, 1]) {
      const x = direction * (width / 2 + .013);
      if (profile.footwear === 'runner') {
        for (let i = 0; i < 3; i++) {
          const panel = cube(knee, .014, .06, .035, x, -.39, .05 + i * .06, trim);
          panel.rotation.x = -.35;
        }
        cube(knee, .016, .06, .10, x, -.38, -.08, cream);
      } else {
        cube(knee, .014, .035, .18, x, -.395, .10, trim);
      }
      if (canvas) cube(knee, .015, .012, .38, x + direction * .01, -.467, .095, ink);
      if (trail) for (let i = 0; i < 4; i++) cube(knee, .045, .02, .065, x, -.4875, -.065 + i * .10, ink);
    }
    if (canvas) cube(knee, width + .025, .07, .13, 0, -.405, .255, cream);
    if (trail) cube(knee, width + .025, .07, .12, 0, -.405, .255, ink);
  }

  garment();
  cube(body, build.hips, .16, .35, 0, .87, 0, pants);
  const head = face(), leftArm = arm(-1), rightArm = arm(1), leftLeg = leg(-1), rightLeg = leg(1);
  return {root, body, torso, head, leftArm, rightArm, leftLeg, rightLeg, shirt, profile, headTop};
}
