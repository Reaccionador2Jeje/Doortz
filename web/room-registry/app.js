(() => {
  const $ = (id) => document.getElementById(id);
  const params = new URLSearchParams(location.search);
  const stored = localStorage.getItem("room-registry-url") || "";
  let api = (params.get("api") || stored || "http://127.0.0.1:8080").replace(/\/$/, "");
  let packages = [];
  const status = (message, error=false) => { $("status").textContent=message; $("status").className="status"+(error?" error":""); };
  const escapeHTML = (value="") => String(value).replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
  const date = (value) => { const d=new Date(value); return Number.isNaN(d.getTime())?"":d.toLocaleDateString(); };
  async function request(path) {
    const response=await fetch(api+path,{headers:{Accept:"application/json"}});
    if(!response.ok) throw new Error("Registry returned HTTP "+response.status);
    return response.json();
  }
  function render(items) {
    packages=items; $("packages").innerHTML="";
    $("result-count").textContent=items.length+" PACKAGE"+(items.length===1?"":"S");
    if(!items.length){status("No packages found. Try another search or connect a registry containing packages.");return;}
    status("Showing packages from "+api);
    for(const p of items){
      const card=document.createElement("button");card.type="button";card.className="package";
      card.innerHTML='<div class="package-top"><span class="package-name">'+escapeHTML(p.name)+'</span><span class="version">v'+escapeHTML(p.version)+'</span></div><p class="description">'+escapeHTML(p.description||"A package for the Doortz ecosystem.")+'</p><div class="package-foot"><span>ROOM PACKAGE</span><span>'+escapeHTML(date(p.published_at))+'</span></div>';
      card.addEventListener("click",()=>showDetail(p.name));$("packages").append(card);
    }
  }
  async function search(q="") {
    $("detail").classList.add("hidden");$("catalog").classList.remove("hidden");status("Loading packages…");
    try{render(await request("/v1/packages?q="+encodeURIComponent(q)));}catch(e){$("result-count").textContent="OFFLINE";status(e.message+". Check the registry URL and CORS settings.",true);$("packages").innerHTML="";}
  }
  async function showDetail(name) {
    $("catalog").classList.add("hidden");$("detail").classList.remove("hidden");$("detail-content").innerHTML='<div class="status">Loading package details…</div>';
    try{
      const [p,versions]=await Promise.all([request("/v1/packages/"+encodeURIComponent(name)),request("/v1/packages/"+encodeURIComponent(name)+"/versions")]);
      $("detail-content").innerHTML='<div class="detail-card"><div class="eyebrow">ROOM PACKAGE</div><h2 class="detail-title">'+escapeHTML(p.name)+'</h2><p class="detail-desc">'+escapeHTML(p.description||"No description provided.")+'</p><div class="command"><code>room install '+escapeHTML(p.name)+'</code><button id="copy-command" type="button">Copy</button></div><div class="package-foot"><span>LATEST: '+escapeHTML(p.version)+'</span><span>SHA-256: '+escapeHTML((p.sha256||"").slice(0,16))+'…</span></div><div class="versions"><h3>Versions ('+versions.length+')</h3>'+versions.map(v=>'<div class="version-row"><strong>'+escapeHTML(v.version)+'</strong><span>'+escapeHTML(date(v.published_at))+'</span></div>').join("")+'</div></div>';
      $("copy-command").addEventListener("click",async()=>{try{await navigator.clipboard.writeText("room install "+p.name);$("copy-command").textContent="Copied";}catch{$("copy-command").textContent="Copy unavailable";}});
    }catch(e){$("detail-content").innerHTML='<div class="status error">'+escapeHTML(e.message)+'</div>';}
  }
  $("search-form").addEventListener("submit",e=>{e.preventDefault();search($("query").value.trim());});
  $("back").addEventListener("click",()=>{$("detail").classList.add("hidden");$("catalog").classList.remove("hidden");});
  $("connection-form").addEventListener("submit",e=>{e.preventDefault();api=$("api-url").value.trim().replace(/\/$/,"");localStorage.setItem("room-registry-url",api);search($("query").value.trim());});
  $("api-url").value=api;
  search(params.get("q")||"");
})();