package oaktree

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestOfficeGymCharacters(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	script := officeGymScript(t, "character-catalog", "characters") + `
const assert=(condition,message)=>{if(!condition)throw new Error(message);};
const slots=Object.keys(characterAssets), coverage=new Map(), examples=new Set();
for(const [slot,assets] of Object.entries(characterAssets)){
 assert(new Set(assets.map(a=>a.id)).size===assets.length,'duplicate '+slot+' asset');
 for(const asset of assets) assert(asset.weight>0&&Number.isFinite(asset.weight),'invalid '+slot+' weight');
}
const profiles=Array.from({length:8192},(_,id)=>characterProfile(id));
for(const [id,p] of profiles.entries()){
 assert(JSON.stringify(p)===JSON.stringify(characterProfile(id)),'appearance changes with construction order');
 let playful=0;
 for(const slot of slots){
  const asset=characterAssets[slot].find(a=>a.id===p[slot]);
  assert(asset,'unknown '+slot+' asset: '+p[slot]);
  if(asset.playful)playful++;
  const key=slot+':'+asset.id;
  if(!coverage.has(key)){coverage.set(key,id);examples.add(id);}
 }
 assert(playful===(p.playful?1:0),'playful accents are missing or stacked');
 const hair=characterAssets.hair.find(a=>a.id===p.hair);
 const hat=characterAssets.headwear.find(a=>a.id===p.headwear);
 const top=characterAssets.top.find(a=>a.id===p.top);
 const bottom=characterAssets.bottom.find(a=>a.id===p.bottom);
 const shoe=characterAssets.footwear.find(a=>a.id===p.footwear);
 assert(!hat.crowns||hat.crowns.includes(hair.crown),'hat clips incompatible hair');
 assert(!top.hood||!hair.longBack,'hood clips long hair');
 assert(!hair.coveredEars||p.earwear==='none','ear accessory hidden by hair');
 assert(top.print||p.emblem==='none','graphic placed across an opening');
 const socks=characterAssets.socks.find(a=>a.id===p.socks);
 assert(!socks.playful||(bottom.short&&!shoe.high),'playful socks are hidden');
}
for(const [slot,assets] of Object.entries(characterAssets))for(const asset of assets){
 assert(coverage.has(slot+':'+asset.id),'unreachable '+slot+' asset: '+asset.id);
}
for(const hair of characterAssets.hair){
 const looks=profiles.filter(p=>p.hair===hair.id);
 assert(new Set(looks.map(p=>p.build)).size===6,'hair is locked to a build');
 assert(new Set(looks.map(p=>p.top)).size>=8,'hair is locked to an outfit');
}
assert(new Set(profiles.slice(0,256).map(p=>[p.build,p.hair,p.top,p.bottom,p.footwear].join(':'))).size>250,'looks cluster into presets');
assert(new Set(profiles.map(p=>p.complexion[0])).size===8,'complexions cluster');
assert(new Set(profiles.map(p=>p.hairColours[0])).size===8,'hair palettes cluster');
assert(new Set(profiles.map(p=>p.kit[0])).size===16,'jersey colours cluster');
assert(new Set(profiles.map(p=>p.kit[2])).size===8,'trouser colours cluster');
assert(new Set(profiles.map(p=>p.kit[3])).size===8,'shoe colours cluster');
for(const jersey of new Set(profiles.map(p=>p.kit[0]))){
 const looks=profiles.filter(p=>p.kit[0]===jersey);
 assert(new Set(looks.map(p=>p.kit[2])).size===8,'trousers are locked to a jersey');
 assert(new Set(looks.map(p=>p.kit[3])).size===8,'shoes are locked to a jersey');
}
assert(Math.max(...Object.values(characterBuilds).map(b=>b.chest))-Math.min(...Object.values(characterBuilds).map(b=>b.chest))>.35,'build silhouettes are too similar');
assert(Math.max(...Object.values(characterBuilds).map(b=>b.neck))-Math.min(...Object.values(characterBuilds).map(b=>b.neck))>.2,'head heights are too similar');
const rare=profiles.filter(p=>p.playful).length/profiles.length;
assert(rare>.05&&rare<.11,'playful looks are not rare');
for(const id of [0,1,0x7fffffff,0x80000000,0xffffffff]){
 assert(JSON.stringify(characterProfile(id))===JSON.stringify(characterProfile(id|0)),'signed seed changes appearance');
 examples.add(id);
}
function group(x=0,y=0,z=0,parent){
 const node={position:{x,y,z},rotation:{x:0,y:0,z:0},children:[]};
 parent?.children.push(node);return node;
}
const art={group,mat:colour=>colour,textured:palette=>({palette,map:{}}),dumbbell:parent=>group(0,0,0,parent),
 box:(w,h,d,x,y,z,material,parent)=>Object.assign(group(x,y,z,parent),{w,h,d,material})};
function inspect(node,y=0){
 const py=y+node.position.y;
 let top=-Infinity;
 if('w' in node){
  assert([node.w,node.h,node.d].every(n=>Number.isFinite(n)&&n>0),'invalid part dimensions');
  assert(node.material,'part has no material');
  assert([...Object.values(node.position),...Object.values(node.rotation)].every(Number.isFinite),'invalid part transform');
  top=py+(Math.abs(node.w*Math.sin(node.rotation.z))+Math.abs(node.h*Math.cos(node.rotation.z)))/2;
 }
 for(const child of node.children)top=Math.max(top,inspect(child,py));
 return top;
}
let previous;
for(const id of examples){
 const model=createGymCharacter(art,id);
 assert(model.body.children.includes(model.torso)&&model.torso.children.includes(model.head),'neck or torso pivot detached');
 assert(model.torso.position.y===.92&&model.head.position.y===characterBuilds[model.profile.build].neck,'torso/head anchors changed');
 for(const side of ['left','right']){
  const arm=model[side+'Arm'],leg=model[side+'Leg'];
  assert(arm.shoulder.children.includes(arm.elbow)&&model.torso.children.includes(arm.shoulder),'arm pivots detached');
  assert(arm.shoulder.position.y===.73&&arm.elbow.position.y===-.49,'arm IK length changed');
  assert(arm.elbow.children.some(mesh=>mesh.position.y===-.41&&mesh.position.z===.025&&mesh.d===.24),'hand no longer meets prop anchor');
  assert(leg.hip.children.includes(leg.knee)&&model.body.children.includes(leg.hip),'leg pivots detached');
  assert(leg.hip.position.y===.92&&leg.knee.position.y===-.44,'leg anchors changed');
  assert(leg.knee.children.some(mesh=>mesh.h&&mesh.position.y-mesh.h/2<=-.42&&mesh.position.y+mesh.h/2>=-.42
    &&mesh.position.z-mesh.d/2<=.12&&mesh.position.z+mesh.d/2>=.12),'foot no longer meets equipment anchor');
 }
 inspect(model.root);
 const headTop=Math.max(...model.head.children.map(child=>inspect(child)));
 assert(headTop<=model.headTop+.001,'headwear exceeds label bounds: '+JSON.stringify(model.profile));
 assert(model.headTop<1.1,'headwear is oversized');
 assert(model.shirt!==previous?.shirt&&model.shirt.map!==previous?.shirt.map,'shirt resources shared across actors');
 const rebuilt=createGymCharacter(art,id);
 assert(JSON.stringify(model.root)===JSON.stringify(rebuilt.root),'rebuild changes character geometry');
 previous=model;
}
console.log('Covered '+coverage.size+' catalog entries across '+profiles.length+' seeds; built '+examples.size+' complete looks.');
`
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, node, "--input-type=module", "-e", script)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("gym characters: %v\n%s", err, output)
	}
}
