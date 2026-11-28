'use strict';
(() => {
  const $ = (id) => document.getElementById(id);
  let base = 'http://127.0.0.1:9418';
  let token = '';
  let media = [];
  let vms = [];
  const bytes = (n) => { if (!n) return '0 B'; const units=['B','KiB','MiB','GiB','TiB']; let i=0,v=n; while(v>=1024&&i<units.length-1){v/=1024;i++;} return `${v.toFixed(i?1:0)} ${units[i]}`; };
  function status(id, text, kind='') { const el=$(id); el.textContent=text; el.className=`control-status ${kind}`; }
  function endpoint(path) { return `${base}${path}`; }
  async function api(path, options={}) {
    const headers=new Headers(options.headers||{});
    if(options.method && options.method!=='GET') headers.set('X-Olfox-Request',token);
    const r=await fetch(endpoint(path),{...options,headers,cache:'no-store'});
    const raw=await r.text(); let data={}; try{data=raw?JSON.parse(raw):{};}catch{data={error:raw};}
    if(!r.ok) throw new Error(data.error||`VM agent request failed (${r.status})`);
    return data;
  }
  async function connect(url) {
    const parsed=new URL(url);
    if(!['http:','https:'].includes(parsed.protocol)||!['127.0.0.1','localhost','[::1]'].includes(parsed.hostname)) throw new Error('The VM agent must use a loopback address such as http://127.0.0.1:9418.');
    if(parsed.username||parsed.password||parsed.search||parsed.hash||parsed.pathname!=='/') throw new Error('Enter only the local agent origin, without credentials or a path.');
    base=parsed.origin;
    const session=await api('/api/v1/session'); token=session.request_token;
    const health=await api('/api/v1/health');
    $('agent-capabilities').textContent=`VM agent connected · QEMU ${health.qemu?'available':'not installed'} · qemu-img ${health.qemuImg?'available':'not installed'}`;
    status('connect-status','Connected to this computer.','success');
    await refreshAll();
  }
  function xhrUpload(file, kind) {
    return new Promise((resolve,reject)=>{
      const form=new FormData(); form.append('kind',kind); form.append('file',file,file.name);
      const xhr=new XMLHttpRequest(); xhr.open('POST',endpoint('/api/v1/media')); xhr.setRequestHeader('X-Olfox-Request',token);
      xhr.upload.onprogress=(e)=>{if(e.lengthComputable){$('upload-progress').style.width=`${Math.round(e.loaded/e.total*100)}%`;status('upload-status',`Importing ${file.name}: ${bytes(e.loaded)} / ${bytes(e.total)}`);}};
      xhr.onload=()=>{let data={};try{data=JSON.parse(xhr.responseText||'{}');}catch{} if(xhr.status>=200&&xhr.status<300)resolve(data);else reject(new Error(data.error||`Upload failed (${xhr.status})`));};
      xhr.onerror=()=>reject(new Error('Upload network error. Check that the VM agent is running.'));
      xhr.onabort=()=>reject(new Error('Upload cancelled.'));
      xhr.send(form);
    });
  }
  function renderMedia() {
    const box=$('media-list'); box.replaceChildren();
    if(!media.length){box.textContent='No imported media yet.';return;}
    for(const item of media){const row=document.createElement('div');row.className='control-row';const info=document.createElement('div');const name=document.createElement('strong');name.textContent=item.name;const meta=document.createElement('small');meta.textContent=`${item.kind==='installer'?'Installer ISO':'Virtual disk'} · ${item.format} · ${bytes(item.size)}${item.virtualSize?` · virtual size ${bytes(item.virtualSize)}`:''}`;info.append(name,meta);const tag=document.createElement('span');tag.className='control-pill';tag.textContent=item.kind==='installer'?'ISO':'DISK';row.append(info,tag);box.append(row);}
    const iso=$('installer-select'),disk=$('disk-select');iso.replaceChildren(new Option('No installer ISO',''));disk.replaceChildren(new Option('Create a blank disk',''));
    for(const item of media){const option=new Option(`${item.name} · ${bytes(item.size)}`,item.id);if(item.kind==='installer')iso.add(option);else disk.add(option);}
  }
  async function refreshMedia(){const d=await api('/api/v1/media');media=d.media||[];renderMedia();}
  function renderVMs(){const box=$('vm-list');box.replaceChildren();if(!vms.length){box.textContent='No virtual machines created yet.';return;}for(const item of vms){const cfg=item.config;const row=document.createElement('div');row.className='control-row';const left=document.createElement('div');const name=document.createElement('strong');name.textContent=cfg.name;const detail=document.createElement('small');detail.textContent=`${cfg.cpus} CPU · ${cfg.memoryMiB} MiB RAM · ${cfg.diskGiB} GiB disk`;left.append(name,detail);const right=document.createElement('div');right.className='control-actions';const state=document.createElement('span');state.className='control-pill';state.textContent=item.running?'Running':'Stopped';const action=document.createElement('button');action.className='control-button';action.textContent=item.running?'Stop':'Start';action.addEventListener('click',()=>vmAction(cfg.name,item.running?'stop':'start'));const logs=document.createElement('button');logs.className='control-button';logs.textContent='Logs';logs.addEventListener('click',()=>showLogs(cfg.name));const remove=document.createElement('button');remove.className='control-button danger';remove.textContent='Remove';remove.addEventListener('click',()=>removeVM(cfg.name));right.append(state,action,logs,remove);row.append(left,right);box.append(row);}}
  async function refreshVMs(){const d=await api('/api/v1/vms');vms=d.vms||[];renderVMs();}
  async function refreshAll(){await Promise.all([refreshMedia(),refreshVMs()]);}
  async function vmAction(name,action){try{await api(`/api/v1/vms/${encodeURIComponent(name)}/${action}`,{method:'POST'});status('create-status',`${name}: ${action} request completed. QEMU display runs locally.`,'success');await refreshVMs();}catch(e){status('create-status',e.message,'error');}}
  async function showLogs(name){try{const d=await api(`/api/v1/vms/${encodeURIComponent(name)}/logs`);status('create-status',`${name} logs:\n${d.logs||'(empty)'}`);}catch(e){status('create-status',e.message,'error');}}
  async function removeVM(name){if(!window.confirm(`Remove ${name} and its virtual disk? This cannot be undone.`))return;try{await api(`/api/v1/vms/${encodeURIComponent(name)}`,{method:'DELETE'});await refreshVMs();status('create-status',`${name} removed.`,'success');}catch(e){status('create-status',e.message,'error');}}
  $('connect-form').addEventListener('submit',async e=>{e.preventDefault();try{await connect($('agent-url').value.trim());}catch(err){token='';status('connect-status',`${err.message} Set the exact website origin in the agent service configuration.`, 'error');}});
  $('upload-form').addEventListener('submit',async e=>{e.preventDefault();if(!token){status('upload-status','Connect to the local VM agent first.','error');return;}const file=$('media-file').files[0];if(!file){status('upload-status','Choose a file first.','error');return;}const kind=$('media-kind').value;if(kind==='installer'&&!file.name.toLowerCase().endsWith('.iso')){status('upload-status','Choose a .iso file for installer media.','error');return;}if(kind==='disk'&&!/\.(img|raw|qcow2|vdi|vhd|vhdx|vmdk)$/i.test(file.name)){status('upload-status','Choose a supported virtual disk image.','error');return;}try{$('upload-progress').style.width='0%';const result=await xhrUpload(file,kind);status('upload-status',`Imported ${result.name} · ${result.format} · ${bytes(result.size)}.`,'success');$('media-file').value='';await refreshMedia();}catch(err){status('upload-status',err.message,'error');}});
  $('create-form').addEventListener('submit',async e=>{e.preventDefault();if(!token){status('create-status','Connect to the local VM agent first.','error');return;}const body={name:$('vm-name').value.trim(),cpus:Number($('vm-cpus').value),memoryMiB:Number($('vm-memory').value),diskGiB:Number($('vm-disk').value),installerMediaId:$('installer-select').value,diskMediaId:$('disk-select').value};try{const result=await api('/api/v1/vms',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});status('create-status',`Created ${result.name}. Start it from the VM list.`,'success');await refreshVMs();}catch(err){status('create-status',err.message,'error');}});
  $('refresh-vms').addEventListener('click',async()=>{try{await refreshAll();}catch(e){status('connect-status',e.message,'error');}});
})();
