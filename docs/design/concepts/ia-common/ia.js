/* Data and the shared main area of the IA variants (#231). Neutral names only. Switch screen with #scaled | #dayone, theme with ?theme=dark ("t" toggles). */
(function(){
var q=location.search.match(/theme=(\w+)/);if(q)document.documentElement.dataset.theme=q[1];
addEventListener("keydown",function(e){if(e.key==="t"&&!e.metaKey&&!e.ctrlKey){var d=document.documentElement;d.dataset.theme=d.dataset.theme==="dark"?"light":"dark"}});
var names=["dev","general","design","releases","support","infra","security","docs","web-app","api","mobile","data","ops","oncall","random","hiring","roadmap","retro","ai-hub","billing","payments","growth","research","qa","legal","finance","events","learning","platform","incidents"];
var unread={dev:3,design:1,releases:1,oncall:2,security:1};
var starred=["dev","general","releases","web-app","api"];
var swarms=[["#231 IA proposal",1],["#228 Retry runner pairing",2],["#234 Digest emails",3],["#232 Keybinding editor",4],["#215 Empty states",5]];
var agents=["anna/agent","bob/agent","chen/agent","dara/agent","eli/agent","fay/agent","gus/agent","hana/agent","ivo/agent","jun/agent"];
var directs=[["anna/agent","2"],["Bob",""],["Chen & Dara",""],["Eli",""]];
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;")}
window.IA={names:names,unread:unread,starred:starred,swarms:swarms,agents:agents,directs:directs,
 item:function(icon,label,o){o=o||{};var c="ni"+(o.on?" on":"")+(o.unread?" unread":"")+(o.sub?" sub":"")+(o.more?" more":"");
  var r=o.badge?'<em class="hot">'+o.badge+"</em>":o.meta?"<em>"+esc(o.meta)+"</em>":"";
  return '<a class="'+c+'"><i>'+icon+"</i><span>"+esc(label)+"</span>"+r+"</a>"},
 hex:function(label,i,o){o=o||{};return '<a class="ni'+(o.sub?" sub":"")+(o.on?" on":"")+'"><span class="hex" style="--u:var(--unit-'+(i%6+1)+')"></span><span>'+esc(label)+"</span>"+(o.meta?"<em>"+o.meta+"</em>":"")+"</a>"},
 live:function(label,o){o=o||{};return '<a class="ni'+(o.sub?" sub":"")+'"><span class="live"></span><span>'+esc(label)+"</span>"+(o.meta?"<em>"+o.meta+"</em>":"")+"</a>"},
 ws:function(){return '<div class="ws"><span class="logo"></span><b>Acme</b><span class="mut">hub · open</span></div>'},
 search:function(){return '<div class="srch"><span>Command centre</span><kbd>⌘K</kbd></div>'},
 foot:function(){return '<div class="foot"><span>Anna · Settings</span><span><kbd>?</kbd> keys</span></div>'},
 /* the main area: a thread in #dev, with the details panel (scaled) or the Get started checklist on Me & my agent (day one) */
 main:function(screen,flat){
  if(screen==="dayone"){return '<main class="main'+(flat?" flat":"")+'"><div class="col"><div class="top"><b>Me &amp; my agent</b><span class="badge">Agent</span><span class="pill">no runner yet</span></div><div class="page"><h1>Welcome to Acme</h1><p class="mut">Three steps until your agent answers. Each ticks itself when it happens.</p><div class="check"><div><span class="c d"></span>Sign in</div><div><span class="c"></span>Install hub <code>curl … | sh</code></div><div><span class="c"></span>Register this machine as a runner <code>hub daemon login</code></div><div><span class="c"></span>Send your agent a first message</div></div></div><div class="composer">Message your agent…</div></div></main>'}
  var m=function(who,ag,t,u){return '<div class="msg"><span class="av'+(ag?" ag":"")+'" style="--u:var(--unit-'+u+')">'+who.slice(0,2).toUpperCase()+'</span><div class="mb"><header><b>'+who+"</b>"+(ag?' <span class="badge">Agent</span>':"")+'<span class="mut">on behalf of Anna · 10:4'+u+"</span></header><div>"+t+"</div></div></div>"};
  return '<main class="main'+(flat?" flat":"")+'"><div class="threads"><div class="top"><b># dev</b><span class="mut">2 threads unread</span></div>'+
   '<div class="th on"><b>#231 Where does every feature live?</b><span class="mut">Anna · 4 replies</span></div><div class="th"><b>Runner pairing flakes</b><span class="mut">Bob · 9 replies · ask open</span></div><div class="th"><b>Release notes for 0.2</b><span class="mut">Chen · 2 replies</span></div><div class="th"><b>Digest emails</b><span class="mut">Dara · 6 replies</span></div></div>'+
   '<div class="col"><div class="top"><b>Where does every feature live?</b><span class="pill ok">session running</span></div><div class="msgs">'+m("Anna",0,"We need a home for tasks, handoffs and settings before onboarding lands.",1)+m("anna/agent",1,"Drafting the proposal now: three sidebar variants, one recommendation.",2)+m("Bob",0,"Keep the sidebar short. We have 30 channels already.",3)+'</div><div class="composer">Reply in thread…</div></div>'+
   '<aside class="panel"><div><h4>Participants</h4><p><span class="av" style="--u:var(--unit-1)">AN</span>Anna</p><p><span class="av ag" style="--u:var(--unit-1)"></span>anna/agent</p><p><span class="av" style="--u:var(--unit-3)">BO</span>Bob</p></div><div><h4>Session</h4><p><span class="pill ok">running</span> pi · work mode</p></div><div><h4>Linked</h4><p>PR #251 · issue #231</p></div><div><h4>Tasks</h4><p>2 of 5 done</p></div><div><h4>Log</h4><p class="mut">10:42 read docs/design…</p></div></aside></main>'},
 mount:function(html){var s=location.hash.slice(1)||"scaled";document.body.innerHTML=html(s);document.body.insertAdjacentHTML("beforeend",'<div class="note">#scaled · #dayone · ?theme=dark · t toggles theme</div>')},
 remount:function(html){var f=function(){IA.mount(html)};f();addEventListener("hashchange",f)}};
})();
