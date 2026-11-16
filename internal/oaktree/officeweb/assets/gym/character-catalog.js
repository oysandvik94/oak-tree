export const characterBuilds = {
  strong: {chest: .98, waist: .64, hips: .72, arm: .33, leg: .34, face: .63, jaw: .57, neck: .84},
  athletic: {chest: .78, waist: .48, hips: .67, arm: .24, leg: .27, face: .53, jaw: .40, neck: .90},
  stocky: {chest: .94, waist: .96, hips: .87, arm: .31, leg: .38, face: .67, jaw: .59, neck: .74},
  lean: {chest: .57, waist: .44, hips: .55, arm: .18, leg: .21, face: .49, jaw: .37, neck: .96},
  soft: {chest: .74, waist: .84, hips: .86, arm: .25, leg: .35, face: .61, jaw: .48, neck: .82},
  compact: {chest: .66, waist: .58, hips: .61, arm: .23, leg: .26, face: .55, jaw: .45, neck: .75},
};

// Fit and silhouette metadata belong to the assets, not to hand-picked complete outfits.
export const characterAssets = {
  build: Object.keys(characterBuilds).map(id => ({id, weight: 1})),
  hair: [
    {id: 'coils', weight: 7, crown: 'tall', height: .81},
    {id: 'ponytail', weight: 7, crown: 'tied', height: .76},
    {id: 'part', weight: 7, crown: 'close', height: .84},
    {id: 'curls', weight: 7, crown: 'tall', height: .81},
    {id: 'bob', weight: 6, crown: 'long', height: .73, longBack: true, coveredEars: true},
    {id: 'bun', weight: 6, crown: 'tall', height: .94},
    {id: 'braids', weight: 6, crown: 'tied', height: .76},
    {id: 'mohawk', weight: 2, crown: 'tall', height: .84},
    {id: 'waves', weight: 6, crown: 'close', height: .84},
    {id: 'pixie', weight: 6, crown: 'close', height: .79},
    {id: 'locs', weight: 6, crown: 'tied', height: .76},
    {id: 'bald', weight: 5, crown: 'close', height: .55},
    {id: 'buzz', weight: 6, crown: 'close', height: .62},
    {id: 'crew', weight: 6, crown: 'close', height: .72},
    {id: 'afro', weight: 5, crown: 'tall', height: .91},
    {id: 'flat-top', weight: 3, crown: 'tall', height: .87},
    {id: 'quiff', weight: 4, crown: 'tall', height: .92},
    {id: 'shag', weight: 4, crown: 'long', height: .78, longBack: true, coveredEars: true},
    {id: 'sidecut', weight: 3, crown: 'tall', height: .84},
    {id: 'twists', weight: 5, crown: 'tall', height: .87},
    {id: 'twin-buns', weight: 3, crown: 'tall', height: .90},
    {id: 'pigtails', weight: 4, crown: 'tied', height: .75},
  ],
  top: [
    {id: 'tank', weight: 7, sleeves: 'bare', print: true},
    {id: 'racer', weight: 5, sleeves: 'bare', print: true},
    {id: 'zip', weight: 6, sleeves: 'long'},
    {id: 'ringer', weight: 7, sleeves: 'short', print: true},
    {id: 'tee', weight: 12, sleeves: 'short', print: true},
    {id: 'raglan', weight: 7, sleeves: 'short', print: true},
    {id: 'longsleeve', weight: 6, sleeves: 'long', print: true},
    {id: 'hoodie', weight: 7, sleeves: 'long', hood: true, print: true},
    {id: 'varsity', weight: 4, sleeves: 'long'},
    {id: 'polo', weight: 5, sleeves: 'short'},
    {id: 'windbreaker', weight: 5, sleeves: 'long'},
    {id: 'baseball', weight: 5, sleeves: 'short', print: true},
    {id: 'overshirt', weight: 4, sleeves: 'long'},
    {id: 'knit', weight: 4, sleeves: 'long', print: true},
  ],
  bottom: [
    {id: 'shorts', weight: 10, short: true},
    {id: 'leggings', weight: 7, slim: true},
    {id: 'joggers', weight: 10},
    {id: 'track', weight: 7},
    {id: 'cargo', weight: 4},
    {id: 'cycling', weight: 4, short: true, slim: true},
  ],
  footwear: [
    {id: 'court', weight: 8}, {id: 'runner', weight: 9},
    {id: 'high-top', weight: 5, high: true}, {id: 'canvas', weight: 6},
    {id: 'trail', weight: 4}, {id: 'velcro', weight: 3},
  ],
  face: [
    {id: 'balanced', weight: 8, width: 0, jaw: 0, nose: .075, eyes: .06},
    {id: 'round', weight: 5, width: .055, jaw: .055, nose: .065, eyes: .075},
    {id: 'angular', weight: 5, width: -.025, jaw: -.055, nose: .095, eyes: .045},
    {id: 'wide', weight: 4, width: .065, jaw: .07, nose: .12, eyes: .055},
    {id: 'soft', weight: 5, width: .015, jaw: -.04, nose: .06, eyes: .08},
    {id: 'narrow', weight: 4, width: -.045, jaw: -.045, nose: .065, eyes: .04},
  ],
  beard: [
    {id: 'none', weight: 60}, {id: 'stubble', weight: 12}, {id: 'full', weight: 8},
    {id: 'moustache', weight: 8}, {id: 'goatee', weight: 7}, {id: 'soul-patch', weight: 5},
  ],
  headwear: [
    {id: 'none', weight: 50}, {id: 'headband', weight: 7, height: .57},
    {id: 'cap', weight: 7, crowns: ['close'], height: .86},
    {id: 'cap-back', weight: 3, crowns: ['close'], height: .86},
    {id: 'beanie', weight: 4, crowns: ['close'], height: .92},
    {id: 'bucket', weight: 3, crowns: ['close'], height: .86},
    {id: 'visor', weight: 4, crowns: ['close', 'tied'], height: .65},
    {id: 'cat-beanie', weight: 1, crowns: ['close'], height: 1.01, playful: true},
    {id: 'sprout-band', weight: 1, playful: true},
  ],
  eyewear: [
    {id: 'none', weight: 70}, {id: 'square', weight: 14},
    {id: 'round', weight: 10}, {id: 'sport', weight: 6},
  ],
  earwear: [
    {id: 'none', weight: 78}, {id: 'studs', weight: 10},
    {id: 'hoops', weight: 6}, {id: 'earbuds', weight: 6},
  ],
  wrist: [
    {id: 'none', weight: 35}, {id: 'watch', weight: 30},
    {id: 'sweatbands', weight: 15}, {id: 'wraps', weight: 15}, {id: 'bracelet', weight: 5},
  ],
  emblem: [
    {id: 'none', weight: 28}, {id: 'oak', weight: 18}, {id: 'bars', weight: 14},
    {id: 'stripe', weight: 14}, {id: 'mountain', weight: 12}, {id: 'bolt', weight: 10},
    {id: 'duck', weight: 1, playful: true}, {id: 'planet', weight: 1, playful: true},
    {id: 'mushroom', weight: 1, playful: true}, {id: 'pixel-cat', weight: 1, playful: true},
  ],
  socks: [
    {id: 'plain', weight: 5}, {id: 'striped', weight: 5}, {id: 'retro', weight: 2},
    {id: 'mismatched', weight: 1, playful: true}, {id: 'lightning', weight: 1, playful: true},
  ],
};

// Base, shade, highlight, cheek and lip colours stay together for every complexion.
const complexions = [
  ['#6f4634', '#583629', '#81543e', '#84513d', '#4d322a'],
  ['#8d5c3f', '#734932', '#a16f4e', '#9b6147', '#674330'],
  ['#ad7853', '#906141', '#bc8a62', '#b07856', '#795239'],
  ['#c38b65', '#a67150', '#d39c77', '#bd8064', '#8c5f47'],
  ['#cda17c', '#ae8463', '#ddb28d', '#c18b73', '#936e53'],
  ['#d9b18c', '#ba9271', '#e6c19c', '#ce9c82', '#9b765c'],
  ['#e5c2a0', '#c8a383', '#efd0b0', '#d7aa93', '#aa8068'],
  ['#b28c70', '#95735b', '#c4a085', '#ac806b', '#7c5e4c'],
];
const hairColours = [
  ['#242a28', '#3d4540'], ['#49352b', '#674c36'], ['#785337', '#976d46'],
  ['#a35734', '#c07d49'], ['#b49662', '#d0b57f'], ['#c4c3b6', '#dedbc9'],
  ['#594a43', '#7b6c60'], ['#343438', '#515058'],
];
const jerseys = [
  ['#ba453b', '#ecc97b'], ['#315db8', '#e8e7db'],
  ['#0f777b', '#bce0cf'], ['#d9ad31', '#38405f'],
  ['#75429e', '#e5bdcf'], ['#2a87a8', '#edd384'],
  ['#2b7e52', '#e4dbb0'], ['#d87859', '#fcefce'],
  ['#e7dec4', '#295c70'], ['#293f62', '#dcab57'],
  ['#b7416a', '#f1d3b8'], ['#cc762d', '#293e55'],
  ['#6a5eb6', '#d8e5c3'], ['#8fa757', '#2b3d43'],
  ['#353c47', '#e3b04d'], ['#892f45', '#e4c7a5'],
];
const trouserColours = ['#26354b', '#2a3336', '#275851', '#b4a181', '#657d93', '#64405e', '#939a94', '#7c543d'];
const shoeColours = ['#ece4ce', '#2a3b4e', '#b3493f', '#387789', '#d2a740', '#ddceae', '#4c6144', '#865a9c'];

// Separate named channels let new accessory slots leave body, hair and colour choices alone.
function roll(identity, channel) {
  let value = (identity >>> 0) ^ 0x9e3779b9;
  for (let i = 0; i < channel.length; i++) value = Math.imul(value ^ channel.charCodeAt(i), 0x01000193);
  value = Math.imul(value ^ (value >>> 16), 0x21f0aaad);
  value = Math.imul(value ^ (value >>> 15), 0x735a2d97);
  return ((value ^ (value >>> 15)) >>> 0) / 4294967296;
}

export function characterProfile(identity) {
  const choose = (channel, options) => {
    let value = roll(identity, channel) * options.reduce((total, asset) => total + asset.weight, 0);
    for (const asset of options) {
      value -= asset.weight;
      if (value < 0) return asset;
    }
  };
  const pick = (channel, values) => values[Math.floor(roll(identity, channel) * values.length)];
  const jersey = pick('jersey', jerseys);
  const hair = choose('hair', characterAssets.hair);
  const top = choose('top', characterAssets.top.filter(asset => !asset.hood || !hair.longBack));
  const bottom = choose('bottom', characterAssets.bottom);
  const footwear = choose('footwear', characterAssets.footwear);
  const playful = roll(identity, 'rarity') < .08;
  const accents = [{id: 'headwear', weight: 3}];
  if (top.print) accents.push({id: 'emblem', weight: 5});
  if (bottom.short && !footwear.high) accents.push({id: 'socks', weight: 2});
  const accent = playful ? choose('playful-accent', accents).id : null;
  const headwear = choose('headwear', characterAssets.headwear.filter(asset =>
    Boolean(asset.playful) === (accent === 'headwear') && (!asset.crowns || asset.crowns.includes(hair.crown))));
  const emblem = top.print ? choose('emblem', characterAssets.emblem.filter(asset => Boolean(asset.playful) === (accent === 'emblem'))).id : 'none';
  const socks = choose('socks', characterAssets.socks.filter(asset => Boolean(asset.playful) === (accent === 'socks'))).id;
  return {
    build: choose('build', characterAssets.build).id,
    face: choose('face', characterAssets.face).id,
    hair: hair.id, top: top.id, bottom: bottom.id, footwear: footwear.id,
    beard: choose('beard', characterAssets.beard).id,
    headwear: headwear.id,
    eyewear: choose('eyewear', characterAssets.eyewear).id,
    earwear: hair.coveredEars ? 'none' : choose('earwear', characterAssets.earwear).id,
    wrist: choose('wrist', characterAssets.wrist).id,
    emblem, socks, playful,
    complexion: pick('complexion', complexions), hairColours: pick('hair-colour', hairColours),
    kit: [...jersey, pick('trousers', trouserColours), pick('shoes', shoeColours)],
    smile: roll(identity, 'smile') < .67,
    brows: pick('brows', ['level', 'soft', 'raised']),
  };
}
