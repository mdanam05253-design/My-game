<!DOCTYPE html>
<html lang="bn">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1,user-scalable=no">
<title>Immortal War</title>
<style>
:root{--bg:#120709;--card:#26121c;--line:#5a2438;--red:#e0243c;--gold:#ffd24a;--txt:#f6e9ec}
*{box-sizing:border-box;-webkit-tap-highlight-color:transparent}
[hidden]{display:none!important}
body{margin:0;background:radial-gradient(circle at 50% 0,#3d1020,#120709 65%);color:var(--txt);font-family:system-ui,-apple-system,"Noto Sans Bengali",sans-serif;display:flex;justify-content:center;user-select:none}
#app{width:100%;max-width:560px;height:100vh;height:100dvh;display:flex;flex-direction:column}
header{display:flex;gap:6px;padding:8px;background:#0008;border-bottom:1px solid var(--line)}
.res{flex:1;background:#000a;border:1px solid var(--line);border-radius:20px;padding:6px 10px;font-weight:700;text-align:center;font-size:14px}
#btnSet{background:none;border:0;font-size:20px;color:#fff}
main{flex:1;overflow:auto;padding:10px}
nav{display:flex;background:#0a0406;border-top:1px solid var(--line)}
nav button{flex:1;position:relative;background:none;border:0;color:#a88;padding:8px 0;font-size:20px}
nav button small{display:block;font-size:11px}
nav button.on{color:#fff;background:linear-gradient(#0000,#e0243c44)}
.dot{display:none;position:absolute;top:4px;right:28%;width:10px;height:10px;border-radius:50%;background:#ff3b3b;box-shadow:0 0 8px #f33;animation:pulse 1s infinite}
@keyframes pulse{50%{transform:scale(1.5)}}
.panel{background:var(--card);border:1px solid var(--line);border-radius:12px;padding:10px;margin-bottom:10px}
.row{display:flex;gap:8px;margin-bottom:8px;align-items:center}
.btn{flex:1;background:#3a2530;color:#fff;border:1px solid #6a3a4c;border-radius:10px;padding:10px;font-weight:700;font-size:15px;cursor:pointer}
.btn:active{transform:scale(.96)}
.btn.red{background:linear-gradient(#ff4a5e,#b3122a);border-color:#ff8090}
.btn.gold{background:linear-gradient(#ffd24a,#c98a10);color:#2a1500;border-color:#fff3b0}
.btn.purple{background:linear-gradient(#b05cff,#5a1fa8);border-color:#d9a8ff}
.btn.big{padding:16px 6px;font-size:16px}
.btn.sm{flex:0 0 auto;padding:6px 12px;font-size:13px}
.btn:disabled{opacity:.4}
.off{pointer-events:none;opacity:.4}
.tools label{flex:1;font-size:14px}
#field{background:#00000066;border:1px solid var(--line);border-radius:12px;padding:8px;margin-bottom:10px}
#vsName{text-align:center;font-weight:700;margin-bottom:6px;color:#ff9aa8}
.mid{text-align:center;font-size:13px;color:var(--gold);margin:6px 0}
.fc{position:relative;flex:1;min-width:0;background:var(--card);border:2px solid var(--line);border-radius:10px;padding:3px 1px 4px;text-align:center;transition:transform .2s}
.fc .em{font-size:clamp(24px,8vw,40px);line-height:1.1}
.fc .nm{font-size:10px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}
.fc .el{position:absolute;left:2px;top:0;font-size:10px}
.fc.P.lunge{transform:translateY(-24px) scale(1.12);z-index:3}
.fc.E.lunge{transform:translateY(24px) scale(1.12);z-index:3}
.fc.hurt{animation:shake .25s}
@keyframes shake{25%{transform:translateX(-5px)}75%{transform:translateX(5px)}}
.fc.dead{opacity:.2;filter:grayscale(1)}
.fc.ready{box-shadow:0 0 14px var(--gold)}
.bar{height:5px;background:#000;border-radius:3px;margin:2px 4px;overflow:hidden}
.bar i{display:block;height:100%;transition:width .25s}
.hp i{background:#e33}.rg i{background:#fc3}
.pop{position:absolute;left:50%;top:6px;transform:translateX(-50%);font-size:14px;font-weight:800;pointer-events:none;animation:up .9s forwards;text-shadow:0 0 3px #000,0 0 3px #000;white-space:nowrap;z-index:9}
.pop.crit{color:#ff5;font-size:18px}.pop.adv{color:#fa4}.pop.heal{color:#6f9}.pop.skill{color:#fc3;font-size:12px}
@keyframes up{to{top:-36px;opacity:0}}
.result{text-align:center;border-radius:12px;padding:12px;border:2px solid}
.result.win{border-color:var(--gold);background:#ffd24a18;animation:pop .4s}
.result.lose{border-color:#666;background:#0006}
.result h2{margin:0 0 6px}
@keyframes pop{from{transform:scale(.7);opacity:0}}
.grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(80px,1fr));gap:8px;margin-bottom:10px}
.uc{position:relative;background:var(--card);border:2px solid var(--c,#555);border-radius:10px;padding:6px 2px;text-align:center;cursor:pointer}
.uc .em{font-size:32px}.uc b{display:block;font-size:11px}.uc small{font-size:10px;color:#cbb}
.uc.locked{filter:grayscale(1) brightness(.4);cursor:default}
.slot{min-height:84px}
.slot.empty{border-style:dashed;display:flex;align-items:center;justify-content:center;color:#866}
#modal{position:fixed;inset:0;background:#000b;display:none;align-items:center;justify-content:center;z-index:50;padding:14px}
#modal.on{display:flex}
.mbox{background:#1d0d14;border:2px solid var(--red);border-radius:16px;padding:16px;width:100%;max-width:440px;max-height:90vh;overflow:auto;text-align:center}
.mbox .big{font-size:64px}
.pc{background:var(--card);border:2px solid var(--c);box-shadow:0 0 14px var(--c);border-radius:10px;padding:8px 2px;text-align:center;animation:flip .6s both}
.pc .em{font-size:34px}.pc b{display:block;font-size:11px}
@keyframes flip{from{transform:rotateY(90deg) scale(.5);opacity:0}}
.pity{height:8px;background:#000;border-radius:4px;overflow:hidden;margin:3px 0 8px}.pity i{display:block;height:100%;background:linear-gradient(90deg,#c660ff,#ffb52e)}
.q{display:flex;align-items:center;gap:8px}.q div{flex:1;font-size:14px}
#toasts{position:fixed;top:56px;left:0;right:0;display:flex;flex-direction:column;align-items:center;gap:6px;z-index:99;pointer-events:none}
.toast{background:#000d;border:1px solid var(--gold);padding:6px 14px;border-radius:20px;font-size:14px;animation:up2 2.2s forwards}
@keyframes up2{85%{opacity:1}to{opacity:0;transform:translateY(-14px)}}
h3{margin:4px 0 8px}
</style>
</head>
<body>
<div id="app">
  <header>
    <div class="res" id="rGold"></div><div class="res" id="rGem"></div><div class="res" id="rTr"></div>
    <button id="btnSet">⚙️</button>
  </header>
  <div style="text-align:center;padding:8px 0 0;font-weight:800;letter-spacing:2px">⚔️ IMMORTAL WAR ⚔️</div>
  <main>
    <section id="t-battle">
      <div class="panel" id="stageInfo"></div>
      <div class="panel row" style="justify-content:space-between">
        <div id="vaultTxt" style="font-size:14px"></div>
        <button class="btn gold sm" id="btnVault">সংগ্রহ</button>
      </div>
      <div class="row" id="fightBtns">
        <button class="btn red big" id="bCamp"></button>
        <button class="btn purple big" id="bArena">🏆 অ্যারেনা</button>
      </div>
      <div class="row tools">
        <label><input type="checkbox" id="auto"> 🔁 অটো-ফাইট</label>
        <button class="btn sm" id="bSpeed">1x</button>
        <button class="btn sm" id="bSkip">⏩ স্কিপ</button>
      </div>
      <div id="field" hidden>
        <div id="vsName"></div>
        <div class="row" id="rowE"></div>
        <div class="mid" id="midTxt">VS</div>
        <div class="row" id="rowP"></div>
      </div>
      <div id="result"></div>
    </section>
    <section id="t-team" hidden>
      <div class="panel"><h3>🛡️ তোমার টিম <small id="pw"></small></h3><div class="row" id="slots"></div>
        <small>স্লটে ট্যাপ করলে সরে যাবে। নিচে ইউনিটে ট্যাপ করে আপগ্রেড/টিমে নাও।</small></div>
      <div class="grid" id="coll"></div>
    </section>
    <section id="t-summon" hidden>
      <div class="panel">
        <h3>🔮 সামন</h3>
        <div style="font-size:13px">এপিক পিটি: <span id="pe"></span>/10</div><div class="pity"><i id="peBar"></i></div>
        <div style="font-size:13px">লেজেন্ডারি পিটি: <span id="pl"></span>/40</div><div class="pity"><i id="plBar"></i></div>
        <div class="row"><button class="btn gold big" id="sFree"></button></div>
        <div class="row"><button class="btn" id="sG1">🪙300 ×১</button><button class="btn" id="sG10">🪙2700 ×১০</button></div>
        <div class="row"><button class="btn purple" id="sD1">💎50 ×১ (রেয়ার+)</button><button class="btn purple" id="sD10">💎450 ×১০</button></div>
      </div>
    </section>
    <section id="t-quest" hidden>
      <div class="panel" id="qList"></div>
      <div class="panel" id="dInfo"></div>
    </section>
  </main>
  <nav>
    <button data-t="battle">⚔️<small>যুদ্ধ</small><i class="dot"></i></button>
    <button data-t="team">🛡️<small>টিম</small><i class
