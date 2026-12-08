'use strict';
const text = {
 brand:['خانه‌نت','Khaneh Net'], tagline:['پایش شبکهٔ خانگی','Home network diagnostics'],
 title:['خانه‌نت | بررسی مودم','Khaneh Net | Router diagnostics'], local:['اجرا روی همین دستگاه','Runs on this device'],
 dashboard:['داشبورد عیب‌یابی','Diagnostics dashboard'], headline:['مودم خانه‌ات زیر ذره‌بین','Take a closer look at your router'],
 intro:['سیگنال وای‌فای را ببین، سرویس‌های معمول مودم را بررسی کن و بدان چه تنظیماتی ارزش بازبینی دارند.','See Wi-Fi signal strength, check common services on your router, and find settings worth reviewing.'],
 gateway:['دروازهٔ فعال','Active gateway'], visible:['شبکه‌های قابل رؤیت','Visible networks'], scope:['دامنهٔ بررسی','Audit scope'], scopeVal:['فقط مودم متصل','Connected router only'],
 wifiSection:['۰۱ / وای‌فای','01 / WI-FI'], wifiTitle:['شبکه‌های اطراف','Nearby networks'], refresh:['تازه‌سازی','Refresh'],
 wifiHelp:['برای تغییر شبکه، از تنظیمات وای‌فای سیستم استفاده کن؛ شبکه‌های اطراف فقط نمایش داده می‌شوند.','To switch networks, use your device’s Wi-Fi settings. Nearby networks are listed for reference only.'],
 auditSection:['۰۲ / عیب‌یابی','02 / DIAGNOSTICS'], auditTitle:['بررسی مودم متصل','Check the connected router'],
 auditHelp:['پنج اتصال کوتاه TCP، بدون ارسال رمز یا دادهٔ برنامه، فقط به دروازهٔ خصوصی همین اتصال.','Five brief TCP connections to the current private Wi-Fi gateway. No login or application data is sent.'],
 consent:['این مودم متعلق به من است یا اجازهٔ بررسی‌اش را دارم.','I own this router or have permission to check it.'],
 auditStart:['شروع بررسی','Start audit'], ports:['وضعیت سرویس‌ها','Service results'],
 portsHelp:['«باز» فقط یعنی اتصال برقرار شد، نه اینکه سرویس امن یا از اینترنت قابل دسترس است. زمان نمایش‌داده‌شده، تأخیر برقراری همان اتصال است.','“Open” means the connection succeeded. It does not show whether a service is safe or accessible from the internet. Timing is for that connection only.'],
 checkSection:['۰۳ / تنظیمات پیشنهادی','03 / ROUTER CHECKLIST'], checkTitle:['چه چیزهایی را در پنل مودم چک کنم؟','What should I check in my router settings?'],
 cryptoTitle:['رمزنگاری وای‌فای','Wi-Fi encryption'], cryptoHelp:['در صورت پشتیبانی از WPA3 یا WPA2-AES و یک رمز یکتا استفاده کن. نام حالت امنیتی در فهرست از سیستم‌عامل می‌آید.','Where supported, use WPA3 or WPA2-AES and a unique password. Security modes in the list are reported by your device.'],
 firmwareTitle:['فرم‌ور به‌روز','Firmware updates'], firmwareHelp:['مدل و نسخه را در پنل مودم با راهنمای سازنده مقایسه کن. این ابزار نسخهٔ فرم‌ور را حدس نمی‌زند.','Compare the model and firmware version in your router settings with the manufacturer’s guidance. This app does not detect firmware versions.'],
 accessTitle:['دسترسی مدیریتی','Admin access'], accessHelp:['مدیریت از اینترنت، WPS و سرویس‌هایی را که نیاز نداری خاموش کن. باز بودن یک پورت داخلی به معنی باز بودن از اینترنت نیست.','Turn off remote administration, WPS and services you do not need. An open local port is not necessarily open to the internet.'],
 footer:['خانه‌نت · بدون حساب کاربری یا ارسال گزارش','Khaneh Net · No account or report uploads'], quit:['برای خروج، پنجرهٔ برنامه را ببند.','To quit, close the app’s console window.'],
 preferences:['ترجیحات برنامه','App preferences'], settings:['تنظیمات','Settings'], close:['بستن','Close'], language:['زبان','Language'], save:['ذخیره','Save'],
 languageHelp:['زبان و جهت نمایش را انتخاب کن. انتخابت روی همین دستگاه ذخیره می‌شود.','Choose the display language and direction. Your choice is saved on this device.'],
 updates:['به‌روزرسانی','Updates'], updatesHelp:['بررسی نسخه تنها پس از کلیک روی دکمه انجام می‌شود و به GitHub وصل می‌شود.','The app contacts GitHub only when you choose to check for a new version.'],
 updateCheck:['بررسی نسخهٔ جدید','Check for updates'], updateInstall:['دانلود و آماده‌سازی','Download and prepare'],
 installHelp:['در صورت تأیید، نسخه دانلود و اعتبارسنجی می‌شود. فایل فعلی دست‌نخورده می‌ماند.','If you continue, the app downloads and verifies the update. Your current executable stays unchanged.'],
 replaceHelp:['برای تکمیل به‌روزرسانی، برنامه را ببند و فایل اجرایی فعلی را با فایل آماده‌شده جایگزین کن.','To finish updating, close the app and replace the old executable with the prepared file.'],
 openFolder:['باز کردن پوشه','Open folder'], folderOpened:['پوشهٔ فایل آماده‌شده باز شد.','Opened the folder containing the prepared file.'],
 settingsLoad:['در حال خواندن تنظیمات…','Loading settings…'], settingsSaved:['زبان روی همین دستگاه ذخیره شد.','Language saved on this device.'],
 settingsSaving:['در حال ذخیرهٔ زبان…','Saving language…'], boot:['در حال خواندن فهرست…','Reading the Wi-Fi list…'],
 gatewayLoading:['در حال شناسایی دروازه…','Finding the active gateway…'],
 wifiEmpty:['سیستم‌عامل شبکه‌ای گزارش نکرد.','Your device reported no nearby networks.'],
 auditReady:['آماده؛ پس از تأیید مالکیت، بررسی را شروع کن.','Confirm that you have permission to start the audit.'],
 auditNoGateway:['مودم مجاز پیدا نشد؛ اتصال وای‌فای را بررسی کن.','No eligible router found. Check your Wi-Fi connection.'],
 auditUnavailable:['بررسی در دسترس نیست.','The audit is unavailable.'],
 auditRunning:['در حال بررسی پنج سرویس…','Checking five services…'],
 auditResult:['بررسی تمام شد. نتیجه‌ها فقط وضعیت سرویس‌های محلی را نشان می‌دهند.','Audit complete. These results apply to local services only.'],
 telnet:['Telnet باز است؛ اگر نیازی به آن نداری در پنل مودم غیرفعالش کن.','Telnet is open. If you do not use it, turn it off in your router settings.'],
 connected:['متصل','Connected'], securityOpen:['بدون رمزنگاری','Unencrypted'], securityUnknown:['نوع امنیت نامشخص','Security unknown'],
 signalUnknown:['نامشخص','Unknown'], percent:['{value}٪','{value}%'], portOpen:['باز · {ms} میلی‌ثانیه','Open · {ms} ms'], underOne:['کمتر از ۱','<1'],
 refused:['اتصال رد شد','Connection refused'], noResponse:['پاسخی نرسید','No response'],
 request_failed:['ارتباط با برنامه برقرار نشد. دوباره امتحان کن.','Could not reach the app. Try again.'],
 action_failed:['درخواست کامل نشد. دوباره امتحان کن.','Could not complete the request. Try again.'],
 wifi_unavailable:['فهرست وای‌فای در دسترس نیست. مجوز مکان ویندوز یا NetworkManager لینوکس را بررسی کن.','Wi-Fi list unavailable. Check Windows Location access or Linux NetworkManager.'],
 wifi_none:['شبکه‌ای گزارش نشد. از روشن بودن وای‌فای و دسترسی مکان در ویندوز مطمئن شو.','No Wi-Fi networks were reported. Check that Wi-Fi is on and Location access is enabled on Windows.'],
 no_route:['دروازهٔ خصوصی روی اتصال فعال وای‌فای پیدا نشد. به وای‌فای خانه وصل شو یا VPN را بررسی کن.','No private gateway on the active Wi-Fi interface. Connect to your home Wi-Fi or check your VPN.'],
 wifi_and_no_route:['فهرست وای‌فای و دروازهٔ خصوصی در دسترس نیستند. اتصال وای‌فای، مجوز مکان یا NetworkManager را بررسی کن.','Neither Wi-Fi inventory nor a private gateway is available. Check Wi-Fi, Location access or NetworkManager.'],
 stale_scope:['اتصال عوض شده است. فهرست را تازه کن و دوباره امتحان کن.','The connection changed. Refresh the list and try again.'],
 route_changed:['اتصال شبکه عوض شد؛ بررسی متوقف شد.','The network changed, so the audit stopped.'],
 audit_busy:['برای بررسی دوباره، دست‌کم ۱۵ ثانیه از شروع نوبت قبلی صبر کن.','Wait at least 15 seconds from the previous audit before starting another.'],
 audit_timeout:['مهلت بررسی تمام شد.','The audit timed out.'],
 forbidden:['اجازهٔ این درخواست تأیید نشد. صفحه را دوباره باز کن.','The request could not be authorized. Reopen this page.'],
 invalid_language:['این زبان در دسترس نیست.','That language is not available.'],
 settings_save_failed:['ذخیرهٔ زبان ممکن نشد.','Could not save your language preference.'],
 updateChecking:['در حال بررسی نسخهٔ منتشرشده…','Checking the latest release…'],
 updateCurrent:['برنامه به‌روز است؛ نسخهٔ فعلی {version}.','You are up to date (version {version}).'],
 updateAvailable:['نسخهٔ {version} برای دانلود در دسترس است.','Version {version} is available to download.'],
 updateInstalling:['در حال دانلود و اعتبارسنجی نسخه…','Downloading and verifying the update…'],
 updateStarted:['نسخهٔ {version} اعتبارسنجی و آماده شد. هنوز نصب نشده است.','Version {version} was verified and prepared. It has not been installed.'],
 update_open_failed:['باز کردن پوشه ممکن نشد. از مسیر نمایش‌داده‌شده استفاده کن.','Could not open the folder. Use the displayed path to find the file.'],
 update_busy:['یک عملیات به‌روزرسانی دیگر در جریان است.','Another update operation is already in progress.'],
 update_unavailable:['به‌روزرسانی خودکار در این نسخه یا دستگاه در دسترس نیست.','In-app updates are not available for this build or device.'],
 update_network:['ارتباط با سرور به‌روزرسانی برقرار نشد. اتصال اینترنت را بررسی کن.','Could not reach the update server. Check your internet connection.'],
 update_invalid:['بسته یا اطلاعات نسخهٔ جدید معتبر نیست؛ چیزی نصب نشد.','The update package or release details were invalid. Nothing was installed.'],
 update_signature:['اعتبارسنجی امضا ناموفق بود؛ چیزی نصب نشد.','The update signature could not be verified. Nothing was installed.'],
 update_not_checked:['ابتدا دوباره نسخهٔ جدید را بررسی کن.','Check for updates again first.'],
 update_not_available:['نسخهٔ جدیدی برای نصب پیدا نشد.','There is no newer version to install.'],
 update_install_failed:['آماده‌سازی انجام نشد. فضای آزاد و دسترسی نوشتن را بررسی کن.','Could not prepare the update. Check your free disk space and write permissions.']
};
const aliases = { update_offline:'update_network', update_no_candidate:'update_not_available', update_invalid_asset:'update_invalid', update_stage_failed:'update_install_failed', update_unsupported:'update_unavailable', cooldown:'audit_busy', timeout:'audit_timeout', no_gateway:'no_route', wifi_error:'wifi_unavailable', stale_route:'stale_scope', language_invalid:'invalid_language', save_failed:'settings_save_failed', update_disabled:'update_unavailable', update_check_failed:'update_network', update_download_failed:'update_network', invalid_update:'update_invalid', install_failed:'update_install_failed', update_failed:'update_install_failed' };
const get = id => document.getElementById(id);
const ui = Object.fromEntries([...document.querySelectorAll('[id]')].map(e => [e.id,e]));
let lang='fa', settings=null, status=null, report=null, busy=false, settingsBusy=true, updating=false, updateFound=false, staged=null, openingFolder=false;
const notices={};
function t(key, vars={}){return (text[key]?.[lang==='fa'?0:1] ?? '').replace(/\{(\w+)\}/g,(_,n)=>String(vars[n]??''));}
const fmt = n => new Intl.NumberFormat(lang==='fa'?'fa-IR':'en-US').format(n);
function el(tag, label, cls) {
  const x = document.createElement(tag);
  x.textContent = label;
  if (cls) x.className = cls;
  return x;
}
function note(where, key, error=false, vars={}) {
  notices[where]={key,error,vars};
  renderNote(where);
}
function renderNote(where){
  const n=notices[where];
  ui[where].textContent=n?.key ? t(n.key,n.vars) : '';
  ui[where].classList.toggle('error',Boolean(n?.error));
}
function errorKey(error,fallback='action_failed'){
  const code=aliases[error?.code]||error?.code;
  return Object.hasOwn(text,code)?code:fallback;
}
function controls(){
  ui.refresh.disabled=busy;
  ui.consent.disabled=!status?.scope||busy;
  ui.audit.disabled=!status?.scope||!ui.consent.checked||busy;
  ui['settings-language'].disabled=settingsBusy||!settings;
  ui['settings-save'].disabled=settingsBusy||!settings||ui['settings-language'].value===lang;
  ui['update-check'].disabled=settingsBusy||updating||!settings||Boolean(staged);
  ui['update-staged'].hidden=!staged;
  ui['update-open-folder'].disabled=openingFolder||!staged;
  ui['update-confirm'].hidden=!updateFound||Boolean(staged);
  ui['update-install'].disabled=updating||!updateFound||Boolean(staged);
}
function renderWifi(){
  ui.gateway.textContent=status ? status.gateway||'—' : '…';
  ui.count.textContent=status ? fmt(status.networks.length) : '…';
  ui['wifi-list'].replaceChildren();
  for(const n of status?.networks??[]){
    const row=el('li',''), label=el('div','','netname');
    const name=el('bdi',n.ssid,n.active?'active':'');
    const security=String(n.security||'').toUpperCase()==='OPEN'?t('securityOpen'):(n.security||t('securityUnknown'));
    label.append(name,el('small',(n.active?t('connected')+' · ':'')+security));
    row.append(label,el('span',n.signal===-1?t('signalUnknown'):t('percent',{value:fmt(n.signal)}),'pill'));
    ui['wifi-list'].append(row);
  }
}
function renderReport(){
  ui['port-list'].replaceChildren();
  ui['ports-help'].hidden=!report;
  for(const p of report?.ports??[]){
    const row=el('li','');
    const title=el('bdi',p.name+' · '+p.number);
    const msg=p.state==='open'?t('portOpen',{ms:p.ms===0?t('underOne'):fmt(p.ms)}):t(p.state==='refused'?'refused':'noResponse');
    row.append(title,el('span',msg,'pill'+(p.state==='open'?(p.number===23?' warn':' open'):'')));
    ui['port-list'].append(row);
  }
}
function localize(){
  document.documentElement.lang=lang;
  document.documentElement.dir=lang==='fa'?'rtl':'ltr';
  document.title=t('title');
  for(const e of document.querySelectorAll('[data-t]'))e.textContent=t(e.dataset.t);
  for(const e of document.querySelectorAll('[data-ta]'))e.setAttribute('aria-label',t(e.dataset.ta));
  ui['settings-language'].value=lang;
  ui['settings-version'].textContent=settings?.version?'v'+settings.version:'—';
  renderWifi();
  renderReport();
  Object.keys(notices).forEach(renderNote);
  controls();
}
async function request(path,init){
  let resp;
  try {resp=await fetch(path,{...init,cache:'no-store',credentials:'omit',redirect:'error'});}
  catch{throw {code:'request_failed'};}
  if(!resp.headers.get('content-type')?.startsWith('application/json'))throw {code:resp.status===403?'forbidden':'request_failed'};
  const result=await resp.json();
  if(!resp.ok)throw {code:result.code};
  return result;
}
const post=(path,token,headers={})=>request(path,{method:'POST',headers:{'X-Khaneh-Token':token,...headers}});
async function readSettings(){
  settingsBusy=true;
  note('settings-state','settingsLoad');
  controls();
  try{
    settings=await request('/api/settings');
    lang=settings.language==='en'?'en':'fa';
    note('settings-state','');
  }catch(e){settings=null;note('settings-state',errorKey(e),true);}
  finally{settingsBusy=false;localize();}
}
async function saveLanguage(){
  if(settingsBusy||!settings)return;
  const next=ui['settings-language'].value;
  if(next===lang)return;
  settingsBusy=true;
  note('settings-state','settingsSaving');
  controls();
  try{
    await post('/api/settings/language?language='+encodeURIComponent(next),settings.token);
    lang=next;
    note('settings-state','settingsSaved');
  }catch(e){note('settings-state',errorKey(e,'settings_save_failed'),true);}
  finally{settingsBusy=false;localize();}
}
async function refresh(){
  if(busy)return;
  busy=true;
  status=report=null;
  ui.consent.checked=false;
  renderWifi();
  renderReport();
  note('wifi-state','boot');
  note('audit-state','gatewayLoading');
  controls();
  try{
    status=await request('/api/status');
    renderWifi();
    const code=status.notice_code;
    const notice=code?errorKey({code},'wifi_unavailable'):(status.notice?(!status.gateway?'wifi_and_no_route':'wifi_unavailable'):(status.networks.length?'':'wifiEmpty'));
    note('wifi-state',notice,Boolean(code||status.notice));
    note('audit-state',status.scope?'auditReady':'auditNoGateway',!status.scope);
  }catch(e){
    note('wifi-state',errorKey(e),true);
    note('audit-state','auditUnavailable',true);
  }finally{busy=false;controls();}
}
async function audit(){
  if(busy||!status?.scope||!ui.consent.checked)return;
  busy=true;
  report=null;
  renderReport();
  controls();
  note('audit-state','auditRunning');
  try{
    report=await post('/api/audit',status.token,{'X-Khaneh-Scope':status.scope});
    renderReport();
    const telnet=report.ports.some(p=>p.number===23&&p.state==='open');
    note('audit-state',telnet?'telnet':'auditResult',telnet);
  }catch(e){note('audit-state',errorKey(e),true);}
  finally{busy=false;ui.consent.checked=false;controls();}
}
async function checkUpdate(){
  if(updating||!settings||Boolean(staged))return;
  updating=true;
  updateFound=false;
  note('update-state','updateChecking');
  controls();
  try{
    const outcome=await post('/api/update/check',settings.token);
    updateFound=Boolean(outcome.available);
    note('update-state',updateFound?'updateAvailable':'updateCurrent',false,{version:updateFound?outcome.latest:outcome.current});
  }catch(e){note('update-state',errorKey(e,'update_network'),true);}
  finally{updating=false;controls();}
}
async function installUpdate(){
  if(updating||!settings||!updateFound||Boolean(staged))return;
  updating=true;
  note('update-state','updateInstalling');
  controls();
  try{
    const outcome=await post('/api/update/install',settings.token);
    if(outcome.started!==true)throw {code:'update_install_failed'};
    staged={version:outcome.version,path:outcome.path};
    ui['update-path'].textContent=staged.path||'—';
    note('update-state','updateStarted',false,{version:staged.version});
  }catch(e){
    updateFound=false;
    note('update-state',errorKey(e,'update_install_failed'),true);
  }finally{updating=false;controls();}
}
async function openUpdateFolder(){
  if(openingFolder||!settings||!staged)return;
  openingFolder=true;
  note('update-folder-state','');
  controls();
  try{
    await post('/api/update/open-folder',settings.token);
    note('update-folder-state','folderOpened');
  }catch(e){note('update-folder-state',errorKey(e,'update_open_failed'),true);}
  finally{openingFolder=false;controls();}
}
ui.refresh.addEventListener('click',refresh);
ui.audit.addEventListener('click',audit);
ui.consent.addEventListener('change',controls);
ui['settings-open'].addEventListener('click',()=>{
  ui['settings-dialog'].showModal();
  if(!settings&&!settingsBusy)readSettings();
});
ui['settings-close'].addEventListener('click',()=>ui['settings-dialog'].close());
ui['settings-dialog'].addEventListener('close',()=>ui['settings-open'].focus());
ui['settings-language'].addEventListener('change',controls);
ui['settings-save'].addEventListener('click',saveLanguage);
ui['update-check'].addEventListener('click',checkUpdate);
ui['update-install'].addEventListener('click',installUpdate);
ui['update-open-folder'].addEventListener('click',openUpdateFolder);
localize();
readSettings();
refresh();
