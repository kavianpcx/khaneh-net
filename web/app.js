'use strict';
const text = {
 fontLicense:['مجوز فونت','Font license'],
 appVersion:['نسخهٔ برنامه','App version'],
 fontLicenseLoading:['در حال خواندن مجوز…','Reading license…'],
 fontLicenseError:['نمایش مجوز فونت ممکن نشد.','Could not display the font license.'],
 workspace:['محیط شبکه','Network workspace'], navigation:['ناوبری محیط شبکه','Workspace navigation'], overview:['نمای کلی','Overview'],
 localOnly:['حریم خصوصی از ابتدا','Private by default.'], localDetail:['بدون حساب کاربری یا ارسال تاریخچهٔ شبکه.','No account. No network history uploaded.'],
 heroKicker:['شبکه‌های وای‌فای','Wi-Fi inventory'], heroTitle:['شبکه‌های اطرافت را بشناس.','Know what’s around you.'],
 heroHelp:['جزئیات وای‌فای را بدون اتصال ببین. بررسی پورت فقط برای مودم خودت و در اتصال فعلی انجام می‌شود.','Read Wi-Fi details without joining a network. Run port checks only on your own connected router.'],
 exploreNetworks:['مشاهدهٔ وای‌فای اطراف','Explore nearby Wi-Fi'], localSurvey:['پایش محلی','Local survey'],
 auditOnly:['بررسی پورت · فقط مودم متصل','Port check · connected router only'],
 analysisTitle:['تحلیل سیگنال وای‌فای','Wi-Fi signal analysis'],
 analysisHelp:['فقط از آخرین فهرست وای‌فای دستگاه استفاده می‌کند. به شبکه وصل نمی‌شود و ترافیک آزمایشی نمی‌فرستد.','Uses the latest Wi-Fi list from your device. Does not connect or send any test traffic.'],
 analyzeWifi:['تحلیل سیگنال وای‌فای','Analyze Wi-Fi signal'],
 channelResult:['کانال {channel} در باند {band}: میان شبکه‌های قابل‌مشاهده، {count} نام دیگر با همین کانال و باند گزارش شده است.','Channel {channel} on {band}: {count} other network names in this list report the same channel and band.'],
 channelOne:['کانال {channel} در باند {band}: یک نام دیگر با همین کانال و باند گزارش شده است.','Channel {channel} on {band}: one other network name in this list reports the same channel and band.'],
 channelUnknown:['دستگاه باند یا کانال این شبکه را گزارش نکرد؛ مقایسهٔ کانال ممکن نیست.','Your device did not report both the band and channel for this network. Channel comparison is unavailable.'],
 analysisLimits:['این نتیجه ارزیابی آسیب‌پذیری یا اندازه‌گیری شلوغی کانال نیست.','This is not a vulnerability assessment or a measurement of congestion.'],
 assessment:['نتیجهٔ فقط خواندنی','Read-only result'], deviceReported:['گزارش دستگاه','Reported by your device'],
 signal:['سیگنال','Signal'], security:['رمزنگاری','Security'], channel:['کانال','Channel'], band:['باند','Band'],
 frequency:['فرکانس','Frequency'], accessPoints:['نقاط دسترسی دیده‌شده','Access points seen'],
 mhz:['{value} مگاهرتز','{value} MHz'],
 securityTipOpen:['دستگاه این شبکه را باز گزارش کرده است. برای کار حساس، شبکهٔ قابل‌اعتماد و رمزگذاری‌شده را ترجیح بده.','Your device reports an open network. Prefer a trusted, encrypted network for sensitive tasks.'],
 securityTipLegacy:['دستگاه یک روش قدیمی رمزنگاری گزارش کرده است. اگر مودم متعلق به توست، WPA3 یا WPA2-AES را بررسی کن.','Your device reports a legacy security mode. If this is your router, look for WPA3 or WPA2-AES in its settings.'],
 securityTipModern:['دستگاه WPA2، WPA3 یا OWE گزارش کرده است. این مورد به تنهایی امن بودن شبکه را تأیید نمی‌کند.','Your device reports WPA2, WPA3 or OWE. That alone does not establish that the network is safe.'],
 securityTipUnknown:['روش رمزنگاری روشن نیست؛ امن بودن شبکه را فرض نکن.','The security mode is unclear. Do not assume the network is safe.'],
 signalTipWeak:['سیگنال در مکان فعلی ضعیف است. برای شبکهٔ خودت، نزدیک‌تر به مودم دوباره اندازه بگیر.','Signal is weak at this spot. For your own network, try reading it again from closer to the router.'],
 signalTipFair:['سیگنال در این نقطه متوسط است. کیفیت اتصال با مکان و زمان تغییر می‌کند.','Signal is moderate at this spot. Connection quality can vary with location and time.'],
 signalTipGood:['سیگنال در این نقطه قوی است. این عدد سرعت اینترنت یا میزان شلوغی کانال را نشان نمی‌دهد.','Signal is strong here. It does not measure internet speed or channel congestion.'],
 signalTipUnknown:['دستگاه قدرت سیگنال را گزارش نکرد؛ از آن نمی‌شود نتیجه گرفت که اتصال ضعیف است.','Your device did not report signal strength. This does not mean the signal is weak.'],

 brand:['خانه‌نت','Khaneh Net'], tagline:['پایش شبکهٔ خانگی','Home network diagnostics'],
 title:['خانه‌نت | بررسی مودم','Khaneh Net | Router diagnostics'], local:['اجرا روی همین دستگاه','Runs on this device'],
 dashboard:['داشبورد عیب‌یابی','Diagnostics dashboard'], headline:['مودم خانه‌ات زیر ذره‌بین','Take a closer look at your router'],
 intro:['سیگنال وای‌فای را ببین، سرویس‌های معمول مودم را بررسی کن و بدان چه تنظیماتی ارزش بازبینی دارند.','See Wi-Fi signal strength, check common services on your router, and find settings worth reviewing.'],
 gateway:['دروازهٔ فعال','Active gateway'], visible:['شبکه‌های قابل رؤیت','Visible networks'], scope:['دامنهٔ بررسی پورت','Port-check scope'], scopeVal:['فقط مودم متصل','Connected router only'],
 wifiSection:['۰۱ / وای‌فای','01 / WI-FI'], wifiTitle:['شبکه‌های اطراف','Nearby networks'], refresh:['تازه‌سازی','Refresh'], refreshing:['در حال تازه‌سازی…','Refreshing…'],
 wifiRefreshed:['فهرست دستگاه تازه شد: {count} شبکهٔ قابل مشاهده.','Wi-Fi list updated from your device: {count} visible.'],
 wifiHelp:['هر شبکه را انتخاب کن تا اطلاعات گزارش‌شده توسط دستگاه را ببینی. انتخاب به شبکه متصل نمی‌شود.','Select any network to read details reported by your device. Selecting does not connect to it.'],
 selectedNetwork:['شبکهٔ انتخاب‌شده','Selected network'], currentNetwork:['اتصال فعلی','Current connection'],
 notConnected:['متصل نیست','Not connected'], gatewayUnnamed:['وای‌فای متصل (نام نامشخص)','Connected Wi-Fi (name unavailable)'],
 chooseActive:['برای شبکه‌ای که به آن وصل نیستی، فقط تحلیل سیگنال بالاتر در دسترس است. بررسی پورت به دروازهٔ خصوصی و فعالِ اتصال فعلی نیاز دارد.','For a nearby network, use signal analysis above. Port checks require an accessible private default gateway on your connected Wi-Fi.'],
 progress:['پیشرفت بررسی','Audit progress'], progressCount:['{done} از {total} سرویس بررسی شد','{done} of {total} services checked'],
 audit_interrupted:['بررسی کامل نشد. فقط نتیجه‌های دریافت‌شده نمایش داده می‌شوند.','The audit did not finish. Only results already received are shown.'],
 auditSection:['۰۲ / عیب‌یابی','02 / DIAGNOSTICS'], auditTitle:['جزئیات شبکه و بررسی مودم','Network details & router check'],
 auditHelp:['پنج اتصال کوتاه TCP، فقط به دروازهٔ پیش‌فرض خصوصی و قابل‌دسترسیِ وای‌فای متصل. بدون ارسال رمز یا دادهٔ برنامه.','Five brief TCP connections to an accessible, private default gateway on your connected Wi-Fi. No login or application data is sent.'],
 consent:['این مودم متعلق به من است یا اجازهٔ بررسی‌اش را دارم.','I own this router or have permission to check it.'],
 auditStart:['شروع بررسی پورت','Start port check'], ports:['وضعیت سرویس‌ها','Service results'],
 portsHelp:['«باز» فقط یعنی اتصال برقرار شد، نه اینکه سرویس امن یا از اینترنت قابل دسترس است. زمان نمایش‌داده‌شده، تأخیر برقراری همان اتصال است.','“Open” means the connection succeeded. It does not show whether a service is safe or accessible from the internet. Timing is for that connection only.'],
 checkSection:['۰۳ / تنظیمات پیشنهادی','03 / ROUTER CHECKLIST'], checkTitle:['چه چیزهایی را در پنل مودم چک کنم؟','What should I check in my router settings?'],
 cryptoTitle:['رمزنگاری وای‌فای','Wi-Fi encryption'], cryptoHelp:['در صورت پشتیبانی از WPA3 یا WPA2-AES و یک رمز یکتا استفاده کن. نام حالت امنیتی در فهرست از سیستم‌عامل می‌آید.','Where supported, use WPA3 or WPA2-AES and a unique password. Security modes in the list are reported by your device.'],
 firmwareTitle:['فرم‌ور به‌روز','Firmware updates'], firmwareHelp:['مدل و نسخه را در پنل مودم با راهنمای سازنده مقایسه کن. این ابزار نسخهٔ فرم‌ور را حدس نمی‌زند.','Compare the model and firmware version in your router settings with the manufacturer’s guidance. This app does not detect firmware versions.'],
 accessTitle:['دسترسی مدیریتی','Admin access'], accessHelp:['مدیریت از اینترنت، WPS و سرویس‌هایی را که نیاز نداری خاموش کن. باز بودن یک پورت داخلی به معنی باز بودن از اینترنت نیست.','Turn off remote administration, WPS and services you do not need. An open local port is not necessarily open to the internet.'],
 footer:['خانه‌نت · بدون حساب کاربری یا ارسال گزارش','Khaneh Net · No account or report uploads'], quit:['برای خروج، پنجرهٔ خانه‌نت را ببند.','Close the Khaneh Net window to quit.'],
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
 wifiRefreshBoot:['در حال تازه‌سازی فهرست وای‌فای دستگاه…','Refreshing the Wi-Fi list from your device…'],
 wifi_refresh_busy:['تازه‌سازی در جریان است. چند ثانیه صبر کن و دوباره امتحان کن.','A refresh is already in progress. Wait a few seconds and try again.'],
 wifiOpenLocation:['باز کردن تنظیمات مکان ویندوز','Open Windows Location settings'],
 wifiLocationOpened:['تنظیمات ویندوز باز شد. بعد از بررسی مجوز، به اینجا برگرد و «تازه‌سازی» را بزن.','Windows Settings opened. Check the permission, then return here and click Refresh.'],
 wifiLocationFailed:['باز کردن تنظیمات مکان ممکن نشد. از مسیر بالا در تنظیمات ویندوز استفاده کن.','Could not open Location settings. Use the Windows Settings steps above.'],
 wifi_permission:['ویندوز به برنامه اجازهٔ خواندن فهرست وای‌فای را نداد. در تنظیمات Windows ← Privacy & security ← Location، گزینهٔ Location services و دسترسی برنامه‌های دسکتاپ را بررسی کن؛ بعد «تازه‌سازی» را بزن.','Windows denied access to the Wi-Fi list. In Windows Settings → Privacy & security → Location, check Location services and desktop app access, then click Refresh.'],
 wifi_adapter_unavailable:['دستگاه آداپتور وای‌فای فعالی گزارش نکرد. اگر فقط با کابل متصل هستی، برای دیدن شبکه‌های اطراف به آداپتور وای‌فای نیاز داری. آداپتور را در تنظیمات دستگاه فعال کن و «تازه‌سازی» را بزن.','Your device did not report an available Wi-Fi adapter. If you only have Ethernet, you need a Wi-Fi adapter to see nearby networks. Enable it in system settings, then click Refresh.'],
 wifi_disabled:['وای‌فای خاموش است. وای‌فای را روشن و حالت پرواز را بررسی کن، بعد «تازه‌سازی» را بزن.','Wi-Fi is off. Turn it on and check Airplane mode, then click Refresh.'],
 wifi_unavailable:['فهرست وای‌فای دستگاه قابل خواندن نبود. اگر منوی وای‌فای خود دستگاه شبکه‌ها را نشان می‌دهد، «تازه‌سازی» را بزن و نسخهٔ برنامه را در بالای صفحه بررسی کن.','The system Wi-Fi list could not be read. If your device’s Wi-Fi menu shows networks, click Refresh and check the app version at the top.'],
 wifi_none:['دستگاه فعلاً شبکه‌ای گزارش نکرد. فهرست وای‌فای خود دستگاه را هم ببین؛ اگر شبکه‌ای ظاهر شد، «تازه‌سازی» را بزن.','Your device reported no nearby networks. Check your device’s Wi-Fi menu; if networks appear there, click Refresh.'],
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
const ui = Object.fromEntries([...document.querySelectorAll('[id]')].map(e => [e.id,e]));
let lang='en', settings=null, status=null, report=null, busy=false, settingsBusy=true, updating=false, updateFound=false, staged=null, openingFolder=false;
let activeIndex=-1, selectedIndex=-1, analyzedIndex=-1;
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
  const vars=n?.key==='wifiRefreshed'?{count:fmt(status?.networks.length??0)}:n?.vars;
  ui[where].textContent=n?.key ? t(n.key,vars) : '';
  ui[where].classList.toggle('error',Boolean(n?.error));
}
function errorKey(error,fallback='action_failed'){
  const code=aliases[error?.code]||error?.code;
  return Object.hasOwn(text,code)?code:fallback;
}
function eligible(){return Boolean(status?.scope)&&(activeIndex>=0?selectedIndex===activeIndex:selectedIndex<0);}
let refreshing=false, openingLocation=false;
const unavailableInventory=new Set(['wifi_permission','wifi_adapter_unavailable','wifi_disabled','wifi_unavailable','wifi_and_no_route']);
function controls(){
  ui.refresh.disabled=busy;
  ui.refresh.textContent=t(refreshing?'refreshing':'refresh');
  ui.refresh.setAttribute('aria-busy',String(refreshing));
  ui['wifi-location'].hidden=settings?.platform!=='windows'||status?.notice_code!=='wifi_permission';
  ui['open-location-settings'].disabled=busy||openingLocation;
  ui.consent.disabled=!eligible()||busy;
  ui.audit.disabled=!eligible()||!ui.consent.checked||busy;
  ui['analyze-wifi'].disabled=busy||!status?.networks[selectedIndex];
  for(const button of ui['wifi-list'].querySelectorAll('button'))button.disabled=busy;
  ui['settings-language'].disabled=settingsBusy||!settings;
  ui['settings-save'].disabled=settingsBusy||!settings||ui['settings-language'].value===lang;
  ui['update-check'].disabled=settingsBusy||updating||!settings||Boolean(staged);
  ui['update-staged'].hidden=!staged;
  ui['update-open-folder'].disabled=openingFolder||!staged;
  ui['update-confirm'].hidden=!updateFound||Boolean(staged);
  ui['update-install'].disabled=updating||!updateFound||Boolean(staged);
}
function securityLabel(raw){
  const value=String(raw||'').trim();
  return /^(open|none|--)$/i.test(value)?t('securityOpen'):(value||t('securityUnknown'));
}
function assessmentKeys(network){
  const security=String(network.security||'').trim().toUpperCase();
  const sec=/^(OPEN|NONE|--)$/.test(security)?'securityTipOpen'
    : /\b(WEP|TKIP|WPA1)\b|\bWPA\b(?![- ]?(?:2|3))/.test(security)?'securityTipLegacy'
    : /WPA[- ]?[23]|\bOWE\b/.test(security)?'securityTipModern':'securityTipUnknown';
  const s=network.signal;
  const signal=!Number.isInteger(s)||s<0||s>100?'signalTipUnknown':(s<35?'signalTipWeak':(s<65?'signalTipFair':'signalTipGood'));
  return [sec,signal];
}
function renderSelection(){
  const network=status?.networks[selectedIndex];
  const fallback=status?.scope&&activeIndex<0&&selectedIndex<0;
  ui.selection.hidden=!network&&!fallback;
  ui['selected-ssid'].textContent=network?.ssid||(fallback?t('gatewayUnnamed'):'');
  const current=(selectedIndex>=0&&selectedIndex===activeIndex)||fallback;
  ui['selected-badge'].textContent=t(current?'currentNetwork':'notConnected');
  ui['selected-badge'].classList.toggle('open',Boolean(current));
  ui['selected-details'].replaceChildren();
  ui['selected-details'].hidden=!network;
  ui['wifi-analysis'].hidden=!network;
  renderAnalysis(network);
  if(!network)return;
  const number=n=>Number.isInteger(n)&&n>0?fmt(n):'';
  const signal=Number.isInteger(network.signal)&&network.signal>=0&&network.signal<=100?t('percent',{value:fmt(network.signal)}):'';
  const freq=number(network.frequency_mhz);
  const fields={
    security:securityLabel(network.security),
    signal,
    channel:number(network.channel),
    band:String(network.band||'').trim(),
    frequency:freq?t('mhz',{value:freq}):'',
    accessPoints:number(network.aps)
  };
  for(const [key,value] of Object.entries(fields)){
    const card=el('div','','metadata-item');
    const dd=el('dd',value||t('signalUnknown'));
    dd.dir='auto';
    card.append(el('dt',t(key)),dd);
    ui['selected-details'].append(card);
  }
}
function renderAnalysis(network){
  const shown=Boolean(network)&&analyzedIndex===selectedIndex;
  ui['selected-tips'].hidden=!shown;
  ui['advice-items'].replaceChildren();
  ui['channel-result'].textContent='';
  if(!shown)return;
  const normalizedBand=row=>String(row.band||'').trim().toLowerCase().replace(/\s/g,'');
  const band=normalizedBand(network), channel=network.channel;
  if(band&&Number.isInteger(channel)&&channel>0){
    // Compare reported primary channel and band only, not interference or bandwidth.
    const names=new Set(status.networks.filter(row=>row.ssid!==network.ssid&&row.channel===channel&&normalizedBand(row)===band).map(row=>row.ssid));
    ui['channel-result'].textContent=t(names.size===1?'channelOne':'channelResult',{channel:fmt(channel),band:network.band,count:fmt(names.size)});
  }else{
    ui['channel-result'].textContent=t('channelUnknown');
  }
  for(const key of assessmentKeys(network))ui['advice-items'].append(el('li',t(key)));
}
function analyzeWifi(){
  const network=status?.networks[selectedIndex];
  if(!network||busy)return;
  analyzedIndex=selectedIndex;
  renderAnalysis(network);
}
function chooseNetwork(index){
  if(busy||!status||selectedIndex===index)return;
  selectedIndex=index;
  analyzedIndex=-1;
  ui.consent.checked=false;
  report=null;
  renderReport();
  renderSelection();
  for(const button of ui['wifi-list'].querySelectorAll('button')){
    button.setAttribute('aria-pressed',String(Number(button.dataset.index)===selectedIndex));
  }
  if(eligible())note('audit-state','auditReady');
  else if(index>=0&&index!==activeIndex)note('audit-state','chooseActive',true);
  else note('audit-state','auditNoGateway',true);
  controls();
}
function renderWifi(){
  ui.gateway.textContent=status?status.gateway||'—':'…';
  const unavailable=status&&unavailableInventory.has(status.notice_code);
  ui.count.textContent=status?((unavailable&&!status.networks.length)?'—':fmt(status.networks.length)):'…';
  ui['wifi-list'].replaceChildren();
  for(const [index,n] of (status?.networks??[]).entries()){
    const current=index===activeIndex;
    const row=el('li','','network-row'), label=el('span','','netname');
    const button=el('button','','network-choice');
    button.type='button';
    button.dataset.index=index;
    button.setAttribute('aria-pressed',String(index===selectedIndex));
    button.setAttribute('aria-controls','selection');
    button.addEventListener('click',()=>chooseNetwork(index));
    const name=el('bdi',n.ssid,current?'active':'');
    const security=securityLabel(n.security);
    label.append(name,el('small',(current?t('connected')+' · ':'')+security));
    button.append(label,el('span',n.signal===-1?t('signalUnknown'):t('percent',{value:fmt(n.signal)}),'pill'),el('span','›','row-arrow'));
    row.append(button);
    ui['wifi-list'].append(row);
  }
  if(status?.scope&&activeIndex<0){
    const row=el('li','','network-row'),button=el('button',t('gatewayUnnamed'),'network-choice');
    button.type='button';
    button.dataset.index=-1;
    button.setAttribute('aria-pressed',String(selectedIndex<0));
    button.addEventListener('click',()=>chooseNetwork(-1));
    row.append(button);
    ui['wifi-list'].prepend(row);
  }
  renderSelection();
}
function renderProgress(){
  const total=report?.total??0, done=report?.ports.length??0;
  ui['audit-progress'].hidden=!total;
  if(total){
    ui['progress-count'].textContent=t('progressCount',{done:fmt(done),total:fmt(total)});
    ui['progress-bar'].max=total;
    ui['progress-bar'].value=done;
  }
}
function appendPort(p){
  const row=el('li',''),title=el('bdi',p.name+' · '+p.number);
  const msg=p.state==='open'?t('portOpen',{ms:p.ms===0?t('underOne'):fmt(p.ms)}):t(p.state==='refused'?'refused':'noResponse');
  row.append(title,el('span',msg,'pill'+(p.state==='open'?(p.number===23?' warn':' open'):'')));
  ui['port-list'].append(row);
  ui['ports-help'].hidden=false;
}
function renderReport(){
  ui['port-list'].replaceChildren();
  ui['ports-help'].hidden=true;
  for(const p of report?.ports??[])appendPort(p);
  renderProgress();
}
function localize(){
  document.documentElement.lang=lang;
  document.documentElement.dir=lang==='fa'?'rtl':'ltr';
  document.title=t('title');
  for(const e of document.querySelectorAll('[data-t]'))e.textContent=t(e.dataset.t);
  for(const e of document.querySelectorAll('[data-ta]'))e.setAttribute('aria-label',t(e.dataset.ta));
  ui['settings-language'].value=lang;
  ui['settings-version'].textContent=settings?.version?'v'+settings.version:'—';
  ui['app-version'].textContent=settings?.version?'v'+settings.version:(settingsBusy?'…':'—');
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
    lang=settings.language==='fa'?'fa':'en';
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
async function refresh(explicit=false){
  if(busy)return;
  busy=refreshing=true;
  const previous=status;
  ui.consent.checked=false;
  note('wifi-location-feedback','');
  note('wifi-state',explicit?'wifiRefreshBoot':'boot');
  if(!previous)note('audit-state','gatewayLoading');
  controls();
  try{
    let result;
    if(explicit){
      const token=settings?.token||status?.token||(await request('/api/status')).token;
      result=await post('/api/wifi/refresh',token);
    }else{
      result=await request('/api/status');
    }
    status={...result,networks:Array.isArray(result.networks)?result.networks:[]};
    activeIndex=status.networks.findIndex(n=>n.active);
    selectedIndex=activeIndex;
    analyzedIndex=-1;
    report=null;
    renderWifi();
    renderReport();
    // A missing gateway blocks port checks, but does not mean nearby inventory failed.
    const code=status.notice_code;
    const inventoryIssue=code&&code!=='no_route'&&code!=='wifi_none';
    if(inventoryIssue){
      note('wifi-state',errorKey({code},'wifi_unavailable'),true);
    }else if(!status.networks.length){
      note('wifi-state','wifi_none');
    }else{
      note('wifi-state',explicit?'wifiRefreshed':'');
    }
    note('audit-state',status.scope?'auditReady':'auditNoGateway',!status.scope);
  }catch(e){
    note('wifi-state',errorKey(e),true);
    if(!previous)note('audit-state','auditUnavailable',true);
  }finally{busy=refreshing=false;controls();}
}
async function openLocationSettings(){
  if(openingLocation||busy||settings?.platform!=='windows'||status?.notice_code!=='wifi_permission')return;
  openingLocation=true;
  note('wifi-location-feedback','');
  controls();
  try{
    const result=await post('/api/settings/location',settings.token);
    if(result.opened!==true)throw new Error();
    note('wifi-location-feedback','wifiLocationOpened');
  }catch{note('wifi-location-feedback','wifiLocationFailed',true);}
  finally{openingLocation=false;controls();}
}
async function audit(){
  if(busy||!eligible()||!ui.consent.checked)return;
  busy=true;
  report=null;
  renderReport();
  controls();
  note('audit-state','auditRunning');
  let stream=null,done=false;
  try{
    let response;
    try{
      response=await fetch('/api/audit/live',{method:'POST',headers:{'X-Khaneh-Token':status.token,'X-Khaneh-Scope':status.scope},cache:'no-store',credentials:'omit',redirect:'error'});
    }catch{throw {code:'request_failed'};}
    const kind=response.headers.get('content-type')||'';
    if(!response.ok){
      if(kind.startsWith('application/json'))throw await response.json();
      throw {code:response.status===403?'forbidden':'request_failed'};
    }
    if(!kind.startsWith('application/x-ndjson')||!response.body)throw {code:'request_failed'};
    stream=response.body.getReader();
    const decoder=new TextDecoder();
    let pending='';
    const accept=line=>{
      const event=JSON.parse(line);
      if(event.type==='error')throw {code:event.code};
      if(event.type==='start'&&!report&&event.gateway===status.gateway&&Number.isInteger(event.total)&&event.total>0&&event.total<=5){
        report={gateway:event.gateway,total:event.total,ports:[]};
        renderProgress();
      }else if(event.type==='port'&&event.port&&report&&!done&&report.ports.length<report.total){
        report.ports.push(event.port);
        appendPort(event.port);
        renderProgress();
      }else if(event.type==='done'&&report&&report.ports.length===report.total){
        done=true;
      }else throw {code:'audit_interrupted'};
    };
    for(;;){
      const packet=await stream.read();
      pending+=decoder.decode(packet.value,{stream:!packet.done});
      if(pending.length>16384)throw {code:'audit_interrupted'};
      let newline;
      while((newline=pending.indexOf('\n'))>=0){
        const line=pending.slice(0,newline).trim();
        pending=pending.slice(newline+1);
        if(line)accept(line);
      }
      if(packet.done){
        if(pending.trim())accept(pending.trim());
        break;
      }
    }
    if(!done)throw {code:'audit_interrupted'};
    const telnet=report.ports.some(p=>p.number===23&&p.state==='open');
    note('audit-state',telnet?'telnet':'auditResult',telnet);
  }catch(e){note('audit-state',errorKey(e,report?'audit_interrupted':'action_failed'),true);}
  finally{
    if(stream&&!done)await stream.cancel().catch(()=>{});
    busy=false;
    ui.consent.checked=false;
    controls();
  }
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
ui.refresh.addEventListener('click',()=>refresh(true));
ui['open-location-settings'].addEventListener('click',openLocationSettings);
async function openFontLicense(){
  const dialog=ui['font-license-dialog'];
  dialog.showModal();
  if(ui['font-license-text'].textContent)return;
  note('font-license-state','fontLicenseLoading');
  try{
    const response=await fetch('/font-license',{cache:'no-store',credentials:'omit',redirect:'error'});
    if(!response.ok||!response.headers.get('content-type')?.startsWith('text/plain'))throw new Error();
    ui['font-license-text'].textContent=await response.text();
    note('font-license-state','');
  }catch{note('font-license-state','fontLicenseError',true);}
}
ui['font-license-open'].addEventListener('click',openFontLicense);
ui['font-license-close'].addEventListener('click',()=>ui['font-license-dialog'].close());
ui['font-license-dialog'].addEventListener('close',()=>ui['font-license-open'].focus());
ui.audit.addEventListener('click',audit);
ui['analyze-wifi'].addEventListener('click',analyzeWifi);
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
