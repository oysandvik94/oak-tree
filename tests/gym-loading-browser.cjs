// Run only against a private `office --serve --state-dir <tempdir>` preview.
// Every API request is intercepted; no real session receives an action.
const {chromium}=require('playwright');
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');

(async()=>{
  const stateDir=process.argv[2];
  if(!stateDir)throw new Error('Pass the isolated preview state directory.');
  const record=JSON.parse(fs.readFileSync(path.join(stateDir,'office.json'),'utf8'));
  const browser=await chromium.launch({headless:true,executablePath:process.env.PLAYWRIGHT_CHROMIUM_EXECUTABLE||undefined,args:['--no-sandbox','--enable-unsafe-swiftshader']});
  const errors=[],now=new Date().toISOString();
  const make=(role,status)=>({id:`Loader:${role}`,sessionId:'Loader',project:'sample-project',name:'Plate loading',branch:'feature/loading',role,status,sessionState:'working',activity:'Work on the fixture',updatedAt:now,notes:[],questions:[],todo:{total:2,completed:1,in_progress:1,pending:0,tasks:[]}});
  let agents=[make('architect','working'),make('junior','ready')];
  const page=await browser.newPage({viewport:{width:1440,height:900},reducedMotion:'no-preference'});
  page.setDefaultTimeout(90000);
  page.on('pageerror',error=>errors.push(error.message));
  await page.addInitScript(()=>Math.random=()=>.999);
  await page.route('**/api/**',route=>route.fulfill({json:new URL(route.request().url()).pathname==='/api/state'?{agents,history:[],updatedAt:now}:{ok:true}}));
  const actor=()=>window.oakGym.getInfo().positions['Loader:architect'];
  const shot=async name=>page.locator('#stage').screenshot({path:path.join(stateDir,`loading-${name}.png`)});
  try{
    await page.goto(`http://127.0.0.1:${record.port}/#token=${record.token}`);
    await page.waitForFunction(()=>window.oakGym?.getInfo().agents===2);
    await page.click('[data-agent-id="Loader:architect"]');
    await page.waitForFunction(()=>window.oakGym.getInfo().positions['Loader:architect'].loading?.stage==='handoff');
    console.log('The pair met at the reserved machine for the handoff.');
    await page.click('[data-agent-id="Loader:architect"]');
    await page.waitForFunction(()=>{const p=window.oakGym.getInfo().positions['Loader:architect'].screen,stage=document.getElementById('stage');return Math.abs(p.x-stage.clientWidth/2)<80&&Math.abs(p.y-stage.clientHeight/2)<100;});
    await shot('handoff');
    await page.waitForFunction(()=>window.oakGym.getInfo().positions['Loader:architect'].loading?.stage==='carry');
    const carry=await page.evaluate(actor);
    assert.equal(carry.routine,'carry-plate');
    assert.equal(carry.station,'squat-rack');
    assert.ok(Math.hypot(carry.x-carry.loading.target.x,carry.z-carry.loading.target.z)<3,'plate carried across the gym');
    await page.waitForFunction(start=>{const a=window.oakGym.getInfo().positions['Loader:architect'];return a.loading?.stage==='carry'&&Math.hypot(a.x-start.x,a.z-start.z)>.3;},{x:carry.x,z:carry.z});
    const supplier=(await page.evaluate(()=>window.oakGym.getInfo())).positions['Loader:junior'];
    assert.equal(supplier.moving,false,'supplier cuts across the loading path');
    assert.equal(supplier.routine,'watch-loading','supplier mimes spotting while a plate is being loaded');
    await shot('carry');
    await page.waitForFunction(()=>{const a=window.oakGym.getInfo().positions['Loader:architect'];return a.loading?.stage==='insert'&&a.loading.progress>.45&&a.loading.progress<.8;});
    await shot('align');
    await page.waitForFunction(()=>{const a=window.oakGym.getInfo().positions['Loader:architect'];return a.loading?.stage==='insert'&&a.loading.progress>=.8;});
    const inserted=await page.evaluate(actor);
    assert.equal(inserted.routine,'load-plates');
    assert.ok(Math.hypot(inserted.loading.plate.x-inserted.loading.target.x,inserted.loading.plate.y-inserted.loading.target.y,inserted.loading.plate.z-inserted.loading.target.z)<.02,'plate did not reach the actual sleeve');
    await shot('inserted');
    console.log('Short weighted carry, sleeve alignment and insertion checked.');
    await page.waitForFunction(()=>{const a=window.oakGym.getInfo().positions['Loader:architect'];return !a.loading&&!a.moving&&a.routine==='squat-rack';});
    assert.equal((await page.evaluate(actor)).carryingPlate,false);
    await shot('exercise');
    // Losing the supplier falls back to the nearby stand, not a ghost handoff.
    await page.reload();
    await page.waitForFunction(()=>window.oakGym?.getInfo().positions['Loader:architect']?.loading?.stage==='handoff');
    agents=agents.slice(0,1);
    await page.waitForFunction(()=>window.oakGym.getInfo().positions['Loader:architect'].loading?.stage==='pickup');
    await shot('pickup');
    await page.waitForFunction(()=>window.oakGym.getInfo().positions['Loader:architect'].loading?.stage==='insert');
    agents[0].todo.completed=0;
    await page.waitForFunction(()=>{const a=window.oakGym.getInfo().positions['Loader:architect'];return a.loadLevel===0&&!a.loading;});
    assert.equal((await page.evaluate(actor)).carryingPlate,false);
    // A new question during loading must cancel it cleanly, not leave a held prop.
    agents=[make('architect','working'),make('junior','ready')];
    await page.reload();
    await page.waitForFunction(()=>window.oakGym?.getInfo().positions['Loader:architect']?.loading?.stage==='handoff');
    agents[0].status='question';
    await page.waitForFunction(()=>window.oakGym.getInfo().positions['Loader:architect'].state==='question');
    const interrupted=await page.evaluate(actor);
    assert.equal(interrupted.loading,null);assert.equal(interrupted.carryingPlate,false);
    assert.equal(interrupted.interaction,null);
    assert.deepEqual(errors,[]);
    console.log(`PASS: machine-bound handoff/carry/load/exercise, supplier removal, stand pickup, task-load reset and question interruption. Frames: ${stateDir}/loading-*.png`);
  }catch(error){
    console.error('Loading check failed:',error.message);
    console.error('Positions:',await page.evaluate(()=>window.oakGym?.getInfo().positions).catch(()=>null));
    await shot('failure').catch(()=>{});
    throw error;
  }finally{await browser.close();}
})().catch(error=>{console.error(error);process.exitCode=1;});
