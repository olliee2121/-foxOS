'use strict';

const $ = (id) => document.getElementById(id);
let requestToken = '';
let chatHistory = [];
let connectedToolCache = new Map();

async function getToken() {
  if (requestToken) return requestToken;
  const r = await fetch('/api/v1/session', {cache:'no-store'});
  if (!r.ok) throw new Error('Could not establish a local session');
  const data = await r.json(); requestToken = data.request_token; return requestToken;
}
async function api(path, options = {}) {
  const method = (options.method || 'GET').toUpperCase();
  const headers = new Headers(options.headers || {});
  if (options.body && !headers.has('Content-Type')) headers.set('Content-Type','application/json');
  if (!['GET','HEAD','OPTIONS'].includes(method)) headers.set('X-Olfox-Request', await getToken());
  const response = await fetch(path, {...options, method, headers, cache:'no-store'});
  const raw = await response.text();
  let body = {}; try { body = raw ? JSON.parse(raw) : {}; } catch { body = {error:raw}; }
  if (!response.ok) throw new Error(body.error || `Request failed (${response.status})`);
  return body;
}
const post = (path, body) => api(path, {method:'POST', body:JSON.stringify(body)});
const put = (path, body) => api(path, {method:'PUT', body:JSON.stringify(body)});
function note(id, text, isError=false) { const el=$(id); if(el){el.textContent=text;el.style.color=isError?'var(--bad)':'var(--muted)';} }
function addBubble(role, text) {
  const wrap=document.createElement('div'); wrap.className=`bubble ${role}`;
  const who=document.createElement('div'); who.className='who'; who.textContent=role==='user'?'You':'Olfox Assistant';
  const body=document.createElement('div'); body.textContent=text;
  wrap.append(who,body); $('chat-messages')?.append(wrap); if($('chat-messages')) $('chat-messages').scrollTop=$('chat-messages').scrollHeight;
  return wrap;
}
function setPill(el,text,good=false) { if(!el)return; el.textContent=text; el.className='pill'; if(good)el.style.color='var(--good)'; }

async function loadStatus() {
  try {
    const s=await api('/api/v1/status');
    const ok=!!s.ollama.available;
    if($('service-dot')) $('service-dot').className='status-dot '+(ok?'ok':'warn');
    if($('service-label')) $('service-label').textContent=ok?'Local Ollama connected':'Local Ollama not running';
    setPill($('ollama-pill'),ok?'Connected':'Offline',ok);
    if($('model-count')) $('model-count').textContent=String(s.ollama.models ?? 0);
    if($('ollama-detail')) $('ollama-detail').textContent=ok?`Connected at ${s.ollama.url}`:(s.ollama.message||'Start Ollama to use local models.');
    if($('about-ollama')) $('about-ollama').textContent=ok?'Online':'Offline';
    if($('about-mcp')) $('about-mcp').textContent=String(s.mcp_configured ?? 0);
    if($('diagnostics')) renderDiagnostics(s);
  } catch(e) { if($('service-label')) $('service-label').textContent='Assistant service unavailable'; if($('diagnostics')) $('diagnostics').textContent=e.message; }
}
function renderDiagnostics(s) {
  const root=$('diagnostics'); root.replaceChildren();
  const items=[['Local Ollama',s.ollama.available?'Available':'Not responding',!!s.ollama.available],['Desktop Secret Service',s.secret_service_available?'Available':'Unavailable',!!s.secret_service_available],['Configured MCP servers',String(s.mcp_configured),true],['Permission boundary',s.permissions,true],['Local API',`Version ${s.version}`,true]];
  for(const [name,value,good] of items){const row=document.createElement('div');row.className='list-item';const left=document.createElement('div');const strong=document.createElement('strong');strong.textContent=name;const small=document.createElement('small');small.textContent=value;left.append(strong,small);const pill=document.createElement('span');pill.className='pill';pill.textContent=good?'OK':'Needs attention';pill.style.color=good?'var(--good)':'var(--warn)';row.append(left,pill);root.append(row);}
}

async function initAI() {
  await loadStatus();
  const provider=$('provider'), model=$('model');
  try { const s=await api('/api/v1/settings'); if(provider) provider.value=s.default_provider||'local'; if(model)model.value=s.default_model||''; } catch {}
  $('provider')?.addEventListener('change',()=>{if(provider.value==='local')loadModels();else note('ollama-detail','Enter the model ID configured with your cloud provider.');});
  $('refresh-models')?.addEventListener('click',loadModels);
  $('chat-form')?.addEventListener('submit',sendChat);
  $('pull-toggle')?.addEventListener('click',()=>$('pull-panel').classList.toggle('hidden'));
  $('pull-model-button')?.addEventListener('click',pullModel);
  if(provider?.value==='local') await loadModels();
}
async function loadModels() {
  if($('provider')?.value!=='local') {note('ollama-detail','Cloud model discovery is not available here. Enter the model ID configured with your provider.');return;}
  try {
    const data=await api('/api/v1/models'); const list=data.models||[];
    if(list.length===0){note('ollama-detail','No models installed. Use “Install a model” to download one.');return;}
    const datalist=$('available-models'); datalist.replaceChildren();
    for(const item of list){const opt=document.createElement('option');opt.value=item.name;opt.label=`${item.name} · ${(item.size/1073741824).toFixed(1)} GB`;datalist.append(opt);}
    note('ollama-detail',`${list.length} local model(s) available.`);
  } catch(e) { note('ollama-detail',e.message,true); }
}
function currentModel(){return $('model')?.value||'';}
async function sendChat(event) {
  event.preventDefault(); const text=$('prompt').value.trim(); if(!text)return;
  const provider=$('provider').value, model=currentModel();
  if(!model){addBubble('assistant','Choose a model first. For local AI, install a model from the panel.');return;}
  $('prompt').value=''; addBubble('user',text); chatHistory.push({role:'user',content:text});
  const pending=addBubble('assistant','Thinking…');
  try {
    const result=await post('/api/v1/chat',{provider,model,messages:chatHistory.slice(-40)});
    pending.lastChild.textContent=result.content||'(The model returned an empty response.)';
    chatHistory.push({role:'assistant',content:result.content||''});
  } catch(e) { pending.lastChild.textContent=`Request failed: ${e.message}`; }
}
async function pullModel() {
  const model=$('pull-model').value.trim(); if(!model){note('ollama-detail','Enter a model name first.',true);return;}
  $('pull-model-button').disabled=true; $('pull-model-button').textContent='Downloading…'; note('ollama-detail',`Pulling ${model}. This can take a while and uses disk space.`);
  try { await post('/api/v1/models/pull',{model}); note('ollama-detail',`${model} downloaded successfully.`); $('pull-panel').classList.add('hidden'); await loadStatus(); await loadModels(); }
  catch(e){note('ollama-detail',e.message,true);} finally{$('pull-model-button').disabled=false;$('pull-model-button').textContent='Download model';}
}

async function initSettings() {
  try {
    const s=await api('/api/v1/settings'); $('default-provider').value=s.default_provider||'local'; $('default-model').value=s.default_model||''; $('ollama-url').value=s.ollama_url||'http://127.0.0.1:11434'; $('theme-setting').value=s.theme||'system';
    const p=await api('/api/v1/providers'); renderKeyStates(p);
  } catch(e){note('settings-feedback',e.message,true);}
  $('save-settings')?.addEventListener('click',async()=>{
    const settings={schema_version:1,default_provider:$('default-provider').value,default_model:$('default-model').value.trim(),ollama_url:$('ollama-url').value.trim(),theme:$('theme-setting').value,mcp_servers:(await api('/api/v1/settings')).mcp_servers||[]};
    try{await put('/api/v1/settings',settings);note('settings-feedback','Settings saved.');}catch(e){note('settings-feedback',e.message,true);}
  });
  $('save-key')?.addEventListener('click',saveKey); $('remove-key')?.addEventListener('click',removeKey);
}
function renderKeyStates(data) {
  const root=$('key-status');root.replaceChildren();
  for(const p of ['openai','anthropic','ollama-cloud']){const row=document.createElement('div');row.className='list-item';const left=document.createElement('div');const strong=document.createElement('strong');strong.textContent=p==='ollama-cloud'?'Ollama Cloud':p[0].toUpperCase()+p.slice(1);const small=document.createElement('small');small.textContent=data[p]?.key_saved?'Credential saved in desktop keyring':'No credential saved';left.append(strong,small);const pill=document.createElement('span');pill.className='pill';pill.textContent=data[p]?.key_saved?'Saved':'Not configured';pill.style.color=data[p]?.key_saved?'var(--good)':'var(--muted)';row.append(left,pill);root.append(row);}
}
async function saveKey(){const p=$('key-provider').value,key=$('provider-key').value;if(!key.trim()){note('key-feedback','Enter an API key first.',true);return;}try{await put(`/api/v1/keys/${encodeURIComponent(p)}`,{key});$('provider-key').value='';renderKeyStates(await api('/api/v1/providers'));note('key-feedback','Credential saved in the desktop keyring.');}catch(e){note('key-feedback',e.message,true);}}
async function removeKey(){const p=$('key-provider').value;if(!confirm(`Remove the saved ${p} API key from the desktop keyring?`))return;try{await api(`/api/v1/keys/${encodeURIComponent(p)}`,{method:'DELETE'});renderKeyStates(await api('/api/v1/providers'));note('key-feedback','Saved credential removed.');}catch(e){note('key-feedback',e.message,true);}}

async function initMCP(){
  $('mcp-form')?.addEventListener('submit',saveMCP);$('refresh-mcp')?.addEventListener('click',loadMCP);await loadMCP();
}
async function saveMCP(e){e.preventDefault();let args;try{args=JSON.parse($('mcp-args').value||'[]');if(!Array.isArray(args)||args.some(x=>typeof x!=='string'))throw new Error('Arguments must be an array of strings.');}catch(err){note('mcp-feedback',err.message,true);return;}
 const body={id:$('mcp-id').value.trim(),name:$('mcp-name').value.trim(),command:$('mcp-command').value.trim(),args,enabled:$('mcp-enabled').checked};
 try{await post('/api/v1/mcp/servers',body);note('mcp-feedback','Connection saved. You can connect it from the list.');await loadMCP();}catch(err){note('mcp-feedback',err.message,true);}}
async function loadMCP(){const root=$('mcp-list');if(!root)return;root.replaceChildren();try{const data=await api('/api/v1/mcp/servers');if(!data.servers.length){const empty=document.createElement('div');empty.className='empty';empty.textContent='No MCP servers configured. Add a trusted local server above.';root.append(empty);return;}
 for(const server of data.servers){const row=document.createElement('div');row.className='list-item';const left=document.createElement('div');const strong=document.createElement('strong');strong.textContent=server.name;const small=document.createElement('small');small.textContent=`${server.command} ${server.args?.join(' ')||''}`;left.append(strong,small);const actions=document.createElement('div');actions.className='row';const connect=document.createElement('button');connect.className='btn primary';connect.textContent=connectedToolCache.has(server.id)?'Reconnect':'Connect';connect.addEventListener('click',()=>connectMCP(server));const remove=document.createElement('button');remove.className='btn danger';remove.textContent='Remove';remove.addEventListener('click',()=>deleteMCP(server));actions.append(connect,remove);row.append(left,actions);root.append(row);}
 }catch(e){root.textContent=e.message;}}
async function connectMCP(server){const area=$('tool-area');area.textContent='Starting local MCP process and discovering tools…';try{const data=await post(`/api/v1/mcp/servers/${encodeURIComponent(server.id)}/connect`,{});connectedToolCache.set(server.id,data.tools||[]);renderTools(server,data.tools||[]);note('mcp-feedback',`${data.tools.length} tools discovered. Review each before using.`);}catch(e){area.textContent=`Connection failed: ${e.message}`;}}
function renderTools(server,tools){const root=$('tool-area');root.replaceChildren();if(!tools.length){root.textContent='Connected. This server did not advertise tools.';return;}
 for(const tool of tools){const panel=document.createElement('section');panel.className='list-item';panel.style.display='block';const top=document.createElement('div');top.className='row spread';const title=document.createElement('strong');title.textContent=tool.title||tool.name;const pill=document.createElement('span');pill.className='pill';pill.textContent='Approval required';top.append(title,pill);const description=document.createElement('small');description.textContent=tool.description||tool.name;description.style.display='block';description.style.margin='7px 0';const schema=document.createElement('pre');schema.className='pre';try{const input=typeof tool.inputSchema==='string'?JSON.parse(tool.inputSchema):tool.inputSchema;schema.textContent=input?JSON.stringify(input,null,2):'No input schema supplied.';}catch{schema.textContent='Input schema could not be parsed.';}const args=document.createElement('textarea');args.className='input';args.value='{}';args.setAttribute('aria-label',`JSON arguments for ${tool.name}`);args.placeholder='{}';const run=document.createElement('button');run.className='btn primary';run.textContent='Review and run';run.style.marginTop='9px';run.addEventListener('click',()=>invokeTool(server,tool,args.value));panel.append(top,description,schema,args,run);root.append(panel);}
}
async function invokeTool(server,tool,argsText){let args;try{args=JSON.parse(argsText);if(!args||Array.isArray(args)||typeof args!=='object')throw new Error('Arguments must be a JSON object.');}catch(e){alert(e.message);return;}
 const preview=JSON.stringify(args,null,2);if(!confirm(`Run MCP tool “${tool.name}” on ${server.name}?\n\nArguments:\n${preview}\n\nThe tool runs with your normal user permissions. Continue?`))return;
 try{const data=await post(`/api/v1/mcp/servers/${encodeURIComponent(server.id)}/tools/${encodeURIComponent(tool.name)}/call`,{arguments:args,approved:true});const out=document.createElement('pre');out.className='pre';out.textContent=JSON.stringify(data.result,null,2);$('tool-area').append(out);}catch(e){alert(`Tool call failed: ${e.message}`);}}
async function deleteMCP(server){if(!confirm(`Remove ${server.name} and disconnect it?`))return;try{await api(`/api/v1/mcp/servers/${encodeURIComponent(server.id)}`,{method:'DELETE'});connectedToolCache.delete(server.id);$('tool-area').textContent='Connection removed.';await loadMCP();}catch(e){note('mcp-feedback',e.message,true);}}


async function initModels() {
  $('models-refresh')?.addEventListener('click', loadModelLibrary);
  $('models-filter')?.addEventListener('input', filterModelLibrary);
  $('models-pull-button')?.addEventListener('click', pullModelFromLibrary);
  await loadModelLibrary();
}
function filterModelLibrary() {
  const q = ($('models-filter')?.value || '').trim().toLowerCase();
  document.querySelectorAll('[data-model-name]').forEach(row => {
    row.hidden = !row.dataset.modelName.toLowerCase().includes(q);
  });
}
async function loadModelLibrary() {
  const root = $('models-list');
  if (!root) return;
  root.replaceChildren();
  try {
    const data = await api('/api/v1/models');
    const models = data.models || [];
    if (!models.length) {
      const empty = document.createElement('div'); empty.className = 'empty';
      empty.textContent = 'No local models are installed. Download one from the panel on this page.';
      root.append(empty); note('models-feedback', 'Ollama is responding, but its model library is empty.'); return;
    }
    for (const model of models) {
      const row = document.createElement('div'); row.className = 'list-item';
      row.dataset.modelName = model.name || '';
      const left = document.createElement('div');
      const name = document.createElement('strong'); name.textContent = model.name || 'Unnamed model';
      const detail = document.createElement('small');
      const size = Number(model.size || 0);
      detail.textContent = `${size ? (size / 1073741824).toFixed(2) + ' GB' : 'Size not reported'}${model.modified_at ? ' · Updated ' + model.modified_at : ''}`;
      left.append(name, detail);
      const use = document.createElement('a'); use.className = 'btn'; use.href = '/ai/'; use.textContent = 'Use in chat';
      row.append(left, use); root.append(row);
    }
    note('models-feedback', `${models.length} installed local model(s).`);
    filterModelLibrary();
  } catch (e) {
    const empty = document.createElement('div'); empty.className = 'empty'; empty.textContent = `Could not reach local Ollama: ${e.message}`; root.append(empty);
    note('models-feedback', 'Start Ollama and refresh the list.', true);
  }
}
async function pullModelFromLibrary() {
  const name = $('models-pull-name')?.value.trim();
  if (!name) { note('models-pull-feedback', 'Enter a model name first.', true); return; }
  const button = $('models-pull-button'); button.disabled = true; button.textContent = 'Downloading…';
  note('models-pull-feedback', `Downloading ${name}. Large models can take several minutes and use substantial disk space.`);
  try {
    await post('/api/v1/models/pull', {model:name});
    $('models-pull-name').value = '';
    note('models-pull-feedback', `${name} downloaded successfully.`);
    await loadModelLibrary();
  } catch (e) { note('models-pull-feedback', e.message, true); }
  finally { button.disabled = false; button.textContent = 'Download model'; }
}
async function initPrivacy() {
  $('privacy-refresh')?.addEventListener('click', loadPrivacyStatus);
  await loadPrivacyStatus();
}
async function loadPrivacyStatus() {
  const root = $('privacy-status'); if (!root) return;
  root.replaceChildren();
  try {
    const [status, providers] = await Promise.all([api('/api/v1/status'), api('/api/v1/providers')]);
    const items = [
      ['Ollama', status.ollama.available ? 'Available on this device' : 'Not responding', !!status.ollama.available],
      ['Desktop keyring', status.secret_service_available ? 'Secret Service available' : 'Unavailable; cloud keys disabled', !!status.secret_service_available],
      ['Cloud credentials', ['openai','anthropic','ollama-cloud'].filter(p => providers[p]?.key_saved).length + ' provider key(s) saved', true],
      ['MCP connections', `${status.mcp_configured} configured`, true],
      ['Process privilege', 'Unprivileged user process', true]
    ];
    for (const [label, value, good] of items) {
      const row=document.createElement('div'); row.className='list-item';
      const left=document.createElement('div'); const strong=document.createElement('strong'); strong.textContent=label;
      const small=document.createElement('small'); small.textContent=value; left.append(strong,small);
      const pill=document.createElement('span'); pill.className='pill'; pill.textContent=good?'Reported':'Unavailable';
      row.append(left,pill); root.append(row);
    }
  } catch (e) { const msg=document.createElement('div');msg.className='empty';msg.textContent=e.message;root.append(msg); }
}
async function initHelp() {
  $('copy-diagnostics')?.addEventListener('click', async () => {
    try {
      const s = await api('/api/v1/status');
      const summary = [
        `olfoxOS AI ${s.version}`,
        `Ollama: ${s.ollama.available ? 'available' : 'not responding'}`,
        `Ollama models: ${s.ollama.models}`,
        `Secret Service: ${s.secret_service_available ? 'available' : 'unavailable'}`,
        `MCP servers configured: ${s.mcp_configured}`,
        `Permissions: ${s.permissions}`
      ].join('\n');
      await navigator.clipboard.writeText(summary);
      note('help-feedback', 'Safe diagnostics copied.');
    } catch (e) { note('help-feedback', `Could not copy diagnostics: ${e.message}`, true); }
  });
}

async function initAbout(){await loadStatus();$('refresh-status')?.addEventListener('click',loadStatus);}
document.addEventListener('DOMContentLoaded',async()=>{
 try { await getToken(); } catch(e) { console.error(e); }
 const page=document.body.dataset.page;
 if(page==='ai')await initAI(); else if(page==='settings')await initSettings(); else if(page==='mcp')await initMCP(); else if(page==='models')await initModels(); else if(page==='privacy')await initPrivacy(); else if(page==='help')await initHelp(); else if(page==='about')await initAbout();
});
