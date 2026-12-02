"use strict";
const langs = {
 "zh-Hant":["正在連線","影片播放器","目前尺寸太小，請拉大視窗。","YouTube 無法載入。可用上方 ↗ 在瀏覽器開啟。","這支影片無法內嵌。可用上方 ↗ 在瀏覽器開啟。","YouTube 無法驗證播放器來源。可用上方 ↗ 在瀏覽器開啟。"],
 "zh-Hans":["正在连接","视频播放器","目前尺寸太小，请拉大窗口。","YouTube 无法加载。可用上方 ↗ 在浏览器中打开。","此视频无法嵌入。可用上方 ↗ 在浏览器中打开。","YouTube 无法验证播放器来源。可用上方 ↗ 在浏览器中打开。"],
 "en":["Connecting","Video player","Enlarge the widget to watch.","YouTube couldn’t load. Use ↗ above to open it in your browser.","This video can’t be embedded. Use ↗ above to open it in your browser.","YouTube couldn’t verify the player. Use ↗ above to open it in your browser."],
 "ja":["接続中","動画プレーヤー","ウィンドウを広げて再生できます。","YouTube を読み込めません。上の ↗ からブラウザーで開けます。","この動画は埋め込めません。上の ↗ からブラウザーで開けます。","YouTube がプレーヤーを認証できませんでした。上の ↗ からブラウザーで開けます。"]
};
const params = new URLSearchParams(location.search);
const lang = Object.hasOwn(langs,params.get("lang")) ? params.get("lang") : "en";
document.documentElement.lang = lang;
const [connecting, ready, small, unavailable, restricted, identity] = langs[lang];
const stage = document.getElementById("stage"), status = document.getElementById("status"), notice = document.getElementById("notice");
const video = params.get("v") || "", list = params.get("list") || "";
let frame, player, attempt = 0, timer = 0, wf = true, failed = "";
function warn(message) { notice.textContent = message; notice.hidden = !message; }
function frameSize() {
 let w = stage.clientWidth, h = stage.clientHeight;
 if(w<200 || h<200) return null;
 let fh=Math.min(h,Math.max(200,Math.floor(w*9/16))), fw=Math.min(w,Math.floor(fh*16/9));
 return [fw,fh];
}
function detach() {
 ++attempt; clearTimeout(timer);
 if(player) { player.destroy(); player=null; }
 if(frame) { frame.remove(); frame=null; }
}
function update(){
 const size = frameSize();
 if(!wf || document.hidden){ if(player && player.pauseVideo) player.pauseVideo(); return; }
 if(!size){ detach(); status.textContent = small; return; }
 if(frame){ frame.width=size[0]; frame.height=size[1]; return; }
 if(failed) return;
 if(!/^[A-Za-z0-9_-]{11}$/.test(video) && !/^[A-Za-z0-9_-]{2,150}$/.test(list)){ status.textContent = unavailable; return; }
 frame=document.createElement("iframe"); frame.id="youtube-player"; frame.title="YouTube";
 frame.allow="encrypted-media; picture-in-picture; fullscreen"; frame.allowFullscreen=true;
 frame.referrerPolicy="strict-origin-when-cross-origin"; frame.width=size[0]; frame.height=size[1];
 const src=new URL(/^[A-Za-z0-9_-]{11}$/.test(video) ? "/embed/"+video : "/embed/videoseries","https://www.youtube-nocookie.com");
 src.searchParams.set("enablejsapi","1"); src.searchParams.set("origin",location.origin);
 src.searchParams.set("playsinline","1");
 if(/^[A-Za-z0-9_-]{2,150}$/.test(list)) src.searchParams.set("list",list);
 const start=Number(params.get("start"));
 if(Number.isSafeInteger(start) && start>0 && start<=86400) src.searchParams.set("start",String(start));
 status.textContent=connecting; frame.src=src.href; stage.replaceChildren(frame);
 const run=++attempt;
 timer=setTimeout(()=>{ if(attempt===run) warn(unavailable); },12000);
 attachAPI();
}
function attachAPI(){
 if(!frame || player || !window.YT || !window.YT.Player) return;
 const run=attempt;
 player=new window.YT.Player(frame,{events:{
  onReady:()=>{ if(attempt!==run) return; clearTimeout(timer); warn(""); status.textContent=ready; if(!wf || document.hidden) player.pauseVideo(); },
  onError:e=>{ if(attempt!==run) return; clearTimeout(timer); failed=e.data===153?identity:[100,101,150].includes(e.data)?restricted:unavailable; status.textContent=ready; warn(failed); }
 }});
}
window.onYouTubeIframeAPIReady=attachAPI;
window.vantorynSetVisible=show=>{wf=show;update();};
document.addEventListener("visibilitychange",update);
// Observe the window, not the notice row, so an error cannot cause a layout loop.
window.addEventListener("resize",update);
update();
const api=document.createElement("script"); api.src="https://www.youtube.com/iframe_api"; api.onerror=()=>{ if(frame) warn(unavailable); }; document.head.append(api);
